package report

import (
	"fmt"
	"math"
	"strconv"

	"github.com/backbone81/bar-replay-analytics/internal/events"
)

// BuildOrderEntry is one entry of a build order: a unit or building a player built.
type BuildOrderEntry struct {
	// Time is when the unit was finished.
	Time Duration `json:"time"`

	// Name is the name the BAR UI shows, like "Bot Lab".
	Name string `json:"name"`

	// Builder is the builder or factory which started the unit: its name the BAR UI shows, numbered per name in the
	// order its player got them, like "Bot Lab 1" or "Cortex Commander 1". Commanders and constructors have the
	// names of Player.Builders. Is empty if no player held the builder when it started the unit.
	Builder string `json:"builder"`

	// BuildRate is the unit's build time divided by the build speed of the builder which started it, over the time from
	// start to finish, rounded to two decimals. 1 is that builder alone with enough resources. Below 1, the team lacked
	// metal or energy, the builder paused, or a gadget slowed the build (AllowUnitBuildStep, e.g. builder priority).
	// Above 1, other builders assisted; whether there were enough resources for all of them is then unknown.
	BuildRate float64 `json:"buildRate"`
}

// newOpeningBuildOrders prepares the opening build order of each of numPlayers players, by player ID: every unit and
// building a player built (see builtUnits) and finished before Config.OpeningBuildOrderLength, in the order they were
// finished. Returns an error if the builder of a unit in a build order has no build speed.
func newOpeningBuildOrders(eventsFile *events.File, numPlayers int, config Config) ([][]BuildOrderEntry, error) {
	buildOrders := make([][]BuildOrderEntry, numPlayers)
	for i := range buildOrders {
		buildOrders[i] = []BuildOrderEntry{}
	}

	builderNames := newBuilderNames(eventsFile, numPlayers)
	buildOrderEnd := frames(config.OpeningBuildOrderLength)
	for unit := range builtUnits(eventsFile, numPlayers) {
		if float64(unit.finishFrame) >= buildOrderEnd {
			break
		}
		builder := eventsFile.UnitDefs[unit.builderDefID]
		if builder.BuildSpeed <= 0 {
			return nil, fmt.Errorf("unit %d finished at frame %d: its builder %q has no build speed",
				unit.unitID, unit.finishFrame, builder.Name)
		}
		unitDef := eventsFile.UnitDefs[unit.unitDefID]
		buildOrders[unit.playerID] = append(buildOrders[unit.playerID], BuildOrderEntry{
			Time:      unit.time(),
			Name:      unitDef.TranslatedHumanName,
			Builder:   builderNames.at(unit.builderID, unit.startFrame),
			BuildRate: buildRate(unitDef, builder, unit.finishFrame-unit.startFrame),
		})
	}
	return buildOrders, nil
}

// buildRate returns the build rate (BuildOrderEntry.BuildRate) of a unit of unitDef which builder took buildFrames to
// build. A builder adds its build speed per second to the unit's build progress, measured in build time, but only in
// frames its team can pay for (CUnit::AddBuildPower in rts/Sim/Units/Unit.cpp). builder must have a build speed and
// buildFrames must be positive.
func buildRate(unitDef events.UnitDef, builder events.UnitDef, buildFrames int) float64 {
	nominalFrames := unitDef.BuildTime / builder.BuildSpeed * GameSpeed
	return roundTo2(nominalFrames / float64(buildFrames))
}

// namedBuilder is one builder or factory while a player held it, with its numbered name (BuildOrderEntry.Builder).
type namedBuilder struct {
	// name is the numbered name.
	name string

	// span is the span the player held it. Its end is math.MaxInt while the player holds it.
	span frameSpan
}

// builderNames provides the numbered names of the builders and factories the players held, by unit ID, oldest first:
// unit IDs are reused once a unit died.
type builderNames map[int][]namedBuilder

// newBuilderNames names the builders and factories (unit defs which are builders, nano turrets included) each of
// numPlayers players held: from when a builder was finished for the player or given to it finished until it died or
// was given away, numbered per name and player in the order the player got them, as builderTracker numbers the
// commanders and constructors of Player.Builders.
func newBuilderNames(eventsFile *events.File, numPlayers int) builderNames {
	names := make(builderNames)
	numbers := make([]map[string]int, numPlayers)
	for i := range numbers {
		numbers[i] = make(map[string]int)
	}
	finished := make(map[int]bool)
	for _, event := range eventsFile.Events {
		switch {
		case event.UnitCreated != nil:
			delete(finished, event.UnitCreated.UnitID)
		case event.UnitFinished != nil:
			unit := event.UnitFinished
			finished[unit.UnitID] = true
			names.start(event.Frame, unit.UnitID, eventsFile.UnitDefs[unit.UnitDefID], unit.UnitTeam, numbers)
		case event.UnitDestroyed != nil:
			names.end(event.Frame, event.UnitDestroyed.UnitID)
			delete(finished, event.UnitDestroyed.UnitID)
		case event.UnitGiven != nil:
			given := event.UnitGiven
			names.end(event.Frame, given.UnitID)
			if finished[given.UnitID] {
				names.start(event.Frame, given.UnitID, eventsFile.UnitDefs[given.UnitDefID], given.NewTeam, numbers)
			}
		}
	}
	return names
}

// start names the unit with unitID of unitDef, which the player with playerID got at frame, if it is a builder and
// the player is one. numbers provides the last number given per name, by player ID.
func (n builderNames) start(frame int, unitID int, unitDef events.UnitDef, playerID int, numbers []map[string]int) {
	if !unitDef.IsBuilder || playerID < 0 || playerID >= len(numbers) {
		return
	}
	name := unitDef.TranslatedHumanName
	numbers[playerID][name]++
	n[unitID] = append(n[unitID], namedBuilder{
		name: name + " " + strconv.Itoa(numbers[playerID][name]),
		span: frameSpan{start: frame, end: math.MaxInt},
	})
}

// end ends the span of the builder with unitID at frame, if a player holds it.
func (n builderNames) end(frame int, unitID int) {
	builders := n[unitID]
	if len(builders) > 0 && builders[len(builders)-1].span.end == math.MaxInt {
		builders[len(builders)-1].span.end = frame
	}
}

// at returns the name of the builder with unitID at frame, or "" if no player held it then.
func (n builderNames) at(unitID int, frame int) string {
	for _, builder := range n[unitID] {
		if builder.span.start <= frame && frame <= builder.span.end {
			return builder.name
		}
	}
	return ""
}
