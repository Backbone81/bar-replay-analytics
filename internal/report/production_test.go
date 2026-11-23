package report_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/backbone81/bar-replay-analytics/internal/events"
	"github.com/backbone81/bar-replay-analytics/internal/report"
)

var _ = Describe("Production lost", func() {
	var eventsFile *events.File

	BeforeEach(func() {
		eventsFile = newTestEventsFile()
		eventsFile.Game.WindMin = 1
		eventsFile.Game.WindMax = 19
		eventsFile.Game.Tidal = 18
		eventsFile.UnitDefs[30] = events.UnitDef{
			Name: "armwin", TranslatedHumanName: "Wind Turbine", MetalCost: 40, EnergyCost: 175, WindGenerator: 25,
		}
		eventsFile.UnitDefs[31] = events.UnitDef{
			Name: "armmakr", TranslatedHumanName: "Energy Converter", MetalCost: 1, EnergyCost: 1150,
			CustomParams: map[string]string{"energyconv_capacity": "70", "energyconv_efficiency": "0.01429"},
		}
		eventsFile.UnitDefs[32] = events.UnitDef{
			Name: "armtide", TranslatedHumanName: "Tidal Generator", MetalCost: 90, EnergyCost: 875, TidalGenerator: 1,
		}
		eventsFile.UnitDefs[33] = events.UnitDef{
			Name: "armsolar", TranslatedHumanName: "Solar Collector", MetalCost: 155, EnergyCost: 0, EnergyUpkeep: -20,
		}
	})

	It("counts a wind turbine with BAR's average wind of the map", func() {
		eventsFile.Game.AverageWind = 14.2

		Expect(lostUnits(eventsFile, "Wind Turbine", unitKilled(4000, 300, 30, 0, 1), unitKilled(4001, 301, 30, 0, 1))).
			To(Equal(report.DeadUnits{
				Count:      2,
				Metal:      80,
				Energy:     350,
				Production: report.Production{Energy: 28.4},
			}))
	})

	It("counts a wind turbine with BAR's fallback without an average wind of the game", func() {
		Expect(lostUnits(eventsFile, "Wind Turbine", unitKilled(4000, 300, 30, 0, 1)).Production).
			To(Equal(report.Production{Energy: 14.3})) // max(1, 19 * 0.75) = 14.25
	})

	It("counts a wind turbine with at most its maximum", func() {
		eventsFile.Game.AverageWind = 26

		Expect(lostUnits(eventsFile, "Wind Turbine", unitKilled(4000, 300, 30, 0, 1)).Production).
			To(Equal(report.Production{Energy: 25}))
	})

	It("counts an energy converter with the metal it makes of its capacity and the energy it uses", func() {
		Expect(lostUnits(eventsFile, "Energy Converter", unitKilled(4000, 300, 31, 0, 1)).Production).
			To(Equal(report.Production{Metal: 1, EnergyUse: 70}))
	})

	It("counts a metal extractor with what it extracted, and a commander with the metal it makes", func() {
		extractor := unitKilled(4000, 302, 2, 0, 1)
		extractor.UnitDestroyed.MetalExtraction = 2.04
		commander := eventsFile.UnitDefs[1]
		commander.MetalMake = 2
		commander.EnergyMake = 25
		eventsFile.UnitDefs[1] = commander

		Expect(lostUnits(eventsFile, "Metal Extractor", extractor).Production).To(Equal(report.Production{Metal: 2}))
		Expect(lostUnits(eventsFile, "Cortex Commander", unitKilled(4100, 100, 1, 0, 1)).Production).
			To(Equal(report.Production{Metal: 2, Energy: 25}))
	})

	It("counts a tidal generator with the map's tidal strength, and a solar collector's negative upkeep", func() {
		Expect(lostUnits(eventsFile, "Tidal Generator", unitKilled(4000, 300, 32, 0, 1)).Production).
			To(Equal(report.Production{Energy: 18}))
		Expect(lostUnits(eventsFile, "Solar Collector", unitKilled(4100, 301, 33, 0, 1)).Production).
			To(Equal(report.Production{Energy: 20}))
	})

	It("counts no production of a unit with a positive upkeep, which uses resources", func() {
		eventsFile.UnitDefs[34] = events.UnitDef{
			Name: "armrad", TranslatedHumanName: "Radar Tower", MetalCost: 55, EnergyUpkeep: 15,
		}

		Expect(lostUnits(eventsFile, "Radar Tower", unitKilled(4000, 300, 34, 0, 1)).Production).
			To(Equal(report.Production{}))
	})

	It("counts no production of an unfinished unit, and its energy by build progress", func() {
		eventsFile.Game.AverageWind = 14.2
		turbine := unitKilled(4000, 300, 30, 0, 1)
		turbine.UnitDestroyed.BuildProgress = 0.5

		Expect(lostUnits(eventsFile, "Wind Turbine", turbine)).To(Equal(report.DeadUnits{Count: 1, Metal: 20, Energy: 88}))
	})

	It("adds the production to the kills of the killer", func() {
		eventsFile.Game.AverageWind = 14.2
		addEvents(eventsFile, unitKilled(4000, 300, 30, 0, 1))

		result, err := newIntervalReport(eventsFile)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Players[1].Combat.Total.Killed.Production).To(Equal(report.Production{Energy: 14.2}))
	})
})

// lostUnits adds the events to eventsFile and returns the units of player 0's unit type name lost in its report.
func lostUnits(eventsFile *events.File, name string, added ...events.Event) report.DeadUnits {
	GinkgoHelper()
	addEvents(eventsFile, added...)
	result, err := newIntervalReport(eventsFile)
	Expect(err).NotTo(HaveOccurred())
	return unitType(result.Players[0].Combat.Total, name).Lost
}
