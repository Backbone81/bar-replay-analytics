package report

import (
	"math"

	"github.com/backbone81/bar-replay-analytics/internal/events"
)

// deathExplosionCredits credits the units killed by a death explosion, and by the chain reaction it starts, to the
// unit which killed the unit that exploded.
//
// The engine fires a unit's death explosion as the unit dies, with the dying unit as its attacker
// (CUnit::ForcedKillUnit in rts/Sim/Units/Unit.cpp). A unit near the center takes its damage at once and dies with the
// exploded unit as attacker; one farther out takes it up to events.MaxExplosionDelayFrames later, and the engine looks
// the attacker up by unit ID only then (CGameHelper::Update in rts/Game/GameHelper.cpp): the exploded unit is usually
// gone, so the unit dies without attacker. Either way the unit which killed the exploded unit gets no credit, so a
// bomber which hits one wind turbine of a wind farm is credited with that one turbine, not with the farm.
//
// A unit killed by the death explosion of a unit of its own team or an ally is credited to the attacker of the exploded
// unit, which may be credited the same way: the credit runs down the chain. A unit killed by the explosion of an enemy
// unit stays credited to that unit, as the engine credits it; when the engine lost the attacker, the exploded unit is
// credited.
type deathExplosionCredits struct {
	// unitDefs provides the unit defs of the events file.
	unitDefs map[int]events.UnitDef

	// weaponDefs provides the weapon defs of the events file.
	weaponDefs map[int]events.WeaponDef

	// allyTeams provides the allyteam of every team but Gaia, by team ID.
	allyTeams map[int]int

	// exploded provides the units which died with a death explosion in the last events.MaxExplosionDelayFrames frames,
	// oldest first, with the attacker they are credited to.
	exploded []explodedUnit
}

// explodedUnit is a unit which died with a death explosion.
type explodedUnit struct {
	// frame is the frame the unit died at.
	frame int

	// destroyed is the unit's death, with the attacker it is credited to.
	destroyed events.UnitDestroyed

	// unitDef is the unit's unit def.
	unitDef events.UnitDef
}

// newDeathExplosionCredits returns the credits of the death explosions of the events file's units.
func newDeathExplosionCredits(eventsFile *events.File) *deathExplosionCredits {
	allyTeams := make(map[int]int, len(eventsFile.Teams))
	for _, team := range eventsFile.Teams {
		allyTeams[team.TeamID] = team.AllyTeam
	}
	return &deathExplosionCredits{
		unitDefs:   eventsFile.UnitDefs,
		weaponDefs: eventsFile.WeaponDefs,
		allyTeams:  allyTeams,
	}
}

// credit returns the destroyed unit, which died at frame, with the attacker it is credited to (see
// deathExplosionCredits): destroyed itself, or a copy with another attacker. Call it for every death in frame order:
// it remembers the units which explode.
func (c *deathExplosionCredits) credit(frame int, destroyed *events.UnitDestroyed) *events.UnitDestroyed {
	c.prune(frame)
	credited := destroyed
	if exploded := c.findExplosion(destroyed); exploded != nil {
		switch {
		case c.isAllied(exploded.destroyed.UnitTeam, destroyed.UnitTeam):
			credited = withAttacker(destroyed, exploded.destroyed.AttackerID, exploded.destroyed.AttackerDefID,
				exploded.destroyed.AttackerTeam)
		case destroyed.AttackerID == nil:
			credited = withAttacker(destroyed, new(exploded.destroyed.UnitID), new(exploded.destroyed.UnitDefID),
				new(exploded.destroyed.UnitTeam))
		}
	}
	if unitDef := c.unitDefs[destroyed.UnitDefID]; explodes(credited, unitDef) {
		c.exploded = append(c.exploded, explodedUnit{frame: frame, destroyed: *credited, unitDef: unitDef})
	}
	return credited
}

// isAllied returns true if the teams with teamA and teamB are the same or allies. Gaia is no ally.
func (c *deathExplosionCredits) isAllied(teamA, teamB int) bool {
	if teamA == teamB {
		return true
	}
	allyTeamA, okA := c.allyTeams[teamA]
	allyTeamB, okB := c.allyTeams[teamB]
	return okA && okB && allyTeamA == allyTeamB
}

// prune forgets the exploded units whose explosion can no longer damage a unit at frame.
func (c *deathExplosionCredits) prune(frame int) {
	first := 0
	for first < len(c.exploded) && frame-c.exploded[first].frame > events.MaxExplosionDelayFrames {
		first++
	}
	c.exploded = c.exploded[first:]
}

// findExplosion returns the exploded unit whose death explosion killed the destroyed unit, nil if no death explosion
// killed it. With an attacker, that is the attacker, if it exploded with the weapon that killed the unit; else a unit
// which died in the last events.MaxExplosionDelayFrames frames with that explosion, close enough for it to reach the
// unit, the latest first.
func (c *deathExplosionCredits) findExplosion(destroyed *events.UnitDestroyed) *explodedUnit {
	weaponDef, ok := c.weaponDefs[destroyed.WeaponDefID]
	if !ok {
		return nil
	}
	reach := weaponDef.DamageAreaOfEffect + c.unitDefs[destroyed.UnitDefID].Radius
	for i := len(c.exploded) - 1; i >= 0; i-- {
		exploded := &c.exploded[i]
		if !explodesWith(exploded.unitDef, destroyed.WeaponDefID) {
			continue
		}
		if destroyed.AttackerID != nil {
			if exploded.destroyed.UnitID == *destroyed.AttackerID {
				return exploded
			}
			continue
		}
		distance := math.Hypot(float64(exploded.destroyed.X-destroyed.X), float64(exploded.destroyed.Z-destroyed.Z))
		if distance <= reach {
			return exploded
		}
	}
	return nil
}

// explodes returns true if the destroyed unit of unitDef exploded as it died. The engine fires no explosion for a unit
// which was reclaimed or not finished (CUnit::ForcedKillUnit).
func explodes(destroyed *events.UnitDestroyed, unitDef events.UnitDef) bool {
	if unitDef.DeathExplosion == nil && unitDef.SelfDExplosion == nil {
		return false
	}
	return destroyed.BuildProgress >= 1 && destroyed.WeaponDefID != events.EnvDamageReclaimed
}

// explodesWith returns true if weaponDefID is the death or self-destruct explosion of unitDef.
func explodesWith(unitDef events.UnitDef, weaponDefID int) bool {
	return (unitDef.DeathExplosion != nil && *unitDef.DeathExplosion == weaponDefID) ||
		(unitDef.SelfDExplosion != nil && *unitDef.SelfDExplosion == weaponDefID)
}

// withAttacker returns a copy of destroyed with the attacker attackerID of unit def attackerDefID and team
// attackerTeam, each nil without an attacker.
func withAttacker(destroyed *events.UnitDestroyed, attackerID, attackerDefID, attackerTeam *int) *events.UnitDestroyed {
	credited := *destroyed
	credited.AttackerID = attackerID
	credited.AttackerDefID = attackerDefID
	credited.AttackerTeam = attackerTeam
	return &credited
}
