package report_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/backbone81/bar-replay-analytics/internal/events"
	"github.com/backbone81/bar-replay-analytics/internal/report"
)

// The test unit and weapon defs of death explosions: a wind turbine of player 0 explodes with windBoom, the Armada
// Commander of player 1 with commanderBlast.
const (
	windTurbineDefID = 20
	windBoom         = 50
	commanderBlast   = 51
)

var _ = Describe("Death explosion credits", func() {
	var eventsFile *events.File

	BeforeEach(func() {
		eventsFile = newTestEventsFile()
		eventsFile.UnitDefs[windTurbineDefID] = events.UnitDef{
			Name:                "armwin",
			TranslatedHumanName: "Wind Turbine",
			MetalCost:           40,
			Radius:              20,
			DeathExplosion:      new(windBoom),
			SelfDExplosion:      new(windBoom),
		}
		commander := eventsFile.UnitDefs[5]
		commander.DeathExplosion = new(commanderBlast)
		eventsFile.UnitDefs[5] = commander
		eventsFile.WeaponDefs = map[int]events.WeaponDef{
			1:              {Name: "armcomlaser", DamageAreaOfEffect: 8},
			windBoom:       {Name: "windboom", DamageAreaOfEffect: 90, ExplosionSpeed: 3},
			commanderBlast: {Name: "commanderexplosion", DamageAreaOfEffect: 350, ExplosionSpeed: 5},
		}
	})

	It("credits a chain reaction of a player's buildings to the enemy who killed the first one", func() {
		// The Armada Commander kills turbine 300. Its explosion kills 301 at once (attacker 300, of player 0), and 301's
		// explosion 302 later, without attacker. 303 dies the same way, but too far away from any explosion.
		addEvents(eventsFile,
			turbineDestroyed(4000, 300, 1000, 1000, new(200), new(5), new(1), 1),
			turbineDestroyed(4000, 301, 1048, 1000, new(300), new(windTurbineDefID), new(0), windBoom),
			turbineDestroyed(4010, 302, 1096, 1000, nil, nil, nil, windBoom),
			turbineDestroyed(4012, 303, 3000, 1000, nil, nil, nil, windBoom),
		)

		result, err := newIntervalReport(eventsFile)

		Expect(err).NotTo(HaveOccurred())
		Expect(unitType(result.Players[0].Combat.Total, "Wind Turbine")).To(Equal(report.UnitTypeCasualties{
			Name:     "Wind Turbine",
			Lost:     report.DeadUnits{Count: 4, Metal: 160},
			KilledBy: []string{"Armada Commander"},
		}))
		Expect(unitType(result.Players[1].Combat.Total, "Armada Commander").Killed).
			To(Equal(report.DeadUnits{Count: 3, Metal: 120}))
	})

	It("credits a unit killed by an enemy unit's explosion to that unit when the engine lost the attacker", func() {
		// The Cortex Commander kills the Armada Commander, whose explosion kills turbine 300 later, without attacker.
		addEvents(eventsFile,
			events.Event{Frame: 5000, UnitDestroyed: &events.UnitDestroyed{
				UnitID: 200, UnitDefID: 5, UnitTeam: 1, X: 1000, Z: 1000, BuildProgress: 1,
				AttackerID: new(100), AttackerDefID: new(1), AttackerTeam: new(0), WeaponDefID: 1,
			}},
			turbineDestroyed(5020, 300, 1200, 1000, nil, nil, nil, commanderBlast),
		)

		result, err := newIntervalReport(eventsFile)

		Expect(err).NotTo(HaveOccurred())
		Expect(unitType(result.Players[0].Combat.Total, "Wind Turbine").KilledBy).
			To(Equal([]string{"Armada Commander"}))
		Expect(unitType(result.Players[1].Combat.Total, "Armada Commander").Killed).
			To(Equal(report.DeadUnits{Count: 1, Metal: 40}))
	})

	// The second turbine dies without attacker after the first: it is not credited, so player 1 kills only what it
	// killed itself. A reclaimed turbine is no loss.
	DescribeTable("credits no one for an explosion which cannot have killed the unit",
		func(first events.Event, second events.Event, kills int, losses int) {
			addEvents(eventsFile, first, second)

			result, err := newIntervalReport(eventsFile)

			Expect(err).NotTo(HaveOccurred())
			Expect(unitType(result.Players[1].Combat.Total, "Armada Commander").Killed.Count).To(Equal(kills))
			Expect(unitType(result.Players[0].Combat.Total, "Wind Turbine").Lost.Count).To(Equal(losses))
		},
		Entry("an unfinished turbine, which does not explode",
			unfinished(turbineDestroyed(4000, 300, 1000, 1000, new(200), new(5), new(1), 1)),
			turbineDestroyed(4005, 301, 1048, 1000, nil, nil, nil, windBoom),
			1, 2,
		),
		Entry("a reclaimed turbine, which does not explode",
			turbineDestroyed(4000, 300, 1000, 1000, new(102), new(3), new(0), events.EnvDamageReclaimed),
			turbineDestroyed(4005, 301, 1048, 1000, nil, nil, nil, windBoom),
			0, 1,
		),
		Entry("an explosion more than 128 frames before",
			turbineDestroyed(4000, 300, 1000, 1000, new(200), new(5), new(1), 1),
			turbineDestroyed(4129, 301, 1048, 1000, nil, nil, nil, windBoom),
			1, 2,
		),
		Entry("an explosion too far away",
			turbineDestroyed(4000, 300, 1000, 1000, new(200), new(5), new(1), 1),
			turbineDestroyed(4005, 301, 1111, 1000, nil, nil, nil, windBoom),
			1, 2,
		),
		Entry("an explosion of another weapon",
			turbineDestroyed(4000, 300, 1000, 1000, new(200), new(5), new(1), 1),
			turbineDestroyed(4005, 301, 1048, 1000, nil, nil, nil, commanderBlast),
			1, 2,
		),
	)
})

// turbineDestroyed returns the death at frame of the finished wind turbine unitID of player 0 at x, z, killed by
// weaponDefID of the attacker, each nil without one.
//
//nolint:unparam
func turbineDestroyed(
	frame, unitID, x, z int,
	attackerID, attackerDefID, attackerTeam *int,
	weaponDefID int,
) events.Event {
	return events.Event{Frame: frame, UnitDestroyed: &events.UnitDestroyed{
		UnitID:        unitID,
		UnitDefID:     windTurbineDefID,
		UnitTeam:      0,
		X:             x,
		Z:             z,
		BuildProgress: 1,
		AttackerID:    attackerID,
		AttackerDefID: attackerDefID,
		AttackerTeam:  attackerTeam,
		WeaponDefID:   weaponDefID,
	}}
}

// unfinished returns the death event with the unit half built.
func unfinished(event events.Event) events.Event {
	event.UnitDestroyed.BuildProgress = 0.5
	return event
}

// unitType returns the casualties of the unit type name, empty ones if there are none.
func unitType(casualties report.Casualties, name string) report.UnitTypeCasualties {
	for _, unitType := range casualties.UnitTypes {
		if unitType.Name == name {
			return unitType
		}
	}
	return report.UnitTypeCasualties{}
}
