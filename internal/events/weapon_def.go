package events

// WeaponDef is a weapon def the events or unit defs refer to, with the fields of the engine's WeaponDefs the analysis
// needs.
type WeaponDef struct {
	// Name is the weapon def name, e.g. "windboom", the death explosion of a wind turbine.
	Name string `json:"name"`

	// DamageAreaOfEffect is the radius of the explosion's damage in elmos: the engine halves the areaOfEffect of the
	// weapon def file. A unit takes damage if its collision volume is within it (CGameHelper::DoExplosionDamage in
	// rts/Game/GameHelper.cpp).
	DamageAreaOfEffect float64 `json:"damageAreaOfEffect"`

	// ExplosionSpeed is how fast the explosion spreads, in elmos per frame. A unit near the center takes its damage at
	// once, one farther out up to MaxExplosionDelayFrames later.
	ExplosionSpeed float64 `json:"explosionSpeed"`

	// Range is the weapon's range in elmos.
	Range float64 `json:"range"`
}

// MaxExplosionDelayFrames is the most frames an explosion's damage reaches a unit after the explosion: the engine
// queues the damage of units away from the center in a ring of this many frames (CGameHelper::waitingDamages in
// rts/Game/GameHelper.h).
const MaxExplosionDelayFrames = 128
