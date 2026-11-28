package aggregate

import (
	"math"
	"slices"
	"time"

	"github.com/backbone81/bar-replay-analytics/internal/report"
)

// Percentiles provides the 25th, 50th (the median) and 75th percentile of a value over games: half of the games lie
// between P25 and P75.
type Percentiles struct {
	// P25 is the 25th percentile.
	P25 float64 `json:"p25"`

	// P50 is the 50th percentile, the median.
	P50 float64 `json:"p50"`

	// P75 is the 75th percentile.
	P75 float64 `json:"p75"`
}

// TimePercentiles provides the 25th, 50th and 75th percentile of a point in the game over games, see Percentiles.
type TimePercentiles struct {
	// P25 is the 25th percentile.
	P25 report.Duration `json:"p25"`

	// P50 is the 50th percentile, the median.
	P50 report.Duration `json:"p50"`

	// P75 is the 75th percentile.
	P75 report.Duration `json:"p75"`
}

// weightedValue is the value of one game with the game's weight.
type weightedValue struct {
	// value is the game's value.
	value float64

	// weight is the game's weight, positive.
	weight float64
}

// newPercentiles returns the weighted percentiles of values, rounded to two decimals, see weightedPercentile. Returns
// zeros for no values.
func newPercentiles(values []weightedValue) Percentiles {
	sorted := sortedByValue(values)
	return Percentiles{
		P25: roundTo2(weightedPercentile(sorted, 0.25)),
		P50: roundTo2(weightedPercentile(sorted, 0.5)),
		P75: roundTo2(weightedPercentile(sorted, 0.75)),
	}
}

// newTimePercentiles returns the weighted percentiles of values in seconds as durations, see weightedPercentile.
// Returns zeros for no values.
func newTimePercentiles(values []weightedValue) TimePercentiles {
	sorted := sortedByValue(values)
	return TimePercentiles{
		P25: secondsDuration(weightedPercentile(sorted, 0.25)),
		P50: secondsDuration(weightedPercentile(sorted, 0.5)),
		P75: secondsDuration(weightedPercentile(sorted, 0.75)),
	}
}

// sortedByValue returns a copy of values, sorted by value.
func sortedByValue(values []weightedValue) []weightedValue {
	sorted := slices.Clone(values)
	slices.SortFunc(sorted, func(a, b weightedValue) int {
		switch {
		case a.value < b.value:
			return -1
		case a.value > b.value:
			return 1
		}
		return 0
	})
	return sorted
}

// weightedPercentile returns the percentile p (from 0 to 1) of sorted, which is sorted by value. Each value stands at
// the middle of its weight on the cumulative weight, as a fraction of the total weight, and the percentile is
// interpolated linearly between the two values around p; below the first value's position it is the first value,
// above the last one's the last value. With equal weights, this is the usual median: the middle value, or the mean of
// the two middle values. Returns 0 for no values.
func weightedPercentile(sorted []weightedValue, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	total := 0.0
	for _, value := range sorted {
		total += value.weight
	}
	cumulative := 0.0
	previousPosition, previousValue := 0.0, sorted[0].value
	for i, value := range sorted {
		position := (cumulative + value.weight/2) / total
		cumulative += value.weight
		if position < p {
			previousPosition, previousValue = position, value.value
			continue
		}
		if i == 0 || position == previousPosition {
			return value.value
		}
		return previousValue + (value.value-previousValue)*(p-previousPosition)/(position-previousPosition)
	}
	return sorted[len(sorted)-1].value
}

// secondsDuration returns seconds as a duration.
func secondsDuration(seconds float64) report.Duration {
	return report.Duration(time.Duration(seconds * float64(time.Second)))
}

// durationSeconds returns a duration in seconds.
func durationSeconds(duration report.Duration) float64 {
	return time.Duration(duration).Seconds()
}

// roundTo2 returns x rounded to two decimals.
func roundTo2(x float64) float64 {
	return math.Round(x*100) / 100
}

// roundTo3 returns x rounded to three decimals.
func roundTo3(x float64) float64 {
	return math.Round(x*1000) / 1000
}
