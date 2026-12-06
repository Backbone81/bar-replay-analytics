package report

import (
	"sort"
	"time"

	"github.com/backbone81/bar-replay-analytics/internal/demo"
	"github.com/backbone81/bar-replay-analytics/internal/events"
)

// Economy is what a player produced and used of metal and energy, from its TeamStatistics history (economyHistory),
// what it kept in storage, and per interval its metal extractors, value, builders and factories, from the events.
type Economy struct {
	// Total provides the amounts over the whole game.
	Total Resources `json:"total"`

	// PerSecond provides the average amounts per second over the whole game.
	PerSecond Resources `json:"perSecond"`

	// Intervals provides the economy in the intervals of Config, oldest first. The last one ends with the game, so it
	// may be shorter. Is empty if the statistics history holds only the totals.
	Intervals []EconomyInterval `json:"intervals"`

	// Stored provides what the player kept in storage over the whole game.
	// Is nil if the statistics history holds only the totals.
	Stored *Stored `json:"stored,omitempty"`
}

// EconomyInterval is the economy in one interval of the game.
type EconomyInterval struct {
	// Time is the span of the game this interval covers.
	Time Interval `json:"time"`

	// PerSecond provides the average amounts per second in this interval.
	PerSecond Resources `json:"perSecond"`

	// Stored provides what the player kept in storage in this interval. A stored level is not added up over time like
	// PerSecond, so it is not part of Resources.
	// Is nil if the interval has neither a reading nor a statistics period.
	Stored *Stored `json:"stored,omitempty"`

	// MetalExtractors provides the metal extractors the player held at the end of this interval.
	MetalExtractors MetalExtractors `json:"metalExtractors"`

	// Value provides the metal value and number of the finished units the player held at the end of this interval, by
	// category.
	Value Value `json:"value"`

	// Builders provides how many of the player's commanders and constructors (see Builder) were alive and idle in this
	// interval, by class. Idle builders while resources pile up are wasted build power; while all income is spent,
	// they are not.
	Builders BuilderClasses `json:"builders"`

	// Factories provides how many of the player's factories were alive and idle in this interval, by tech level, like
	// Builders. A factory waiting for resources counts as busy; StoredResource.EmptyFraction shows that.
	Factories FactoryClasses `json:"factories"`
}

// Resources provides amounts of metal and energy.
type Resources struct {
	// Metal provides the amounts of metal.
	Metal Resource `json:"metal"`

	// Energy provides the amounts of energy.
	Energy Resource `json:"energy"`
}

// Resource provides amounts of one resource, see demo.TeamStatistics.
type Resource struct {
	// Produced is the income.
	Produced float64 `json:"produced"`

	// Used is what was spent.
	Used float64 `json:"used"`

	// Wasted is what was lost because the storage was full, after sharing to allies. The engine calls it excess.
	Wasted float64 `json:"wasted"`

	// Received is what allies gave or shared.
	Received float64 `json:"received"`

	// Sent is what was given or shared to allies.
	Sent float64 `json:"sent"`
}

// economyHistory returns the statistics history of the player with playerID: the replay's, unless the events file has
// more entries for it. A replay saved by the game holds an entry every 15 s, one downloaded from the replay database
// only the totals, one of a crashed game none; the playback records the whole history (events.TeamStats).
// Returns nil if neither has statistics of the player.
func economyHistory(replay *demo.Demo, eventsFile *events.File, playerID int) []demo.TeamStatistics {
	var history []demo.TeamStatistics
	if playerID < len(replay.TeamStats) {
		history = replay.TeamStats[playerID]
	}
	eventsHistory := eventsFile.TeamStats[playerID]
	if len(eventsHistory) <= len(history) {
		return history
	}
	history = make([]demo.TeamStatistics, 0, len(eventsHistory))
	for _, stats := range eventsHistory {
		history = append(history, teamStatistics(stats))
	}
	return history
}

// teamStatistics returns an entry of the events file's statistics history as the replay's TeamStatistics, whose
// fields the engine holds as float32 and int32.
func teamStatistics(stats events.TeamStats) demo.TeamStatistics {
	//nolint:gosec // The engine's TeamStatistics are int32, so the counts fit.
	return demo.TeamStatistics{
		Frame:            int32(stats.Frame),
		MetalUsed:        float32(stats.MetalUsed),
		EnergyUsed:       float32(stats.EnergyUsed),
		MetalProduced:    float32(stats.MetalProduced),
		EnergyProduced:   float32(stats.EnergyProduced),
		MetalExcess:      float32(stats.MetalExcess),
		EnergyExcess:     float32(stats.EnergyExcess),
		MetalReceived:    float32(stats.MetalReceived),
		EnergyReceived:   float32(stats.EnergyReceived),
		MetalSent:        float32(stats.MetalSent),
		EnergySent:       float32(stats.EnergySent),
		DamageDealt:      float32(stats.DamageDealt),
		DamageReceived:   float32(stats.DamageReceived),
		UnitsProduced:    int32(stats.UnitsProduced),
		UnitsDied:        int32(stats.UnitsDied),
		UnitsReceived:    int32(stats.UnitsReceived),
		UnitsSent:        int32(stats.UnitsSent),
		UnitsCaptured:    int32(stats.UnitsCaptured),
		UnitsOutCaptured: int32(stats.UnitsOutCaptured),
		UnitsKilled:      int32(stats.UnitsKilled),
	}
}

// economySources are what newEconomy prepares a player's economy from, besides the statistics history.
type economySources struct {
	// metalExtractors is the player's metal extractor history.
	metalExtractors metalExtractorHistory

	// values is the player's value history.
	values valueHistory

	// builders is the activity of the player's commanders and constructors.
	builders builderActivity

	// factories is the activity of the player's factories.
	factories builderActivity

	// readings are the player's readings of level and storage (newStoredReadings).
	readings []storedReading

	// readingsEnd is the frame the last reading stands for the time until: the end of the game, or when the player
	// died if earlier.
	readingsEnd int
}

// newEconomy prepares the economy from a player's statistics history and sources, in the intervals of spans
// (newIntervalSpans) of a game which ended at endFrame. The amounts of an interval are the difference of the entries
// at its start and end (statsAt), so it has none if the history holds only the totals. Returns nil if the statistics
// history is empty.
func newEconomy(
	history []demo.TeamStatistics,
	sources economySources,
	spans []frameSpan,
	endFrame int,
	config Config,
) *Economy {
	if len(history) == 0 {
		return nil
	}

	economy := &Economy{
		Total:     resources(history[len(history)-1]),
		Intervals: []EconomyInterval{},
	}
	if endFrame > 0 {
		economy.PerSecond = economy.Total.div(seconds(endFrame))
	}
	if len(history) < 2 {
		return economy
	}
	periods := newOverflowPeriods(history, endFrame)
	for i, span := range spans {
		start := statsAt(history, span.start, false)
		end := statsAt(history, span.end, i == len(spans)-1)
		economy.Intervals = append(economy.Intervals, EconomyInterval{
			Time:            span.interval(),
			PerSecond:       resources(end).sub(resources(start)).div(seconds(span.end - span.start)),
			Stored:          storedIn(sources.readings, periods, span, sources.readingsEnd, config),
			MetalExtractors: sources.metalExtractors.at(span.end),
			Value:           sources.values.at(span.end),
			Builders:        sources.builders.builderClasses(span),
			Factories:       sources.factories.factoryClasses(span),
		})
	}
	economy.Stored = storedIn(sources.readings, periods, frameSpan{start: 0, end: endFrame}, sources.readingsEnd, config)
	return economy
}

// statsAt returns the totals of history at frame: those of the last entry recorded at or before it, none before the
// first entry. If isEnd, frame is the end of the game, and the last entry holds the totals: the engine labels it with
// the frame of the next period (demo.TeamStatistics.Frame), the playback with the frame it read them at, which may be
// slightly after the end, as the game's length is in whole seconds.
func statsAt(history []demo.TeamStatistics, frame int, isEnd bool) demo.TeamStatistics {
	if isEnd {
		return history[len(history)-1]
	}
	i := sort.Search(len(history), func(i int) bool { return int(history[i].Frame) > frame })
	if i == 0 {
		return demo.TeamStatistics{}
	}
	return history[i-1]
}

// resources returns the resource totals of a statistics entry.
func resources(stats demo.TeamStatistics) Resources {
	return Resources{
		Metal: Resource{
			Produced: float64(stats.MetalProduced),
			Used:     float64(stats.MetalUsed),
			Wasted:   float64(stats.MetalExcess),
			Received: float64(stats.MetalReceived),
			Sent:     float64(stats.MetalSent),
		},
		Energy: Resource{
			Produced: float64(stats.EnergyProduced),
			Used:     float64(stats.EnergyUsed),
			Wasted:   float64(stats.EnergyExcess),
			Received: float64(stats.EnergyReceived),
			Sent:     float64(stats.EnergySent),
		},
	}
}

// sub returns r minus other.
func (r Resources) sub(other Resources) Resources {
	return Resources{
		Metal:  r.Metal.sub(other.Metal),
		Energy: r.Energy.sub(other.Energy),
	}
}

// div returns r divided by divisor.
func (r Resources) div(divisor float64) Resources {
	return Resources{
		Metal:  r.Metal.div(divisor),
		Energy: r.Energy.div(divisor),
	}
}

// sub returns r minus other.
func (r Resource) sub(other Resource) Resource {
	return Resource{
		Produced: r.Produced - other.Produced,
		Used:     r.Used - other.Used,
		Wasted:   r.Wasted - other.Wasted,
		Received: r.Received - other.Received,
		Sent:     r.Sent - other.Sent,
	}
}

// div returns r divided by divisor.
func (r Resource) div(divisor float64) Resource {
	return Resource{
		Produced: r.Produced / divisor,
		Used:     r.Used / divisor,
		Wasted:   r.Wasted / divisor,
		Received: r.Received / divisor,
		Sent:     r.Sent / divisor,
	}
}

// seconds returns a frame as seconds of game time.
func seconds(frame int) float64 {
	return float64(frame) / GameSpeed
}

// frames returns a duration of game time in frames.
func frames(duration time.Duration) float64 {
	return duration.Seconds() * GameSpeed
}
