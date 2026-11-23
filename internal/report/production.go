package report

import (
	"strconv"

	"github.com/backbone81/bar-replay-analytics/internal/events"
)

// potentialProduction returns the production of the destroyed unit of unitDef, a finished one, in game (see
// Production).
//
// The sources add up, as the engine adds them (CUnit::SlowUpdate in rts/Sim/Units/Unit.cpp); a unit has one or two of
// them, the others are 0. A negative upkeep is income (BAR's solar collectors), a positive one is no production.
//
// An energy converter is converted by BAR's game_energy_conversion.lua: it converts up to customParams
// energyconv_capacity energy per second into energyconv_efficiency metal per energy. An unparsable param counts as 0.
func potentialProduction(unitDef events.UnitDef, destroyed *events.UnitDestroyed, game events.Game) Production {
	production := Production{
		Metal:  unitDef.MetalMake + max(0, -unitDef.MetalUpkeep) + destroyed.MetalExtraction,
		Energy: unitDef.EnergyMake + max(0, -unitDef.EnergyUpkeep) + unitDef.TidalGenerator*game.Tidal,
	}
	if unitDef.WindGenerator > 0 {
		production.Energy += min(game.AverageWindOrFallback(), unitDef.WindGenerator)
	}
	capacity := customParamFloat(unitDef, "energyconv_capacity")
	production.Metal += capacity * customParamFloat(unitDef, "energyconv_efficiency")
	production.EnergyUse = capacity
	return production
}

// customParamFloat returns the customParam name of unitDef as a number, 0 if it is missing or no number.
func customParamFloat(unitDef events.UnitDef, name string) float64 {
	value, err := strconv.ParseFloat(unitDef.CustomParams[name], 64)
	if err != nil {
		return 0
	}
	return value
}
