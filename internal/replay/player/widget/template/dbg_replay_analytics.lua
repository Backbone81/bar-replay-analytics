local widget = widget ---@type Widget

function widget:GetInfo()
	return {
		name = "Replay Analytics",
		desc = "Logs unit, economy and builder events of a replay to <replay name>_events.json",
		author = "Backbone",
		date = "October 2026",
		license = "GNU GPL, v2 or later",
		layer = -100000,
		enabled = true,
	}
end

-- Logs a replay played back in spring-headless. Unsynced, so it cannot desync. In any other client, also when
-- watching a replay, it removes itself (engines before 2026.06.03 cannot tell, see isHeadless).
--
-- Writes events/<replay name>_events.json in its own folder (user widgets may write only under LuaUI/Config/ and
-- LuaUI/Widgets/), one JSON object:
--   {"formatVersion":...,"events":[...],"game":{...},"sides":[...],"teams":[...],"teamStats":{"<teamID>":[...]},
--    "unitDefs":{"<unitDefID>":{...}},"weaponDefs":{"<weaponDefID>":{...}},"end":{"frame":...,"reason":...}}
-- Each event is {"frame":...,"<event name>":{...}} on a line of its own, named, like its fields, after the call-in or
-- Spring function it comes from. Events come from call-ins only, nothing is sampled on a schedule of its own:
-- "teamResources" is Spring.GetTeamResources of a team, read in GameFrame once at the first frame and then whenever
-- the engine added a statistics entry for the team (every 15 s), so it falls on the statistics' points. Everything
-- after "events" is
-- written once at the end: teamStats is Spring.GetTeamStatsHistory (every 15 s), unitDefs only those the events
-- refer to, weaponDefs only those the events and unit defs refer to. "end" is written whenever logging stops; its
-- reason is "gameover" only if the game ended. A file without it is incomplete: the engine crashed or was stopped.
-- "game" holds BAR's mex and geo spots (WG.resource_spot_finder) as "metalSpots" and "geoSpots", lists of {"x","z"},
-- left out when BAR has none to give. "formatVersion" is FORMAT_VERSION.
--
-- To play at full speed it switches to full view, raises the speed limit (the start position phase otherwise plays
-- in real time), skips to the end once the game runs, and quits the engine at game over, when the replay stalls or
-- when the speed was not raised.
--
-- Its log lines tell bar-replay-analytics that the playback is alive: "Replay Analytics: active" once logging has
-- started, then "Replay Analytics: alive (...)" every HEARTBEAT_SECONDS. The tool stops a playback in which they do
-- not come (widget/log_lines.go has them), so keep them as they are.

--------------------------------------------------------------------------------
-- Configuration
--------------------------------------------------------------------------------

-- Quit when the game frame has not advanced for this long: the replay has ended (or, before frame 1, never starts).
local STALL_QUIT_SECONDS = 20
local PREGAME_QUIT_SECONDS = 300 -- loading and the start position phase take longer

-- Quit when the wanted speed factor is still 1 this long after setspeed (wall time): the replay would play in real
-- time. The server answers within a second.
local SPEED_CHECK_SECONDS = 30

-- Log the heartbeat this often (wall time).
local HEARTBEAT_SECONDS = 60

-- The version of the events file's format, written as "formatVersion". Increase it whenever the events this widget
-- writes change (an event, field or value added, removed or computed differently), so that bar-replay-analytics
-- plays replays with older events files again. Its tests hold a hash of this file to remind of it.
local FORMAT_VERSION = 3

--------------------------------------------------------------------------------
-- Engine API and state
--------------------------------------------------------------------------------

local spDiffTimers = Spring.DiffTimers
local spEcho = Spring.Echo
local spGetAIInfo = Spring.GetAIInfo
local spGetFactoryCommandCount = Spring.GetFactoryCommandCount
local spGetFactoryCommands = Spring.GetFactoryCommands
local spGetGaiaTeamID = Spring.GetGaiaTeamID
local spGetGameFrame = Spring.GetGameFrame
local spGetGameSpeed = Spring.GetGameSpeed
local spGetPlayerInfo = Spring.GetPlayerInfo
local spGetSideData = Spring.GetSideData
local spGetTeamInfo = Spring.GetTeamInfo
local spGetTeamList = Spring.GetTeamList
local spGetTeamResources = Spring.GetTeamResources
local spGetTeamRulesParam = Spring.GetTeamRulesParam
local spGetTeamStatsHistory = Spring.GetTeamStatsHistory
local spGetTimer = Spring.GetTimer
local spGetUnitCommandCount = Spring.GetUnitCommandCount
local spGetUnitHealth = Spring.GetUnitHealth
local spGetUnitIsBeingBuilt = Spring.GetUnitIsBeingBuilt
local spGetUnitMetalExtraction = Spring.GetUnitMetalExtraction
local spGetUnitPosition = Spring.GetUnitPosition
local spIsReplay = Spring.IsReplay
local spSendCommands = Spring.SendCommands

-- Returns the number of commands in a factory's build queue. Spring.GetFactoryCommandCount exists since engine
-- 2025.06.01; older engines return the count from Spring.GetFactoryCommands(unitID, 0), deprecated since then.
local function getFactoryCommandCount(unitID)
	if spGetFactoryCommandCount then
		return spGetFactoryCommandCount(unitID)
	end
	return spGetFactoryCommands(unitID, 0)
end

local mathAbs = math.abs
local mathFloor = math.floor
local mathHuge = math.huge
local stringFormat = string.format

-- The replay's file name without .sdfz (Spring.GetReplayFilePath() returns nil once the replay has ended).
local EVENTS_FILE_NAME = (Game.demoPlayName or "replay") .. "_events.json"

-- Unit def lookups, filled in Initialize.
local isFactoryDef = {}
local isBuilderDef = {} -- mobile builders: commanders and constructors; nano turrets are not followed
local isExtractorDef = {} -- metal extractors
local categoryNames = {} -- set of every unit category name of any unit def (modCategories)

local eventsFile -- nil while not logging
local isFirstEvent = true
local teamIDs = {} -- set of every team but Gaia
local statsCounts = {} -- the number of statistics entries of each team seen last, see readTeamResources
local referencedUnitDefIDs = {} -- set of the unit defs the events refer to, written once at the end
local referencedWeaponDefIDs = {} -- set of the weapon defs the events and unit defs refer to, written once at the end
local pendingCommands = {} -- the "unitCommand" events not written yet, oldest first, see writePendingCommands

local lastFrame = -1
local lastFrameTimer -- when the frame last advanced; nil until Initialize
local lastHeartbeatTimer -- when the heartbeat was last logged; nil until Initialize
local speedCommandTimer -- when setspeed was sent; nil until the first Update
local isSkipSent = false
local isQuitting = false

--------------------------------------------------------------------------------
-- Event output
--------------------------------------------------------------------------------

local objectMetatable = {}

-- Marks a table to be written as a JSON object also when it is empty; an empty table is written as [] otherwise.
local function jsonObject(value)
	return setmetatable(value, objectMetatable)
end

-- Own encoder: BAR's Json.encode writes NaN and infinity as invalid JSON, and floats with 14 digits (here 3).
local function encodeJson(value)
	local valueType = type(value)
	if valueType == "number" then
		if value ~= value or value == mathHuge or value == -mathHuge then
			return "null"
		end
		if value == mathFloor(value) and mathAbs(value) < 1e15 then
			return stringFormat("%d", value)
		end
		return stringFormat("%.3f", value)
	elseif valueType == "string" then
		local escaped = value:gsub('[%c"\\]', function(char)
			return stringFormat("\\u%04x", char:byte())
		end)
		return '"' .. escaped .. '"'
	elseif valueType == "boolean" then
		return tostring(value)
	elseif valueType == "table" then
		local parts = {}
		if getmetatable(value) ~= objectMetatable and (#value > 0 or next(value) == nil) then
			for i = 1, #value do
				parts[i] = encodeJson(value[i])
			end
			return "[" .. table.concat(parts, ",") .. "]"
		end
		for key, element in pairs(value) do
			parts[#parts + 1] = encodeJson(tostring(key)) .. ":" .. encodeJson(element)
		end
		return "{" .. table.concat(parts, ",") .. "}"
	end
	return "null"
end

-- Writes {"frame":...,"<name>":<fields>} into the events array.
local function writeEventAt(frame, name, fields)
	if not eventsFile then
		return
	end
	local separator = isFirstEvent and "" or ",\n"
	isFirstEvent = false
	eventsFile:write(separator, stringFormat('{"frame":%d,%s:%s}', frame, encodeJson(name), encodeJson(fields)))
end

-- Writes the pending "unitCommand" events of frames before beforeFrame (all if nil) with commandCount, the unit's
-- queue length now (a factory's build queue). The engine calls UnitCommand before it queues the command
-- (CCommandAI::GiveCommand), so the count is taken at the next frame's first event, which keeps the events in frame
-- order (synced gadgets run before this widget's GameFrame). The count is 0 for a command that is no order (state,
-- stop, remove ...) to an idle unit, and for a unit that is gone: a dying unit can still get commands until its death
-- animation ends, so its "unitDestroyed" comes first.
local function writePendingCommands(beforeFrame)
	local count = 0
	for _, pending in ipairs(pendingCommands) do
		if beforeFrame and pending.frame >= beforeFrame then
			break
		end
		count = count + 1
		local fields = pending.fields
		if pending.isFactory then
			fields.commandCount = getFactoryCommandCount(fields.unitID) or 0
		else
			fields.commandCount = spGetUnitCommandCount(fields.unitID) or 0
		end
		writeEventAt(pending.frame, "unitCommand", fields)
	end
	for i = 1, #pendingCommands do
		pendingCommands[i] = pendingCommands[i + count]
	end
end

-- Writes {"frame":...,"<name>":<fields>} into the events array at the current frame, after the pending "unitCommand"
-- events of earlier frames.
local function writeEvent(name, fields)
	local frame = spGetGameFrame()
	if pendingCommands[1] and pendingCommands[1].frame < frame then
		writePendingCommands(frame)
	end
	writeEventAt(frame, name, fields)
end

-- Notes that the events refer to a unit def, so it is written at the end. Returns the unitDefID.
local function referenceUnitDef(unitDefID)
	if unitDefID and UnitDefs[unitDefID] then
		referencedUnitDefIDs[unitDefID] = true
	end
	return unitDefID
end

-- Notes that the events or a unit def refer to a weapon def, so it is written at the end. Returns the weaponDefID; a
-- negative one (an environmental damage type, Game.envDamageTypes) is no weapon def.
local function referenceWeaponDef(weaponDefID)
	if weaponDefID and WeaponDefs[weaponDefID] then
		referencedWeaponDefIDs[weaponDefID] = true
	end
	return weaponDefID
end

-- Returns the ID of the weapon def named weaponDefName, nil for nil: UnitDefs give a unit's death explosion by name.
local function getWeaponDefID(weaponDefName)
	local weaponDef = weaponDefName and WeaponDefNames[weaponDefName]
	return weaponDef and weaponDef.id
end

--------------------------------------------------------------------------------
-- Once per game: game, sides, teams and unit defs
--------------------------------------------------------------------------------

-- BAR's average wind of the map as its UI shows it (common/wind_functions.lua, from a Monte Carlo simulation of the
-- engine's wind between Game.windMin and Game.windMax), nil if the game has no such function: BAR before commit
-- ef5c848160 (2025-11-22) had it elsewhere.
local WIND_FUNCTIONS_FILE = "common/wind_functions.lua"

local function getAverageWind()
	if not VFS.FileExists(WIND_FUNCTIONS_FILE) then
		return nil
	end
	local isLoaded, windFunctions = pcall(VFS.Include, WIND_FUNCTIONS_FILE)
	if not isLoaded or type(windFunctions) ~= "table" or type(windFunctions.getAverageWind) ~= "function" then
		return nil
	end
	local isComputed, averageWind = pcall(windFunctions.getAverageWind)
	if not isComputed or type(averageWind) ~= "number" then
		return nil
	end
	return averageWind
end

-- The positions of the spots in list, an entry of BAR's resource spot finder, rounded to whole elmos; nil if list is not
-- a table (metalSpotsList is false on metal maps).
local function getSpots(list)
	if type(list) ~= "table" then
		return nil
	end
	local spots = {}
	for i, spot in ipairs(list) do
		spots[i] = { x = mathFloor(spot.x + 0.5), z = mathFloor(spot.z + 0.5) }
	end
	return spots
end

local function getGame()
	-- BAR's own spots (common/upgets/api_resource_spot_finder.lua), as the player sees them; nil before BAR had it.
	local spotFinder = type(WG.resource_spot_finder) == "table" and WG.resource_spot_finder or {}
	return {
		mapName = Game.mapName,
		mapSizeX = Game.mapSizeX,
		mapSizeZ = Game.mapSizeZ,
		gameName = Game.gameName,
		gameVersion = Game.gameVersion,
		maxUnits = Game.maxUnits,
		windMin = Game.windMin,
		windMax = Game.windMax,
		averageWind = getAverageWind(),
		tidal = Game.tidal,
		metalSpots = getSpots(spotFinder.metalSpotsList),
		geoSpots = getSpots(spotFinder.geoSpotsList),
	}
end

-- The sides (factions) of the game, as Spring.GetSideData returns them from the game's gamedata/sidedata.lua: name
-- and start unit of each.
local function getSides()
	return spGetSideData()
end

local function getTeamName(teamID, leaderID, hasAI)
	if hasAI then
		local _, aiName, _, shortName = spGetAIInfo(teamID)
		return (aiName or "AI") .. " (" .. tostring(shortName) .. ")"
	end
	return spGetPlayerInfo(leaderID, false)
end

-- Every team but Gaia, with what Spring.GetTeamInfo returns and the commander it started with: BAR's team rules param
-- "startUnit" (a unitDefID), whose side in getSides is the faction the team played, also for a side "random".
local function getTeams()
	local teams = {}
	for _, teamID in ipairs(spGetTeamList()) do
		if teamIDs[teamID] then
			local _, leader, isDead, hasAI, side, allyTeam, incomeMultiplier, customTeamKeys =
				spGetTeamInfo(teamID, true)
			teams[#teams + 1] = {
				teamID = teamID,
				leader = leader,
				isDead = isDead,
				hasAI = hasAI,
				side = side,
				allyTeam = allyTeam,
				incomeMultiplier = incomeMultiplier,
				customTeamKeys = jsonObject(customTeamKeys or {}),
				startUnit = referenceUnitDef(tonumber(spGetTeamRulesParam(teamID, "startUnit"))),
				name = getTeamName(teamID, leader, hasAI),
			}
		end
	end
	return teams
end

-- Returns the sorted unit category names a unit weapon may aim at, or {} (written as []) when it is unrestricted: a
-- weapon without onlytargetcategory gets every category (UnitDef.cpp), so a set holding every name counts as that.
local function getOnlyTargets(unitWeapon)
	local onlyTargets = unitWeapon.onlyTargets or {}
	for name in pairs(categoryNames) do
		if not onlyTargets[name] then
			local names = {}
			for targetName, isTarget in pairs(onlyTargets) do
				if isTarget then
					names[#names + 1] = targetName
				end
			end
			table.sort(names)
			return names
		end
	end
	return {}
end

-- The weapons of a unit def in the order of unitDef.weapons, each with its weapon def and the categories it may aim
-- at. Notes the weapon defs.
local function getUnitWeapons(unitDef)
	local weapons = {}
	for i, unitWeapon in ipairs(unitDef.weapons) do
		weapons[i] = {
			weaponDef = referenceWeaponDef(unitWeapon.weaponDef),
			onlyTargets = getOnlyTargets(unitWeapon),
		}
	end
	return weapons
end

-- The unit defs the events refer to, keyed by unitDefID, with the fields of UnitDefs the analysis needs. Notes the
-- weapon defs of their weapons and death explosions (deathExplosion, selfDExplosion: when it self-destructs), so call
-- it before getWeaponDefs. Distances are in elmos, speed in elmos per second.
local function getUnitDefs()
	local unitDefs = jsonObject({})
	for unitDefID in pairs(referencedUnitDefIDs) do
		local unitDef = UnitDefs[unitDefID]
		local customParams = unitDef.customParams
		unitDefs[tostring(unitDefID)] = {
			name = unitDef.name,
			translatedHumanName = unitDef.translatedHumanName or unitDef.humanName,
			metalCost = unitDef.metalCost,
			energyCost = unitDef.energyCost,
			buildTime = unitDef.buildTime,
			isFactory = unitDef.isFactory,
			isBuilder = unitDef.isBuilder,
			canMove = unitDef.canMove,
			buildSpeed = unitDef.buildSpeed,
			buildDistance = unitDef.buildDistance,
			canResurrect = unitDef.canResurrect,
			extractsMetal = unitDef.extractsMetal,
			energyMake = unitDef.energyMake,
			metalMake = unitDef.metalMake,
			metalUpkeep = unitDef.metalUpkeep,
			energyUpkeep = unitDef.energyUpkeep,
			windGenerator = unitDef.windGenerator,
			tidalGenerator = unitDef.tidalGenerator,
			maxWeaponRange = unitDef.maxWeaponRange,
			radius = unitDef.radius,
			metalStorage = unitDef.metalStorage,
			energyStorage = unitDef.energyStorage,
			sightDistance = unitDef.sightDistance,
			airSightDistance = unitDef.airSightDistance,
			radarDistance = unitDef.radarDistance,
			sonarDistance = unitDef.sonarDistance,
			radarDistanceJam = unitDef.radarDistanceJam,
			speed = unitDef.speed,
			health = unitDef.health,
			weapons = getUnitWeapons(unitDef),
			deathExplosion = referenceWeaponDef(getWeaponDefID(unitDef.deathExplosion)),
			selfDExplosion = referenceWeaponDef(getWeaponDefID(unitDef.selfDExplosion)),
			customParams = jsonObject({
				techlevel = customParams.techlevel,
				unitgroup = customParams.unitgroup,
				iscommander = customParams.iscommander,
				energyconv_capacity = customParams.energyconv_capacity,
				energyconv_efficiency = customParams.energyconv_efficiency,
			}),
		}
	end
	return unitDefs
end

-- The weapon defs the events and unit defs refer to, keyed by weaponDefID, with the fields of WeaponDefs the analysis
-- needs. damageAreaOfEffect is the radius: the engine halves the areaOfEffect of the weapon def file.
local function getWeaponDefs()
	local weaponDefs = jsonObject({})
	for weaponDefID in pairs(referencedWeaponDefIDs) do
		local weaponDef = WeaponDefs[weaponDefID]
		weaponDefs[tostring(weaponDefID)] = {
			name = weaponDef.name,
			damageAreaOfEffect = weaponDef.damageAreaOfEffect,
			explosionSpeed = weaponDef.explosionSpeed,
			range = weaponDef.range,
		}
	end
	return weaponDefs
end

-- Every team's statistics history by teamID, as Spring.GetTeamStatsHistory returns it: an entry every 15 s with the
-- totals since the start of the game, the last one at the current frame.
local function getTeamStats()
	local teamStats = jsonObject({})
	for teamID in pairs(teamIDs) do
		local count = spGetTeamStatsHistory(teamID) or 0
		teamStats[tostring(teamID)] = count > 0 and spGetTeamStatsHistory(teamID, 1, count) or {}
	end
	return teamStats
end

-- Closes the events array and writes what is written once. The teams come first: they refer to unit defs, which refer
-- to weapon defs.
local function closeEventsFile(reason)
	if not eventsFile then
		return
	end
	writePendingCommands()
	local teams = getTeams()
	eventsFile:write(
		'\n],"game":',
		encodeJson(getGame()),
		',"sides":',
		encodeJson(getSides()),
		',"teams":',
		encodeJson(teams),
		',"teamStats":',
		encodeJson(getTeamStats()),
		',"unitDefs":',
		encodeJson(getUnitDefs()),
		',"weaponDefs":',
		encodeJson(getWeaponDefs()),
		',"end":',
		encodeJson({ frame = spGetGameFrame(), reason = reason }),
		"}\n"
	)
	eventsFile:close()
	eventsFile = nil
end

--------------------------------------------------------------------------------
-- Units and teams
--------------------------------------------------------------------------------

-- Adds the unit's map position in elmos, rounded down, to fields as x and z.
local function addUnitPosition(fields, unitID)
	local x, _, z = spGetUnitPosition(unitID)
	if x then
		fields.x = mathFloor(x)
		fields.z = mathFloor(z)
	end
	return fields
end

local function classifyUnitDefs()
	for unitDefID, unitDef in pairs(UnitDefs) do
		if unitDef.isFactory then
			isFactoryDef[unitDefID] = true
		elseif unitDef.isBuilder and unitDef.canMove then
			isBuilderDef[unitDefID] = true
		end
		if unitDef.extractsMetal > 0 then
			isExtractorDef[unitDefID] = true
		end
		for name in pairs(unitDef.modCategories or {}) do
			categoryNames[name] = true
		end
	end
end

local function collectTeamIDs()
	local gaiaTeamID = spGetGaiaTeamID()
	for _, teamID in ipairs(spGetTeamList()) do
		if teamID ~= gaiaTeamID then
			teamIDs[teamID] = true
		end
	end
end

--------------------------------------------------------------------------------
-- Command queues
--------------------------------------------------------------------------------

-- Returns the number of commands in the unit's queue. A factory's queue is its build queue: Spring.GetUnitCommandCount
-- gives the orders for the units it builds.
local function getQueueCount(unitID, isFactory)
	if isFactory then
		return getFactoryCommandCount(unitID) or 0
	end
	return spGetUnitCommandCount(unitID) or 0
end

-- Logs "unitIdle" for a finished commander, constructor or factory without orders. The engine calls UnitIdle only
-- when a unit's queue runs empty, not for a unit that is finished or given to a team without orders.
local function logIdleIfNoOrders(unitID, unitDefID, unitTeam)
	local isFactory = isFactoryDef[unitDefID]
	if (isFactory or isBuilderDef[unitDefID]) and getQueueCount(unitID, isFactory) == 0 then
		writeEvent("unitIdle", { unitID = unitID, unitDefID = unitDefID, unitTeam = unitTeam })
	end
end

-- Logs "teamResources" for each team whose statistics count grew since the last reading: the engine added an entry
-- (CTeam::SlowUpdate, after this call-in of the frame before), so level and storage are those right after it. The
-- count starts at 0, so each team is read at the first GameFrame too, after BAR set the start storage in GameStart.
local function readTeamResources()
	for teamID in pairs(teamIDs) do
		local count = spGetTeamStatsHistory(teamID) or 0
		if count > (statsCounts[teamID] or 0) then
			statsCounts[teamID] = count
			local metalCurrent, metalStorage = spGetTeamResources(teamID, "metal")
			local energyCurrent, energyStorage = spGetTeamResources(teamID, "energy")
			writeEvent("teamResources", {
				teamID = teamID,
				metalCurrent = metalCurrent,
				metalStorage = metalStorage,
				energyCurrent = energyCurrent,
				energyStorage = energyStorage,
			})
		end
	end
end

local function quit(reason)
	if isQuitting then
		return
	end
	isQuitting = true
	closeEventsFile(reason)
	spEcho("Replay Analytics: done (" .. reason .. ")")
	spSendCommands("quitforce")
end

-- Logs the heartbeat every HEARTBEAT_SECONDS. Called from Update, which runs before the game starts too and, at full
-- speed, after at most 1000 / MinDrawFPS ms (default 500) of sim frames.
local function logHeartbeat()
	local timer = spGetTimer()
	if spDiffTimers(timer, lastHeartbeatTimer) < HEARTBEAT_SECONDS then
		return
	end
	lastHeartbeatTimer = timer
	spEcho(stringFormat("Replay Analytics: alive (frame %d)", spGetGameFrame()))
end

-- Quits if the wanted speed factor is still 1 SPEED_CHECK_SECONDS after setspeed was sent. The server clamps setspeed
-- to the setmaxspeed limit, so either command failing leaves it there.
local function checkSpeedRaised()
	if spDiffTimers(spGetTimer(), speedCommandTimer) < SPEED_CHECK_SECONDS then
		return
	end
	if spGetGameSpeed() <= 1 then
		quit("speed not raised")
	end
end

--------------------------------------------------------------------------------
-- Call-ins
--------------------------------------------------------------------------------

-- Platform.isHeadless exists since engine 2026.06.10, Engine.isHeadless from 2026.06.03 to 2026.06.09. Older engines
-- cannot tell, so the widget assumes headless there: the check only guards against an accidentally installed widget,
-- and bar-replay-analytics writes the widget into each playback's write dir.
local function isHeadless()
	if Platform.isHeadless ~= nil then
		return Platform.isHeadless
	end
	if Engine.isHeadless ~= nil then
		return Engine.isHeadless
	end
	return true
end

function widget:Initialize()
	if not (spIsReplay() and isHeadless()) then
		spEcho("Replay Analytics: not a replay in spring-headless, removing myself; replays play in real time,"
			.. " not at full speed, and no events are written")
		widgetHandler:RemoveWidget()
		return
	end
	local eventsFolder = (widget.whInfo.filename:match("^(.*[/\\])") or "") .. "events/"
	Spring.CreateDir(eventsFolder)
	local eventsPath = eventsFolder .. EVENTS_FILE_NAME
	eventsFile = io.open(eventsPath, "w")
	if not eventsFile then
		spEcho("Replay Analytics: cannot write " .. eventsPath)
		widgetHandler:RemoveWidget()
		return
	end
	eventsFile:write(stringFormat('{"formatVersion":%d,"events":[\n', FORMAT_VERSION))
	classifyUnitDefs()
	collectTeamIDs()
	spSendCommands("specfullview 1")
	lastFrameTimer = spGetTimer()
	lastHeartbeatTimer = lastFrameTimer
	spEcho("Replay Analytics: active")
end

function widget:Shutdown()
	closeEventsFile("shutdown")
end

function widget:Update()
	if isQuitting or not lastFrameTimer then
		return
	end
	logHeartbeat()
	-- A server command the local player may send; the speed limit also applies before the game starts.
	if not speedCommandTimer then
		speedCommandTimer = spGetTimer()
		spSendCommands("setmaxspeed 1000", "setspeed 1000")
	end
	checkSpeedRaised()
	local frame = spGetGameFrame()
	if frame ~= lastFrame then
		lastFrame = frame
		lastFrameTimer = spGetTimer()
		return
	end
	local quitSeconds = frame > 0 and STALL_QUIT_SECONDS or PREGAME_QUIT_SECONDS
	if spDiffTimers(spGetTimer(), lastFrameTimer) > quitSeconds then
		quit(frame > 0 and "stalled" or "never started")
	end
end

function widget:GameFrame(frame)
	writePendingCommands(frame)
	readTeamResources()
	-- The skip only works once the game runs; the server then sends the rest of the replay as fast as it can.
	if not isSkipSent and frame >= 1 then
		isSkipSent = true
		spSendCommands("skip f99999999")
	end
end

function widget:UnitCreated(unitID, unitDefID, unitTeam, builderID)
	writeEvent(
		"unitCreated",
		addUnitPosition({
			unitID = unitID,
			unitDefID = referenceUnitDef(unitDefID),
			unitTeam = unitTeam,
			builderID = builderID,
		}, unitID)
	)
end

function widget:UnitFinished(unitID, unitDefID, unitTeam)
	writeEvent("unitFinished", { unitID = unitID, unitDefID = referenceUnitDef(unitDefID), unitTeam = unitTeam })
	logIdleIfNoOrders(unitID, unitDefID, unitTeam)
end

-- A unit's metal extraction is still set here: the engine resets it when it deletes the unit (CExtractorBuilding).
function widget:UnitDestroyed(unitID, unitDefID, unitTeam, attackerID, attackerDefID, attackerTeam, weaponDefID)
	local _, _, _, _, buildProgress = spGetUnitHealth(unitID)
	local fields = addUnitPosition({
		unitID = unitID,
		unitDefID = referenceUnitDef(unitDefID),
		unitTeam = unitTeam,
		buildProgress = buildProgress,
		attackerID = attackerID,
		attackerDefID = referenceUnitDef(attackerDefID),
		attackerTeam = attackerTeam,
		weaponDefID = referenceWeaponDef(weaponDefID),
	}, unitID)
	if isExtractorDef[unitDefID] then
		fields.metalExtraction = spGetUnitMetalExtraction(unitID)
	end
	writeEvent("unitDestroyed", fields)
end

function widget:UnitGiven(unitID, unitDefID, newTeam, oldTeam)
	writeEvent(
		"unitGiven",
		{ unitID = unitID, unitDefID = referenceUnitDef(unitDefID), newTeam = newTeam, oldTeam = oldTeam }
	)
	if not spGetUnitIsBeingBuilt(unitID) then
		logIdleIfNoOrders(unitID, unitDefID, newTeam)
	end
end

-- The command call-ins are logged for commanders, constructors and factories only: they tell when a builder is idle
-- and what it was ordered to do. cmdID < 0 is a build of unit def -cmdID.
local function isCommandLogged(unitDefID)
	return isBuilderDef[unitDefID] or isFactoryDef[unitDefID]
end

function widget:UnitIdle(unitID, unitDefID, unitTeam)
	if isCommandLogged(unitDefID) then
		writeEvent("unitIdle", { unitID = unitID, unitDefID = unitDefID, unitTeam = unitTeam })
	end
end

function widget:UnitCommand(unitID, unitDefID, unitTeam, cmdID, cmdParams, cmdOpts, _, playerID, fromSynced, fromLua)
	if isCommandLogged(unitDefID) then
		pendingCommands[#pendingCommands + 1] = {
			frame = spGetGameFrame(),
			isFactory = isFactoryDef[unitDefID],
			fields = {
				unitID = unitID,
				unitDefID = unitDefID,
				unitTeam = unitTeam,
				cmdID = cmdID < 0 and -referenceUnitDef(-cmdID) or cmdID,
				cmdParams = cmdParams,
				cmdOpts = cmdOpts and cmdOpts.coded,
				playerID = playerID,
				fromSynced = fromSynced,
				fromLua = fromLua,
			},
		}
	end
end

function widget:UnitCmdDone(unitID, unitDefID, unitTeam, cmdID, cmdParams, cmdOpts, cmdTag)
	if isCommandLogged(unitDefID) then
		writeEvent("unitCmdDone", {
			unitID = unitID,
			unitDefID = unitDefID,
			unitTeam = unitTeam,
			cmdID = cmdID < 0 and -referenceUnitDef(-cmdID) or cmdID,
			cmdParams = cmdParams,
			cmdOpts = cmdOpts and cmdOpts.coded,
			cmdTag = cmdTag,
		})
	end
end

function widget:TeamDied(teamID)
	writeEvent("teamDied", { teamID = teamID })
end

-- BAR before test-28576 (commit a86b3bfd13) calls it without winningAllyTeams: the event is then {} (no
-- winningAllyTeams), not [].
function widget:GameOver(winningAllyTeams)
	writePendingCommands()
	writeEvent("gameOver", jsonObject({ winningAllyTeams = winningAllyTeams }))
	quit("gameover")
end
