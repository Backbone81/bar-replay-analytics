package aggregate_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/backbone81/bar-replay-analytics/internal/aggregate"
	"github.com/backbone81/bar-replay-analytics/internal/report"
)

var _ = Describe("Aggregator", func() {
	Context("filter", func() {
		It("aggregates a standard 1v1 of two humans", func() {
			aggregator, err := aggregate.NewAggregator(testConfig)
			Expect(err).NotTo(HaveOccurred())

			Expect(aggregator.Add(newTestReport("Winner", 10))).To(BeEmpty())

			Expect(aggregator.Replays()).To(Equal(1))
			Expect(aggregator.Skipped()).To(BeEmpty())
			groups, small := aggregator.Aggregate()
			Expect(small).To(BeZero())
			group := onlyGroup(groups)
			Expect(group.Map).To(Equal(testMap))
			Expect(group.Faction).To(Equal("Cortex"))
			Expect(group.Games).To(Equal(1))
			Expect(group.UniquePlayers).To(Equal(1))
		})

		DescribeTable("skips a game which is not standard, and counts why",
			func(change func(r *report.Report), reason aggregate.SkipReason) {
				r := newTestReport("Winner", 10)
				change(r)
				aggregator, err := aggregate.NewAggregator(testConfig)
				Expect(err).NotTo(HaveOccurred())

				Expect(aggregator.Add(r)).To(Equal(reason))

				groups, _ := aggregator.Aggregate()
				Expect(groups).To(BeEmpty())
				Expect(aggregator.Replays()).To(Equal(1))
				Expect(aggregator.Skipped()).To(Equal(map[aggregate.SkipReason]int{reason: 1}))
			},
			Entry("with three players", addThirdPlayer, aggregate.SkipNotDuel),
			Entry("with a player of shared control", shareControl, aggregate.SkipNotDuel),
			Entry("with an AI", makeLoserAI, aggregate.SkipAI),
			Entry("with quick start", enableQuickStart, aggregate.SkipGameOptions),
			Entry("with a resource income multiplier", multiplyIncome, aggregate.SkipGameOptions),
			Entry("with a bonus for a player", giveBonus, aggregate.SkipIncomeMultiplier),
			Entry("without a winner", removeWinner, aggregate.SkipNoWinner),
			Entry("with the winner's faction Random", makeWinnerRandom, aggregate.SkipUnknownFaction),
		)

		It("aggregates game options at their defaults, however the setup script spells them", func() {
			r := newTestReport("Winner", 10)
			r.Metadata.ModOptions = newModOptions(
				"evocom=false; startmetal=1000.0; multiplier_buildpower=1; map_tidal=Unchanged; draft_mode=random;")

			Expect(onlyGroup(aggregateOf(testConfig, r)).Games).To(Equal(1))
		})
	})

	Context("NonDefaultGameOptions", func() {
		It("names the options away from their defaults, sorted", func() {
			modOptions := newModOptions(
				"startmetal=2000; evocom=1; multiplier_weapondamage=1.5; quick_start=default; draft_mode=random;")

			Expect(aggregate.NonDefaultGameOptions(modOptions)).
				To(Equal([]string{"evocom", "multiplier_weapondamage", "startmetal"}))
		})
	})

	Context("groups", func() {
		It("groups by the exact map name and the winner's faction, sorted", func() {
			armada := newTestReport("A", 10)
			armada.Players[0].Faction = "Armada"
			otherVersion := newTestReport("B", 10)
			otherVersion.Metadata.Map = "Isidis crack 1.0"

			groups := aggregateOf(testConfig, newTestReport("C", 10), armada, otherVersion)

			Expect(groups).To(HaveLen(3))
			Expect([]string{groups[0].Map, groups[0].Faction}).To(Equal([]string{"Isidis crack 1.0", "Cortex"}))
			Expect([]string{groups[1].Map, groups[1].Faction}).To(Equal([]string{testMap, "Armada"}))
			Expect([]string{groups[2].Map, groups[2].Faction}).To(Equal([]string{testMap, "Cortex"}))
		})
	})

	Context("min players", func() {
		It("leaves out groups with fewer unique players than the minimum, however many games they have", func() {
			config := testConfig
			config.MinPlayers = 2
			aggregator, err := aggregate.NewAggregator(config)
			Expect(err).NotTo(HaveOccurred())
			armada := newTestReport("C", 10)
			armada.Players[0].Faction = "Armada"
			for _, r := range []*report.Report{
				newTestReport("A", 10), newTestReport("B", 10), armada, newTestReport("C", 10), newTestReport("C", 10),
			} {
				aggregator.Add(r)
			}

			groups, small := aggregator.Aggregate()

			Expect(small).To(Equal(1))
			Expect(groups).To(HaveLen(1))
			Expect(groups[0].Faction).To(Equal("Cortex"))
			Expect(groups[0].UniquePlayers).To(Equal(3))
		})

		It("keeps the economy intervals reached by fewer players", func() {
			config := testConfig
			config.MinPlayers = 2

			group := onlyGroup(aggregateOf(config, newTestReport("A", 10, 20), newTestReport("B", 10)))

			Expect(group.Economy).To(HaveLen(2))
			Expect(group.Economy[1].UniquePlayers).To(Equal(1))
		})
	})

	Context("economy", func() {
		It("weighs each player's games 1 together", func() {
			// Unweighted, the percentiles of 10, 10, 10 and 40 would be 10, 10 and 25.
			group := onlyGroup(aggregateOf(testConfig,
				newTestReport("A", 10), newTestReport("A", 10), newTestReport("A", 10), newTestReport("B", 40)))

			Expect(group.Economy).To(HaveLen(1))
			Expect(group.Economy[0].Games).To(Equal(4))
			Expect(group.Economy[0].UniquePlayers).To(Equal(2))
			Expect(group.Economy[0].PerSecond.Metal.Produced).
				To(Equal(aggregate.Percentiles{P25: 10, P50: 17.5, P75: 40}))
		})

		It("interpolates the percentiles of equal weights between the values", func() {
			group := onlyGroup(aggregateOf(testConfig,
				newTestReport("A", 10), newTestReport("B", 20), newTestReport("C", 30), newTestReport("D", 40)))

			Expect(group.Economy[0].PerSecond.Metal.Produced).
				To(Equal(aggregate.Percentiles{P25: 15, P50: 25, P75: 35}))
		})

		It("leaves out each game's last interval and counts in each interval only the games which reach it", func() {
			group := onlyGroup(aggregateOf(testConfig,
				newTestReport("A", 10, 20, 30), newTestReport("B", 10)))

			Expect(group.Economy).To(HaveLen(3))
			Expect(group.Economy[0].Time.String()).To(Equal("0:00-1:00"))
			Expect(group.Economy[0].Games).To(Equal(2))
			Expect(group.Economy[1].Time.String()).To(Equal("1:00-2:00"))
			Expect(group.Economy[1].Games).To(Equal(1))
			Expect(group.Economy[1].PerSecond.Metal.Produced.P50).To(Equal(20.0))
			Expect(group.Economy[2].Time.String()).To(Equal("2:00-3:00"))
			Expect(group.Economy[2].PerSecond.Metal.Produced.P50).To(Equal(30.0))
		})

		It("weighs a player's games per interval among those which reach it", func() {
			// In the second interval, A's only game weighs 1, as much as B's.
			group := onlyGroup(aggregateOf(testConfig,
				newTestReport("A", 10, 20), newTestReport("A", 10), newTestReport("B", 10, 40)))

			Expect(group.Economy[1].Games).To(Equal(2))
			Expect(group.Economy[1].PerSecond.Metal.Produced.P50).To(Equal(30.0))
		})
	})

	Context("build order", func() {
		It("builds a prefix tree with the share of players, weighted", func() {
			mex := buildOrderEntry(20*time.Second, "Metal Extractor", "Cortex Commander 1")
			lab := buildOrderEntry(90*time.Second, "Bot Lab", "Cortex Commander 1")
			plant := buildOrderEntry(100*time.Second, "Vehicle Plant", "Cortex Commander 1")
			group := onlyGroup(aggregateOf(testConfig,
				withBuildOrder(newTestReport("A", 10), mex, lab),
				withBuildOrder(newTestReport("A", 10), mex, plant),
				withBuildOrder(newTestReport("B", 10), mex, lab),
			))

			Expect(group.BuilderBuildOrders[0].BuildOrder).To(HaveLen(1))
			root := group.BuilderBuildOrders[0].BuildOrder[0]
			Expect(root.Name).To(Equal("Metal Extractor"))
			Expect(root.PickRate).To(Equal(1.0))
			Expect(root.UniquePlayers).To(Equal(2))
			Expect(root.Games).To(Equal(3))
			Expect(root.TimeMedian).To(Equal(report.Duration(20 * time.Second)))
			Expect(stepNames(root.Next)).To(Equal([]string{"Bot Lab", "Vehicle Plant"}))
			Expect(root.Next[0].PickRate).To(Equal(0.75))
			Expect(root.Next[0].UniquePlayers).To(Equal(2))
			Expect(root.Next[0].Games).To(Equal(2))
			Expect(root.Next[1].PickRate).To(Equal(0.25))
			Expect(root.Next[1].Next).To(BeEmpty())
		})

		It("stops a branch below the minimum share", func() {
			mex := buildOrderEntry(20*time.Second, "Metal Extractor", "Cortex Commander 1")
			lab := buildOrderEntry(90*time.Second, "Bot Lab", "Cortex Commander 1")
			plant := buildOrderEntry(100*time.Second, "Vehicle Plant", "Cortex Commander 1")
			config := testConfig
			config.BuildOrderMinShare = 0.3

			group := onlyGroup(aggregateOf(config,
				withBuildOrder(newTestReport("A", 10), mex, lab),
				withBuildOrder(newTestReport("A", 10), mex, plant),
				withBuildOrder(newTestReport("B", 10), mex, lab),
			))

			Expect(stepNames(group.BuilderBuildOrders[0].BuildOrder[0].Next)).To(Equal([]string{"Bot Lab"}))
		})

		It("keeps a branch at exactly the minimum share", func() {
			config := testConfig
			config.BuildOrderMinShare = 0.1
			reports := make([]*report.Report, 10)
			for i := range reports {
				reports[i] = newTestReport(string(rune('A'+i)), 10)
			}
			reports[0] = withBuildOrder(reports[0], buildOrderEntry(time.Minute, "Bot Lab", "Cortex Commander 1"))

			group := onlyGroup(aggregateOf(config, reports...))

			Expect(stepNames(group.BuilderBuildOrders[0].BuildOrder)).To(Equal([]string{"Metal Extractor", "Bot Lab"}))
			Expect(group.BuilderBuildOrders[0].BuildOrder[1].PickRate).To(Equal(0.1))
		})

		It("stops at the build order depth", func() {
			config := testConfig
			config.BuildOrderDepth = 1

			group := onlyGroup(aggregateOf(config, newTestReport("A", 10)))

			Expect(stepNames(group.BuilderBuildOrders[0].BuildOrder)).To(Equal([]string{"Metal Extractor"}))
			Expect(group.BuilderBuildOrders[0].BuildOrder[0].Next).To(BeEmpty())
		})

		It("builds a prefix tree per builder", func() {
			group := onlyGroup(aggregateOf(testConfig,
				withBuildOrder(newTestReport("A", 10),
					buildOrderEntry(20*time.Second, "Metal Extractor", "Cortex Commander 1"),
					buildOrderEntry(90*time.Second, "Bot Lab", "Cortex Commander 1"),
					buildOrderEntry(100*time.Second, "Metal Extractor", "Cortex Commander 1"),
					buildOrderEntry(110*time.Second, "Construction Bot", "Bot Lab 1"),
					buildOrderEntry(120*time.Second, "Wind Turbine", "Cortex Commander 1"),
				),
				newTestReport("B", 10),
			))

			Expect(group.BuilderBuildOrders).To(HaveLen(2))
			commander := group.BuilderBuildOrders[0]
			Expect(commander.Builder).To(Equal("Cortex Commander 1"))
			Expect(commander.PickRate).To(Equal(1.0))
			Expect(commander.Games).To(Equal(2))
			Expect(stepNames(commander.BuildOrder)).To(Equal([]string{"Metal Extractor"}))
			Expect(stepNames(commander.BuildOrder[0].Next)).To(Equal([]string{"Bot Lab"}))
			Expect(stepNames(commander.BuildOrder[0].Next[0].Next)).To(Equal([]string{"Metal Extractor"}))
			Expect(commander.BuildOrder[0].Next[0].Next[0].PickRate).To(Equal(0.5))
			Expect(stepNames(commander.BuildOrder[0].Next[0].Next[0].Next)).To(Equal([]string{"Wind Turbine"}))
			lab := group.BuilderBuildOrders[1]
			Expect(lab.Builder).To(Equal("Bot Lab 1"))
			Expect(lab.PickRate).To(Equal(0.5))
			Expect(lab.UniquePlayers).To(Equal(1))
			Expect(stepNames(lab.BuildOrder)).To(Equal([]string{"Construction Bot"}))
		})
	})

	Context("milestones", func() {
		It("gives the share of players who built a unit, and when, earliest first", func() {
			late := newTestReport("A", 10)
			late.Players[0].FirstFinished = append(late.Players[0].FirstFinished,
				report.FirstFinishedEntry{Time: report.Duration(10 * time.Minute), Name: "Advanced Bot Lab"})

			group := onlyGroup(aggregateOf(testConfig, late, newTestReport("A", 10), newTestReport("B", 10)))

			Expect(group.Milestones).To(HaveLen(3))
			Expect(group.Milestones[0].Name).To(Equal("Metal Extractor"))
			Expect(group.Milestones[0].PickRate).To(Equal(1.0))
			advanced := group.Milestones[2]
			Expect(advanced.Name).To(Equal("Advanced Bot Lab"))
			Expect(advanced.PickRate).To(Equal(0.25))
			Expect(advanced.UniquePlayers).To(Equal(1))
			Expect(advanced.Games).To(Equal(1))
			Expect(advanced.Time.P50).To(Equal(report.Duration(10 * time.Minute)))
		})

		It("counts unit defs of the same name as one, from the first", func() {
			r := newTestReport("A", 10)
			r.Players[0].FirstFinished = append(r.Players[0].FirstFinished,
				report.FirstFinishedEntry{Time: report.Duration(5 * time.Second), Name: "Metal Extractor"})

			group := onlyGroup(aggregateOf(testConfig, r))

			Expect(group.Milestones[0].Name).To(Equal("Metal Extractor"))
			Expect(group.Milestones[0].Games).To(Equal(1))
			Expect(group.Milestones[0].Time.P50).To(Equal(report.Duration(5 * time.Second)))
		})
	})

	Context("NewAggregator", func() {
		DescribeTable("rejects an invalid configuration",
			func(depth int, minShare float64, minPlayers int) {
				config := aggregate.Config{BuildOrderDepth: depth, BuildOrderMinShare: minShare, MinPlayers: minPlayers}
				Expect(aggregate.NewAggregator(config)).Error().To(HaveOccurred())
			},
			Entry("no build order depth", 0, 0.05, 20),
			Entry("a negative minimum share", 15, -0.1, 20),
			Entry("a minimum share above 1", 15, 1.5, 20),
			Entry("no minimum of players", 15, 0.05, 0),
		)
	})

	Context("ReadReport", func() {
		It("reads a current report", func() {
			replayFilePath := writeReport(newTestReport("A", 10))

			result, reason, err := aggregate.ReadReport(replayFilePath)

			Expect(err).NotTo(HaveOccurred())
			Expect(reason).To(BeEmpty())
			Expect(result.Players[0].Name).To(Equal("A"))
			Expect(result.Players[0].Economy.Intervals[0].Time.String()).To(Equal("0:00-1:00"))
		})

		It("skips a replay without a report", func() {
			_, reason, err := aggregate.ReadReport(filepath.Join(GinkgoT().TempDir(), "game.sdfz"))

			Expect(err).To(HaveOccurred())
			Expect(reason).To(Equal(aggregate.SkipNoReport))
		})

		It("skips an outdated report", func() {
			r := newTestReport("A", 10)
			r.FormatVersion = report.FormatVersion - 1

			_, reason, err := aggregate.ReadReport(writeReport(r))

			Expect(err).To(HaveOccurred())
			Expect(reason).To(Equal(aggregate.SkipOutdatedReport))
		})

		It("skips a report of outdated events", func() {
			r := newTestReport("A", 10)
			r.EventsFormatVersion = 0

			_, reason, err := aggregate.ReadReport(writeReport(r))

			Expect(err).To(HaveOccurred())
			Expect(reason).To(Equal(aggregate.SkipOutdatedReport))
		})

		It("skips an invalid report", func() {
			replayFilePath := filepath.Join(GinkgoT().TempDir(), "game.sdfz")
			Expect(os.WriteFile(filepath.Join(filepath.Dir(replayFilePath), "game_report.json"), []byte("{"), 0o600)).
				To(Succeed())

			_, reason, err := aggregate.ReadReport(replayFilePath)

			Expect(err).To(HaveOccurred())
			Expect(reason).To(Equal(aggregate.SkipInvalidReport))
		})
	})
})

// writeReport writes r as the report of a replay game.sdfz in a temporary folder and returns the replay's path.
func writeReport(r *report.Report) string {
	GinkgoHelper()
	dir := GinkgoT().TempDir()
	data, err := json.Marshal(r)
	Expect(err).NotTo(HaveOccurred())
	Expect(os.WriteFile(filepath.Join(dir, "game_report.json"), data, 0o600)).To(Succeed())
	return filepath.Join(dir, "game.sdfz")
}

// addThirdPlayer adds a third player in a team of its own.
func addThirdPlayer(r *report.Report) {
	r.Teams = append(r.Teams, report.Team{TeamID: 2, PlayerIDs: []int{2}})
	r.Players = append(r.Players, report.Player{PlayerID: 2, TeamID: 2, Name: "Third", IncomeMultiplier: 1})
}

// shareControl lets two players control the winner.
func shareControl(r *report.Report) {
	r.Players[0].Controllers = []string{r.Players[0].Name, "Friend"}
}

// makeLoserAI makes the loser an AI.
func makeLoserAI(r *report.Report) {
	r.Players[1].AI = &report.AI{ShortName: "BARb", Profile: "hard"}
}

// enableQuickStart sets the game option quick_start.
func enableQuickStart(r *report.Report) {
	r.Metadata.ModOptions = newModOptions("quick_start=enabled;")
}

// multiplyIncome sets the game option multiplier_resourceincome.
func multiplyIncome(r *report.Report) {
	r.Metadata.ModOptions = newModOptions("multiplier_resourceincome=1.5;")
}

// giveBonus gives the loser an income bonus of 20%.
func giveBonus(r *report.Report) {
	r.Players[1].IncomeMultiplier = 1.2
}

// removeWinner makes nobody win.
func removeWinner(r *report.Report) {
	r.Metadata.WinningTeams = []int{}
	r.Teams[0].Won = false
}

// makeWinnerRandom leaves the winner's faction Random.
func makeWinnerRandom(r *report.Report) {
	r.Players[0].Faction = "Random"
}
