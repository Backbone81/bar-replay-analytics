package events

// Game is the game that was played, from the engine's Lua Game table.
type Game struct {
	// MapName is the map's name, e.g. "Argent Strata 1.1".
	MapName string `json:"mapName"`

	// MapSizeX is the map's size along x in elmos.
	MapSizeX int `json:"mapSizeX"`

	// MapSizeZ is the map's size along z in elmos.
	MapSizeZ int `json:"mapSizeZ"`

	// GameName is the game's name without version, e.g. "Beyond All Reason".
	GameName string `json:"gameName"`

	// GameVersion is the game's version, e.g. "test-31720-0f97aa5".
	GameVersion string `json:"gameVersion"`

	// MaxUnits is the maximum number of units. A command's target ID (e.g. UnitCommand.CmdParams of a reclaim) of at
	// least MaxUnits is a feature: featureID + MaxUnits.
	MaxUnits int `json:"maxUnits"`

	// WindMin is the map's minimum wind strength.
	WindMin float64 `json:"windMin"`

	// WindMax is the map's maximum wind strength.
	WindMax float64 `json:"windMax"`

	// AverageWind is the map's average wind strength as BAR's UI shows it: getAverageWind of the game's
	// common/wind_functions.lua, from a Monte Carlo simulation of the engine's wind between WindMin and WindMax.
	// Is 0 if the game has no such function (BAR before 2025-11-22), see Game.AverageWindOrFallback.
	AverageWind float64 `json:"averageWind,omitempty"`

	// Tidal is the map's tidal strength: the energy per second of a tidal generator with UnitDef.TidalGenerator 1.
	Tidal float64 `json:"tidal"`

	// MetalSpots provides the map's metal extractor spots as BAR finds them (metalSpotsList of WG.resource_spot_finder,
	// common/upgets/api_resource_spot_finder.lua), rounded to whole elmos. Is empty if BAR had none to give: before it
	// had the spot finder, or on a metal map.
	MetalSpots []Position `json:"metalSpots,omitempty"`

	// GeoSpots provides the map's geothermal vents as BAR finds them (geoSpotsList of WG.resource_spot_finder), like
	// MetalSpots.
	GeoSpots []Position `json:"geoSpots,omitempty"`
}

// AverageWindOrFallback returns AverageWind, or if it is 0 the fallback of BAR's getAverageWind for wind ranges it has
// no simulated average of: the larger of WindMin and 3/4 of WindMax.
func (g Game) AverageWindOrFallback() float64 {
	if g.AverageWind > 0 {
		return g.AverageWind
	}
	return max(g.WindMin, g.WindMax*0.75) //nolint:mnd // BAR's formula
}
