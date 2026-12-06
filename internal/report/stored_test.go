package report_test

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/backbone81/bar-replay-analytics/internal/demo"
	"github.com/backbone81/bar-replay-analytics/internal/events"
	"github.com/backbone81/bar-replay-analytics/internal/report"
)

var _ = Describe("Stored", func() {
	It("weights the level of each reading by the time until the next one", func() {
		economy := storedEconomy(newTestDemo(),
			teamResources(0, 0, 100, 0, 1000),
			teamResources(900, 0, 500, 0, 1000),
		)

		metal := economy.Intervals[0].Stored.Metal
		Expect(*metal.Average).To(BeNumerically("==", 300))
		Expect(*metal.Min).To(BeNumerically("==", 100))
		Expect(*metal.Max).To(BeNumerically("==", 500))
	})

	It("counts the time of the statistics periods in which the excess grew", func() {
		replay := newTestDemo()
		replay.TeamStats[0] = []demo.TeamStatistics{
			{Frame: 0}, {Frame: 450}, {Frame: 900, MetalExcess: 5}, {Frame: 1350, MetalExcess: 5}, {Frame: 1800, MetalExcess: 5},
		}

		economy := storedEconomy(replay)

		Expect(economy.Intervals[0].Stored.Metal.OverflowFraction).To(BeNumerically("==", 0.25))
		Expect(economy.Intervals[0].Stored.Energy.OverflowFraction).To(BeZero())
	})

	It("counts a level below 10% of a storage which changes as empty", func() {
		economy := storedEconomy(newTestDemo(),
			teamResources(0, 0, 0, 150, 1000),
			teamResources(900, 0, 0, 150, 2000),
		)

		energy := economy.Intervals[0].Stored.Energy
		Expect(*energy.EmptyFraction).To(BeNumerically("==", 0.5))
		Expect(*energy.StorageMax).To(BeNumerically("==", 2000))
		Expect(*energy.StorageEnd).To(BeNumerically("==", 2000))
	})

	It("weights the shorter last statistics period less over the whole game", func() {
		replay := newTestDemo()
		replay.TeamStats[0] = []demo.TeamStatistics{
			{Frame: 0}, {Frame: 450}, {Frame: 900}, {Frame: 1350}, {Frame: 1950, MetalExcess: 5},
		}

		economy := storedEconomy(replay, report.WithOpeningLength(0), report.WithIntervalLength(45*time.Second))

		Expect(economy.Intervals[0].Stored.Metal.OverflowFraction).To(BeZero())
		Expect(economy.Intervals[1].Stored.Metal.OverflowFraction).To(BeNumerically("==", 1))
		Expect(economy.Stored.Metal.OverflowFraction).To(BeNumerically("==", 0.25))
	})

	It("gives only the overflow fraction for an interval without readings", func() {
		economy := storedEconomy(newTestDemo(),
			teamResources(0, 0, 100, 0, 1000),
			report.WithOpeningLength(0),
			report.WithIntervalLength(30*time.Second),
		)

		Expect(economy.Intervals[0].Stored.Metal.Average).NotTo(BeNil())
		Expect(economy.Intervals[1].Stored.Metal.Average).To(BeNil())
		Expect(economy.Intervals[1].Stored.Metal.EmptyFraction).To(BeNil())
		Expect(economy.Intervals[1].Stored.Energy.OverflowFraction).To(BeNumerically("==", 1))
	})

	It("leaves out the readings from when the player died and weights the last one before only until then", func() {
		economy := storedEconomy(newTestDemo(),
			teamResources(0, 0, 100, 0, 1000),
			teamResources(900, 0, 500, 0, 1000),
			events.Event{Frame: 1200, TeamDied: &events.TeamDied{TeamID: 0}},
			teamResources(1200, 0, 900, 0, 1000),
		)

		metal := economy.Intervals[0].Stored.Metal
		Expect(*metal.Average).To(BeNumerically("==", 200))
		Expect(*metal.Max).To(BeNumerically("==", 500))
	})

	It("leaves out the readings after the end of the game", func() {
		economy := storedEconomy(newTestDemo(),
			teamResources(0, 0, 100, 0, 1000),
			teamResources(1900, 0, 900, 0, 1000),
		)

		Expect(*economy.Stored.Metal.Average).To(BeNumerically("==", 100))
		Expect(*economy.Stored.Metal.Max).To(BeNumerically("==", 100))
	})

	It("has nothing stored if the statistics history holds only the totals", func() {
		replay := newTestDemo()
		replay.TeamStats[0] = []demo.TeamStatistics{{Frame: 1950, MetalProduced: 420}}

		economy := storedEconomy(replay, teamResources(0, 0, 100, 0, 1000))

		Expect(economy.Stored).To(BeNil())
	})
})

// storedEconomy returns the economy of player 0 in the report of the test game with added, events or options.
func storedEconomy(replay *demo.Demo, added ...any) *report.Economy {
	GinkgoHelper()
	eventsFile := newTestEventsFile()
	var options []report.Option
	for _, item := range added {
		switch value := item.(type) {
		case events.Event:
			addEvents(eventsFile, value)
		case report.Option:
			options = append(options, value)
		}
	}
	result, err := report.NewReport(replay, newTestSetupScript(), eventsFile, options...)
	Expect(err).NotTo(HaveOccurred())
	return result.Players[0].Economy
}
