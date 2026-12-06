package report

import (
	"math"

	"github.com/backbone81/bar-replay-analytics/internal/demo"
	"github.com/backbone81/bar-replay-analytics/internal/events"
)

// Stored provides what a player kept in storage, from the events' readings of level and storage
// (events.TeamResources, right after each statistics entry, every 15 s) and the statistics' excess.
type Stored struct {
	// Metal provides the stored metal.
	Metal StoredResource `json:"metal"`

	// Energy provides the stored energy.
	Energy StoredResource `json:"energy"`
}

// StoredResource provides what a player kept in storage of one resource. Each reading stands for the time until the
// next one, the last until the game ended or the player died; a reading counts in the interval its frame is in. A
// reading comes one frame after its statistics entry, so the reading at an interval's end counts in the next one.
// Amounts are rounded to whole units, fractions to two decimals. The level fields are nil if there is no reading.
type StoredResource struct {
	// Average is the level, averaged over the readings' time.
	Average *float64 `json:"average,omitempty"`

	// Min is the lowest level of the readings.
	Min *float64 `json:"min,omitempty"`

	// Max is the highest level of the readings.
	Max *float64 `json:"max,omitempty"`

	// OverflowFraction is the share of time, from 0 to 1, in statistics periods (15 s) in which the resource
	// overflowed: its excess (Resource.Wasted) grew. Excess is what was lost after sharing to allies.
	OverflowFraction float64 `json:"overflowFraction"`

	// EmptyFraction is the share of the readings' time, from 0 to 1, with a level below Config.EmptyStorageFraction of
	// the storage.
	EmptyFraction *float64 `json:"emptyFraction,omitempty"`

	// StorageMax is the highest storage of the readings.
	StorageMax *float64 `json:"storageMax,omitempty"`

	// StorageEnd is the storage of the last reading, up to 15 s before the end.
	StorageEnd *float64 `json:"storageEnd,omitempty"`
}

// storedReading is a reading of a player's level and storage.
type storedReading struct {
	// frame is the frame of the reading.
	frame int

	// resources is the reading.
	resources events.TeamResources
}

// overflowPeriod is a statistics period and whether the resources overflowed in it.
type overflowPeriod struct {
	// span is the period.
	span frameSpan

	// metal and energy are true if the excess of that resource grew in the period.
	metal, energy bool
}

// teamDiedFrames returns the frame of the first events.TeamDied of each team that died, by team ID.
func teamDiedFrames(eventsFile *events.File) map[int]int {
	died := make(map[int]int)
	for _, event := range eventsFile.Events {
		if event.TeamDied == nil {
			continue
		}
		if _, ok := died[event.TeamDied.TeamID]; !ok {
			died[event.TeamDied.TeamID] = event.Frame
		}
	}
	return died
}

// newStoredReadings returns the readings of the team with teamID in frame order, up to endFrame, and before diedFrame
// if isDead.
func newStoredReadings(eventsFile *events.File, teamID int, diedFrame int, isDead bool, endFrame int) []storedReading {
	var readings []storedReading
	for _, event := range eventsFile.Events {
		if event.TeamResources == nil || event.TeamResources.TeamID != teamID {
			continue
		}
		if event.Frame > endFrame || (isDead && event.Frame >= diedFrame) {
			break
		}
		readings = append(readings, storedReading{frame: event.Frame, resources: *event.TeamResources})
	}
	return readings
}

// newOverflowPeriods returns the statistics periods of history, oldest first: each entry's period runs from the frame
// of the entry before it (0 for the first) to its own, the last one's until endFrame (see statsAt). The excess rose in
// a period if its total grew, in the first one if it is above 0.
func newOverflowPeriods(history []demo.TeamStatistics, endFrame int) []overflowPeriod {
	periods := make([]overflowPeriod, 0, len(history))
	var previous demo.TeamStatistics
	for i, stats := range history {
		end := int(stats.Frame)
		if i == len(history)-1 {
			end = endFrame
		}
		periods = append(periods, overflowPeriod{
			span:   frameSpan{start: min(int(previous.Frame), end), end: min(end, endFrame)},
			metal:  stats.MetalExcess > previous.MetalExcess,
			energy: stats.EnergyExcess > previous.EnergyExcess,
		})
		previous = stats
	}
	return periods
}

// storedLevel adds up the readings of one resource in a span.
type storedLevel struct {
	// time is the summed time of the readings, in frames.
	time int

	// weighted is the sum of each level times its time.
	weighted float64

	// emptyTime is the time of the readings with a level below the empty threshold.
	emptyTime int

	// lowest, highest, storageMax and storageEnd are as in StoredResource.
	lowest, highest, storageMax, storageEnd float64
}

// add adds a reading of level and storage which stands for time frames.
func (l *storedLevel) add(level float64, storage float64, time int, config Config) {
	if l.time == 0 {
		l.lowest, l.highest, l.storageMax = level, level, storage
	}
	l.time += time
	l.weighted += level * float64(time)
	if level < config.EmptyStorageFraction*storage {
		l.emptyTime += time
	}
	l.lowest = min(l.lowest, level)
	l.highest = max(l.highest, level)
	l.storageMax = max(l.storageMax, storage)
	l.storageEnd = storage
}

// resource returns the readings as a StoredResource with overflowFraction, the level fields nil without readings.
func (l *storedLevel) resource(overflowFraction float64) StoredResource {
	resource := StoredResource{OverflowFraction: overflowFraction}
	if l.time == 0 {
		return resource
	}
	resource.Average = new(math.Round(l.weighted / float64(l.time)))
	resource.Min = new(math.Round(l.lowest))
	resource.Max = new(math.Round(l.highest))
	resource.EmptyFraction = new(roundTo2(float64(l.emptyTime) / float64(l.time)))
	resource.StorageMax = new(math.Round(l.storageMax))
	resource.StorageEnd = new(math.Round(l.storageEnd))
	return resource
}

// storedIn returns what was stored in span, see StoredResource: from the readings with a frame in span, each standing
// for the time until the next reading or end, and from the overflow periods, weighted by their overlap with span.
// A reading which stands for no time is left out. Returns nil if there is neither a reading nor a period in span.
func storedIn(readings []storedReading, periods []overflowPeriod, span frameSpan, end int, config Config) *Stored {
	var metal, energy storedLevel
	for i, reading := range readings {
		if reading.frame < span.start || reading.frame >= span.end {
			continue
		}
		next := end
		if i+1 < len(readings) {
			next = readings[i+1].frame
		}
		time := min(next, end) - reading.frame
		if time <= 0 {
			continue
		}
		resources := reading.resources
		metal.add(resources.MetalCurrent, resources.MetalStorage, time, config)
		energy.add(resources.EnergyCurrent, resources.EnergyStorage, time, config)
	}
	periodTime, metalFull, energyFull := 0, 0, 0
	for _, period := range periods {
		overlap := period.span.overlap(span)
		periodTime += overlap
		if period.metal {
			metalFull += overlap
		}
		if period.energy {
			energyFull += overlap
		}
	}
	if metal.time == 0 && periodTime == 0 {
		return nil
	}
	metalOverflow, energyOverflow := 0.0, 0.0
	if periodTime > 0 {
		metalOverflow = roundTo2(float64(metalFull) / float64(periodTime))
		energyOverflow = roundTo2(float64(energyFull) / float64(periodTime))
	}
	return &Stored{
		Metal:  metal.resource(metalOverflow),
		Energy: energy.resource(energyOverflow),
	}
}
