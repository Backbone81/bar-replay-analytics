package aggregate_test

import (
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/backbone81/bar-replay-analytics/internal/aggregate"
	"github.com/backbone81/bar-replay-analytics/internal/replay/player/widget"
	"github.com/backbone81/bar-replay-analytics/internal/report"
	"github.com/backbone81/bar-replay-analytics/internal/tdf"
)

func TestAggregate(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Aggregate Suite")
}

// testMap is the map of the games of newTestReport.
const testMap = "Isidis crack 1.1"

// newTestReport returns the report of a 1v1 on testMap which winner, playing Cortex, won against "Loser", with an
// economy interval per entry of metalIncome: each a minute long, the first one from 0:00, metal produced per second as
// given, and a last interval of 30 s with a metal income of 1000, which the aggregate leaves out. The winner's opening
// build order is a Metal Extractor at 0:20 and a Bot Lab at 1:30, both by the commander, and its first finished units
// the same.
func newTestReport(winner string, metalIncome ...float64) *report.Report {
	intervals := make([]report.EconomyInterval, 0, len(metalIncome)+1)
	for i, income := range append(metalIncome, 1000) {
		start := time.Duration(i) * time.Minute
		end := start + time.Minute
		if i == len(metalIncome) {
			end = start + 30*time.Second
		}
		intervals = append(intervals, report.EconomyInterval{
			Time: report.Interval{Start: report.Duration(start), End: report.Duration(end)},
			PerSecond: report.Resources{
				Metal: report.Resource{Produced: income},
			},
		})
	}
	return &report.Report{
		FormatVersion:       report.FormatVersion,
		EventsFormatVersion: widget.FormatVersion,
		Metadata: report.Metadata{
			GameVersion:  "Beyond All Reason test-31756-0d4c3c3",
			Map:          testMap,
			StartTime:    time.Date(2026, 7, 14, 1, 50, 25, 0, time.UTC),
			WinningTeams: []int{0},
			ModOptions:   newModOptions(""),
		},
		Teams: []report.Team{
			{TeamID: 0, PlayerIDs: []int{0}, Won: true},
			{TeamID: 1, PlayerIDs: []int{1}},
		},
		Players: []report.Player{
			{
				PlayerID:         0,
				TeamID:           0,
				Name:             winner,
				Faction:          "Cortex",
				IncomeMultiplier: 1,
				Economy:          &report.Economy{Intervals: intervals},
				OpeningBuildOrder: []report.BuildOrderEntry{
					buildOrderEntry(20*time.Second, "Metal Extractor", "Cortex Commander 1"),
					buildOrderEntry(90*time.Second, "Bot Lab", "Cortex Commander 1"),
				},
				FirstFinished: []report.FirstFinishedEntry{
					{Time: report.Duration(20 * time.Second), Name: "Metal Extractor"},
					{Time: report.Duration(90 * time.Second), Name: "Bot Lab"},
				},
			},
			{
				PlayerID:         1,
				TeamID:           1,
				Name:             "Loser",
				Faction:          "Armada",
				IncomeMultiplier: 1,
			},
		},
	}
}

// buildOrderEntry returns the build order entry of a unit name finished at time, started by builder.
func buildOrderEntry(finished time.Duration, name string, builder string) report.BuildOrderEntry {
	return report.BuildOrderEntry{Time: report.Duration(finished), Name: name, Builder: builder, BuildRate: 1}
}

// withBuildOrder returns r with the winner's opening build order set to entries.
func withBuildOrder(r *report.Report, entries ...report.BuildOrderEntry) *report.Report {
	r.Players[0].OpeningBuildOrder = entries
	return r
}

// newModOptions returns the modoptions section of a setup script, from its values as in the script, like
// "quick_start=enabled;".
func newModOptions(values string) tdf.Section {
	GinkgoHelper()
	script, err := tdf.Parse("[modoptions] {" + values + "}")
	Expect(err).NotTo(HaveOccurred())
	return *script.Section("modoptions")
}

// testConfig is DefaultConfig for groups of any size, as the tests have few players.
var testConfig = aggregate.Config{
	BuildOrderDepth:    aggregate.DefaultConfig.BuildOrderDepth,
	BuildOrderMinShare: aggregate.DefaultConfig.BuildOrderMinShare,
	MinPlayers:         1,
}

// aggregateOf returns the groups of the aggregate of reports with config.
func aggregateOf(config aggregate.Config, reports ...*report.Report) []aggregate.Group {
	GinkgoHelper()
	aggregator, err := aggregate.NewAggregator(config)
	Expect(err).NotTo(HaveOccurred())
	for _, r := range reports {
		aggregator.Add(r)
	}
	groups, _ := aggregator.Aggregate()
	return groups
}

// onlyGroup returns the only group of groups.
func onlyGroup(groups []aggregate.Group) aggregate.Group {
	GinkgoHelper()
	Expect(groups).To(HaveLen(1))
	return groups[0]
}

// stepNames returns the names of steps.
func stepNames(steps []aggregate.BuildOrderStep) []string {
	names := make([]string, len(steps))
	for i, step := range steps {
		names[i] = step.Name
	}
	return names
}
