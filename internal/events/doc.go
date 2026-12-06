// Package events reads the events file, <replay name>_events.json, that the analytics widget
// (internal/replay/player/widget/template/dbg_replay_analytics.lua) writes while a replay plays back headless.
//
// The file is one JSON object:
//
//	{"formatVersion":1,"events":[
//	{"frame":0,"unitCreated":{...}},
//	{"frame":0,"unitFinished":{...}},
//	...
//	],"game":{...},"sides":[...],"teams":[...],"teamStats":{"<teamID>":[...]},"unitDefs":{"<unitDefID>":{...}},
//	"weaponDefs":{"<weaponDefID>":{...}},"end":{"frame":48227,"reason":"gameover"}}
//
// Each event has its game frame (GameSpeed per second) and one key, its name, that holds its fields. Events are named
// after the call-in or Spring function they come from in lower camel case (unitCreated is widget:UnitCreated,
// teamResources is Spring.GetTeamResources), fields after the call-in's parameters or the function's results
// (unitTeam, attackerDefID, metalStorage). Event has one pointer per event type, so json.Unmarshal decodes it as is.
// Unknown event types and fields are ignored, so a newer widget's file can still be read.
//
// Every event comes from a call-in; the widget samples nothing on a schedule of its own: TeamResources is read in
// GameFrame right after each statistics entry. What does not change during the game, or what the
// engine records itself, is written once after the events: Game, Sides, Teams, TeamStats (every 15 s), the UnitDefs
// the events and teams refer to, and the WeaponDefs the events and unit defs refer to.
//
// FormatVersion is the widget's FORMAT_VERSION: it increases whenever what the widget writes changes, so an events file
// of a lower version than the embedded widget's is outdated.
//
// ReadFormatVersion reads only FormatVersion and End, for a cheap check whether a file is current.
//
// End says why the widget stopped logging. Read and ReadFormatVersion accept only EndReasonGameOver: a file without End
// is incomplete (the engine crashed or was stopped), and any other reason means the rest of the game is missing.
//
// A field the widget leaves out is a pointer if its zero value is valid (e.g. team 0), else it reads as its zero value.
package events
