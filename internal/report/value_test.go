package report_test

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/backbone81/bar-replay-analytics/internal/events"
	"github.com/backbone81/bar-replay-analytics/internal/report"
)

var _ = Describe("Value", func() {
	It("adds up the finished units at the end of each interval by category, the first matching rule winning", func() {
		eventsFile := newValueEventsFile()
		addEvents(eventsFile,
			factoryFinished(0, 300, 3),     // factory: economy
			factoryFinished(0, 301, 21),    // armed unit: army
			factoryFinished(0, 302, 22),    // armed building: defense
			factoryFinished(0, 303, 23),    // armed energy building: economy
			factoryFinished(0, 304, 24),    // radar: other
			factoryFinished(0, 305, 25),    // armed constructor: economy
			factoryFinished(0, 306, 26),    // armed commander: economy
			unitCreated(300, 307, 21, 300), // a nanoframe does not count
		)

		Expect(valueAtEnd(eventsFile, 1)).To(Equal(report.Value{
			Army:    report.UnitValue{Metal: 100, Count: 1},
			Defense: report.UnitValue{Metal: 200, Count: 1},
			Economy: report.UnitValue{Metal: 3000, Count: 5},
			// The radar and the metal extractor of the test game, which has no unitgroup there.
			Other: report.UnitValue{Metal: 90, Count: 2},
		}))
	})

	It("moves a given unit's value at the frame it was given", func() {
		eventsFile := newValueEventsFile()
		addEvents(eventsFile,
			factoryFinished(0, 301, 21),
			events.Event{Frame: 900, UnitGiven: &events.UnitGiven{UnitID: 301, UnitDefID: 21, NewTeam: 0, OldTeam: 1}},
		)

		result, err := report.NewReport(newTestDemo(), newTestSetupScript(), eventsFile,
			report.WithOpeningLength(0), report.WithIntervalLength(30*time.Second))

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Players[1].Economy.Intervals[0].Value.Army.Count).To(Equal(0))
		Expect(result.Players[0].Economy.Intervals[0].Value.Army.Count).To(Equal(1))
	})

	It("counts a reused unit ID once, and not a unit which died in the interval's last frame", func() {
		eventsFile := newValueEventsFile()
		addEvents(eventsFile,
			factoryFinished(0, 301, 21),
			unitKilled(300, 301, 21, 1, 0),
			unitCreated(600, 301, 21, 200),
			factoryFinished(600, 301, 21),
			factoryFinished(600, 302, 22),
			unitKilled(1800, 302, 22, 1, 0),
		)

		value := valueAtEnd(eventsFile, 1)
		Expect(value.Army).To(Equal(report.UnitValue{Metal: 100, Count: 1}))
		Expect(value.Defense).To(BeZero())
	})
})

// newValueEventsFile returns the test events file with the unit defs of each value category.
func newValueEventsFile() *events.File {
	eventsFile := newTestEventsFile()
	eventsFile.UnitDefs[21] = events.UnitDef{Name: "corak", MetalCost: 100, CanMove: true, MaxWeaponRange: 300}
	eventsFile.UnitDefs[22] = events.UnitDef{Name: "corllt", MetalCost: 200, MaxWeaponRange: 500}
	eventsFile.UnitDefs[23] = events.UnitDef{
		Name: "corfus", MetalCost: 300, MaxWeaponRange: 100, CustomParams: map[string]string{"unitgroup": "energy"},
	}
	eventsFile.UnitDefs[24] = events.UnitDef{Name: "corrad", MetalCost: 40}
	eventsFile.UnitDefs[25] = events.UnitDef{
		Name: "corck", MetalCost: 100, CanMove: true, IsBuilder: true, MaxWeaponRange: 100,
	}
	eventsFile.UnitDefs[26] = events.UnitDef{
		Name: "corcom", MetalCost: 2100, CanMove: true, MaxWeaponRange: 300,
		CustomParams: map[string]string{"iscommander": "1"},
	}
	lab := factoryDef("corlab", "Bot Lab", "1")
	lab.MetalCost = 500
	eventsFile.UnitDefs[3] = lab
	return eventsFile
}

// valueAtEnd returns the value of the player with playerID at the end of the test game, in one interval.
func valueAtEnd(eventsFile *events.File, playerID int) report.Value {
	GinkgoHelper()
	result, err := report.NewReport(newTestDemo(), newTestSetupScript(), eventsFile)
	Expect(err).NotTo(HaveOccurred())
	return result.Players[playerID].Economy.Intervals[0].Value
}
