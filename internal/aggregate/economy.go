package aggregate

import (
	"cmp"
	"slices"

	"github.com/backbone81/bar-replay-analytics/internal/report"
)

// EconomyInterval is the economy of a group's games in one interval of the reports (report.EconomyInterval), as
// percentiles over the games which reach the interval: the later the interval, the fewer and longer the games. A
// game's last interval, which ends with the game and is mostly shorter, is left out. Within an interval, the games of
// a player weigh 1 together.
type EconomyInterval struct {
	// Time is the span of the game this interval covers, the same in each report of the default configuration.
	Time report.Interval `json:"time"`

	// Games is the number of games the percentiles are of.
	Games int `json:"games"`

	// UniquePlayers is the number of different players who won these games.
	UniquePlayers int `json:"uniquePlayers"`

	// PerSecond provides the average amounts per second (report.EconomyInterval.PerSecond).
	PerSecond ResourcesPercentiles `json:"perSecond"`

	// MetalExtractors provides the metal extractors held at the end of the interval.
	MetalExtractors MetalExtractorsPercentiles `json:"metalExtractors"`

	// Builders provides how many builders were alive and idle, by class (report.BuilderClasses).
	Builders BuilderClassesPercentiles `json:"builders"`
}

// ResourcesPercentiles provides percentiles of amounts of metal and energy.
type ResourcesPercentiles struct {
	// Metal provides the percentiles of metal.
	Metal ResourcePercentiles `json:"metal"`

	// Energy provides the percentiles of energy.
	Energy ResourcePercentiles `json:"energy"`
}

// ResourcePercentiles provides percentiles of amounts of one resource, see report.Resource. What allies gave and got
// is left out: there are none in a 1v1.
type ResourcePercentiles struct {
	// Produced provides the percentiles of the income.
	Produced Percentiles `json:"produced"`

	// Used provides the percentiles of what was spent.
	Used Percentiles `json:"used"`

	// Wasted provides the percentiles of what was lost to full storage.
	Wasted Percentiles `json:"wasted"`
}

// MetalExtractorsPercentiles provides percentiles of the metal extractors held, see report.MetalExtractors.
type MetalExtractorsPercentiles struct {
	// Tech1 provides the percentiles of the tech 1 metal extractors.
	Tech1 Percentiles `json:"tech1"`

	// Tech2 provides the percentiles of the tech 2 metal extractors.
	Tech2 Percentiles `json:"tech2"`
}

// BuilderClassesPercentiles provides percentiles of the builders' use, by class, see report.BuilderClasses.
type BuilderClassesPercentiles struct {
	// Commander provides the percentiles of the commanders' use.
	Commander BuilderUsePercentiles `json:"commander"`

	// Tech1 provides the percentiles of the tech 1 constructors' use.
	Tech1 BuilderUsePercentiles `json:"tech1"`

	// Tech2 provides the percentiles of the tech 2 constructors' use.
	Tech2 BuilderUsePercentiles `json:"tech2"`
}

// BuilderUsePercentiles provides percentiles of the use of builders of one class, see report.BuilderUse.
type BuilderUsePercentiles struct {
	// Alive provides the percentiles of the average number of builders held.
	Alive Percentiles `json:"alive"`

	// Idle provides the percentiles of the idle time, as builders idle the whole interval.
	Idle Percentiles `json:"idle"`
}

// economyValueCount is the number of values economyValues returns.
const economyValueCount = 14

// economySample is one game's economy in one interval.
type economySample struct {
	// player is the game's winner.
	player string

	// values provides the economy, see economyValues.
	values [economyValueCount]float64
}

// newEconomy returns the economy of games per interval, oldest first, see EconomyInterval. Intervals are matched by
// their time.
func newEconomy(games []game) []EconomyInterval {
	samples := make(map[report.Interval][]economySample)
	for _, game := range games {
		for _, interval := range game.economy {
			samples[interval.Time] = append(samples[interval.Time], economySample{
				player: game.player,
				values: economyValues(interval),
			})
		}
	}
	result := make([]EconomyInterval, 0, len(samples))
	for interval, intervalSamples := range samples {
		result = append(result, newEconomyInterval(interval, intervalSamples))
	}
	slices.SortFunc(result, func(a, b EconomyInterval) int {
		return cmp.Or(cmp.Compare(a.Time.Start, b.Time.Start), cmp.Compare(a.Time.End, b.Time.End))
	})
	return result
}

// newEconomyInterval returns the economy in interval of samples, with the samples of each player weighing 1 together.
func newEconomyInterval(interval report.Interval, samples []economySample) EconomyInterval {
	counts := make(map[string]int)
	for _, sample := range samples {
		counts[sample.player]++
	}
	var percentiles [economyValueCount]Percentiles
	values := make([]weightedValue, len(samples))
	for i := range economyValueCount {
		for j, sample := range samples {
			values[j] = weightedValue{value: sample.values[i], weight: 1 / float64(counts[sample.player])}
		}
		percentiles[i] = newPercentiles(values)
	}
	return EconomyInterval{
		Time:          interval,
		Games:         len(samples),
		UniquePlayers: len(counts),
		PerSecond: ResourcesPercentiles{
			Metal:  ResourcePercentiles{Produced: percentiles[0], Used: percentiles[1], Wasted: percentiles[2]},
			Energy: ResourcePercentiles{Produced: percentiles[3], Used: percentiles[4], Wasted: percentiles[5]},
		},
		MetalExtractors: MetalExtractorsPercentiles{Tech1: percentiles[6], Tech2: percentiles[7]},
		Builders: BuilderClassesPercentiles{
			Commander: BuilderUsePercentiles{Alive: percentiles[8], Idle: percentiles[9]},
			Tech1:     BuilderUsePercentiles{Alive: percentiles[10], Idle: percentiles[11]},
			Tech2:     BuilderUsePercentiles{Alive: percentiles[12], Idle: percentiles[13]},
		},
	}
}

// economyValues returns the values of interval which EconomyInterval provides percentiles of, in the order
// newEconomyInterval reads them.
func economyValues(interval report.EconomyInterval) [economyValueCount]float64 {
	perSecond := interval.PerSecond
	builders := interval.Builders
	return [economyValueCount]float64{
		perSecond.Metal.Produced,
		perSecond.Metal.Used,
		perSecond.Metal.Wasted,
		perSecond.Energy.Produced,
		perSecond.Energy.Used,
		perSecond.Energy.Wasted,
		float64(interval.MetalExtractors.Tech1),
		float64(interval.MetalExtractors.Tech2),
		builders.Commander.Alive,
		builders.Commander.Idle,
		builders.Tech1.Alive,
		builders.Tech1.Idle,
		builders.Tech2.Alive,
		builders.Tech2.Idle,
	}
}
