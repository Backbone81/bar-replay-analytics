package events

// UnitDef is a unit def the events refer to, with the fields of the engine's UnitDefs the analysis needs.
type UnitDef struct {
	// Name is the unit def name, e.g. "corcom".
	Name string `json:"name"`

	// TranslatedHumanName is the name the UI shows, e.g. "Cortex Commander".
	TranslatedHumanName string `json:"translatedHumanName"`

	// MetalCost is the metal it costs to build.
	MetalCost float64 `json:"metalCost"`

	// EnergyCost is the energy it costs to build.
	EnergyCost float64 `json:"energyCost"`

	// BuildTime is the build time in build power units.
	BuildTime float64 `json:"buildTime"`

	// IsFactory is true for factories.
	IsFactory bool `json:"isFactory"`

	// IsBuilder is true for units that build: commanders, constructors, nano turrets and factories.
	IsBuilder bool `json:"isBuilder"`

	// CanMove is true for mobile units. BAR sets it for factories too, so they can give their units move orders.
	CanMove bool `json:"canMove"`

	// BuildSpeed is the build power of a builder: the build time it builds per second. 0 for other units.
	BuildSpeed float64 `json:"buildSpeed"`

	// BuildDistance is how far a builder builds from, in elmos.
	BuildDistance float64 `json:"buildDistance"`

	// CanResurrect is true for units that can resurrect wrecks.
	CanResurrect bool `json:"canResurrect"`

	// ExtractsMetal is the metal extraction factor of a metal extractor, 0 for other units.
	ExtractsMetal float64 `json:"extractsMetal"`

	// EnergyMake is the energy the unit makes per second.
	EnergyMake float64 `json:"energyMake"`

	// MetalMake is the metal the unit makes per second, e.g. a commander's. Energy converters make metal through a BAR
	// gadget instead, see CustomParams.
	MetalMake float64 `json:"metalMake"`

	// MetalUpkeep is the metal the unit uses per second while it is on. A negative upkeep is income: the engine adds it
	// while the unit is on (CUnit::SlowUpdate in rts/Sim/Units/Unit.cpp).
	MetalUpkeep float64 `json:"metalUpkeep"`

	// EnergyUpkeep is the energy the unit uses per second while it is on, like MetalUpkeep. BAR's solar collectors make
	// their energy with a negative upkeep, not with EnergyMake.
	EnergyUpkeep float64 `json:"energyUpkeep"`

	// WindGenerator is the maximum energy of a wind generator, 0 for other units. It makes the current wind strength
	// per second, at most this (CUnit::UpdateWind in rts/Sim/Units/Unit.cpp).
	WindGenerator float64 `json:"windGenerator"`

	// TidalGenerator is the energy a tidal generator makes per second at tidal strength 1 (Game.Tidal), 0 for other
	// units.
	TidalGenerator float64 `json:"tidalGenerator"`

	// MaxWeaponRange is the range of the unit's longest-range weapon in elmos, 0 without weapons.
	MaxWeaponRange float64 `json:"maxWeaponRange"`

	// Radius is the radius of the unit's model in elmos.
	Radius float64 `json:"radius"`

	// MetalStorage is the metal storage the unit adds to its team.
	MetalStorage float64 `json:"metalStorage"`

	// EnergyStorage is the energy storage the unit adds to its team.
	EnergyStorage float64 `json:"energyStorage"`

	// SightDistance is how far the unit sees, in elmos.
	SightDistance float64 `json:"sightDistance"`

	// AirSightDistance is how far the unit sees aircraft, in elmos.
	AirSightDistance float64 `json:"airSightDistance"`

	// RadarDistance is the range of the unit's radar in elmos, 0 without one.
	RadarDistance float64 `json:"radarDistance"`

	// SonarDistance is the range of the unit's sonar in elmos, 0 without one.
	SonarDistance float64 `json:"sonarDistance"`

	// RadarDistanceJam is the range of the unit's radar jammer in elmos, 0 without one.
	RadarDistanceJam float64 `json:"radarDistanceJam"`

	// Speed is the unit's maximum speed in elmos per second, 0 for buildings.
	Speed float64 `json:"speed"`

	// Health is the unit's maximum health.
	Health float64 `json:"health"`

	// Weapons provides the unit's weapons in the order of the unit def.
	// Is empty for a unit without weapons.
	Weapons []UnitWeapon `json:"weapons"`

	// DeathExplosion is the weapon def of the explosion the unit makes when it dies, a key of File.WeaponDefs. The
	// engine fires it as the unit dies, with the dying unit as its attacker (CUnit::ForcedKillUnit in
	// rts/Sim/Units/Unit.cpp).
	// Is nil if the unit does not explode.
	DeathExplosion *int `json:"deathExplosion,omitempty"`

	// SelfDExplosion is the weapon def of the explosion the unit makes when it self-destructs, like DeathExplosion.
	// Is nil if the unit does not explode.
	SelfDExplosion *int `json:"selfDExplosion,omitempty"`

	// CustomParams provides BAR's customParams the analysis needs, as strings as Lua sees them: "techlevel",
	// "unitgroup" (e.g. "builder" or "aa"), "iscommander", and of an energy converter "energyconv_capacity" (the energy
	// it converts per second) and "energyconv_efficiency" (the metal it makes per energy). A param the unit def does not
	// set is missing.
	CustomParams map[string]string `json:"customParams"`
}

// UnitWeapon is a weapon of a unit def.
type UnitWeapon struct {
	// WeaponDef is the weapon's weapon def, a key of File.WeaponDefs.
	WeaponDef int `json:"weaponDef"`

	// OnlyTargets provides the sorted BAR unit category names the weapon may aim at (the unit file's
	// onlytargetcategory, lower case): the engine aims it only at units in one of them. "May aim at" says nothing about
	// how well it hits, or whether it can fire into water.
	// Is empty for a weapon that may aim at every category.
	OnlyTargets []string `json:"onlyTargets"`
}
