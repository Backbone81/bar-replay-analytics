package report

import (
	"sort"

	"github.com/backbone81/bar-replay-analytics/internal/events"
)

// Value provides the metal value and number of the finished units a player held, by category. Each unit counts in the
// first category whose rule it matches, checked in the order Economy, Army, Defense, Other (valueCategoryOf).
type Value struct {
	// Army provides the units with a weapon (events.UnitDef.MaxWeaponRange) which are no buildings (isBuilding) and not
	// in Economy.
	Army UnitValue `json:"army"`

	// Defense provides the buildings with a weapon which are not in Economy.
	Defense UnitValue `json:"defense"`

	// Economy provides the commanders, every builder (factories, construction turrets, constructors, resurrection
	// bots) and the units of unitgroup "metal" or "energy". The commander's metal cost (2700) counts here.
	Economy UnitValue `json:"economy"`

	// Other provides the rest, like radars, jammers and walls.
	Other UnitValue `json:"other"`
}

// UnitValue is the metal value and number of units.
type UnitValue struct {
	// Metal is the summed metal cost (events.UnitDef.MetalCost) of the units.
	Metal float64 `json:"metal"`

	// Count is the number of units.
	Count int `json:"count"`
}

// The value categories, see Value.
const (
	valueCategoryEconomy = "economy"
	valueCategoryArmy    = "army"
	valueCategoryDefense = "defense"
	valueCategoryOther   = "other"
)

// valueChange is the value a player held from frame on.
type valueChange struct {
	// frame is the frame from which on the player held it.
	frame int

	// held is the value the player held.
	held Value
}

// valueHistory is how the value a player held changed over the game, oldest first.
type valueHistory []valueChange

// heldUnit is a finished unit and who holds it.
type heldUnit struct {
	// playerID is the ID of the player holding it, or of another team, such as Gaia.
	playerID int

	// category is the value category of the unit, see Value.
	category string

	// metal is the unit's metal cost.
	metal float64
}

// newValueHistories prepares the value history of each of numPlayers players, by player ID: the finished units a player
// held, from when they were finished or given to it until they died or were given away.
func newValueHistories(eventsFile *events.File, numPlayers int) []valueHistory {
	histories := make([]valueHistory, numPlayers)
	// The finished units by unit ID, of all teams: one of a team which is no player may be given to one.
	units := make(map[int]heldUnit)
	for _, event := range eventsFile.Events {
		switch {
		case event.UnitFinished != nil:
			finished := event.UnitFinished
			unitDef := eventsFile.UnitDefs[finished.UnitDefID]
			unit := heldUnit{playerID: finished.UnitTeam, category: valueCategoryOf(unitDef), metal: unitDef.MetalCost}
			units[finished.UnitID] = unit
			unit.addTo(histories, event.Frame, 1)
		case event.UnitDestroyed != nil:
			if unit, ok := units[event.UnitDestroyed.UnitID]; ok {
				delete(units, event.UnitDestroyed.UnitID)
				unit.addTo(histories, event.Frame, -1)
			}
		case event.UnitGiven != nil:
			if unit, ok := units[event.UnitGiven.UnitID]; ok {
				unit.addTo(histories, event.Frame, -1)
				unit.playerID = event.UnitGiven.NewTeam
				units[event.UnitGiven.UnitID] = unit
				unit.addTo(histories, event.Frame, 1)
			}
		}
	}
	return histories
}

// valueCategoryOf returns the value category of unitDef, see Value.
func valueCategoryOf(unitDef events.UnitDef) string {
	// BAR checks only whether a unit def has the param (e.g. luarules/gadgets/game_logger.lua).
	_, isCommander := unitDef.CustomParams["iscommander"]
	unitGroup := unitDef.CustomParams["unitgroup"]
	switch {
	case isCommander || unitDef.IsBuilder || unitGroup == "metal" || unitGroup == "energy":
		return valueCategoryEconomy
	case unitDef.MaxWeaponRange > 0 && !isBuilding(unitDef):
		return valueCategoryArmy
	case unitDef.MaxWeaponRange > 0:
		return valueCategoryDefense
	}
	return valueCategoryOther
}

// addTo adds delta units of u to the value its holder holds from frame on, in histories by player ID, unless the holder
// is no player.
func (u heldUnit) addTo(histories []valueHistory, frame int, delta int) {
	if u.playerID < 0 || u.playerID >= len(histories) {
		return
	}
	histories[u.playerID] = histories[u.playerID].add(frame, u.category, u.metal, delta)
}

// add returns h with delta units of metal value each added to category from frame on. frame must not be before the
// frame of the last change. Several changes in one frame make one change.
func (h valueHistory) add(frame int, category string, metal float64, delta int) valueHistory {
	var held Value
	if len(h) > 0 {
		held = h[len(h)-1].held
	}
	unitValue := held.of(category)
	unitValue.Metal += float64(delta) * metal
	unitValue.Count += delta
	if len(h) > 0 && h[len(h)-1].frame == frame {
		h[len(h)-1].held = held
		return h
	}
	return append(h, valueChange{frame: frame, held: held})
}

// of returns the value of category.
func (v *Value) of(category string) *UnitValue {
	switch category {
	case valueCategoryEconomy:
		return &v.Economy
	case valueCategoryArmy:
		return &v.Army
	case valueCategoryDefense:
		return &v.Defense
	}
	return &v.Other
}

// at returns the value held at the end of frame: after the changes in frame.
func (h valueHistory) at(frame int) Value {
	i := sort.Search(len(h), func(i int) bool { return h[i].frame > frame })
	if i == 0 {
		return Value{}
	}
	return h[i-1].held
}
