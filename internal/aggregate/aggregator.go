package aggregate

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"

	"github.com/backbone81/bar-replay-analytics/internal/replay/player/widget"
	"github.com/backbone81/bar-replay-analytics/internal/report"
	"github.com/backbone81/bar-replay-analytics/internal/utils"
)

// Config configures an Aggregator.
type Config struct {
	// BuildOrderDepth is the most steps a build order tree follows from its root. Must be positive.
	BuildOrderDepth int

	// BuildOrderMinShare is the smallest share of a group's players a step of a build order tree, a builder of
	// Group.BuilderBuildOrders and a milestone must have to be listed. Must be from 0 to 1.
	BuildOrderMinShare float64

	// MinPlayers is the fewest unique players (Group.UniquePlayers) a group must have to be listed. Must be positive.
	MinPlayers int
}

// DefaultConfig is the configuration of an Aggregator unless told otherwise.
//
// BuildOrderDepth is 15 steps: the commander's first queue and the first units of the first factory. Later steps
// split into so many orders that few reach the minimum share.
//
// BuildOrderMinShare is 5%: one player in 20. Rarer steps are each player's own habit, not a common opening.
//
// MinPlayers is 20. A player's games weigh 1 together and resemble each other, so a group is about as many data
// points as it has players, however many games they won. Below 20, a median says little: its 95% confidence interval
// spans about the 28th to the 72nd percentile (50 ± 98/√n), nearly as wide as the spread from p25 to p75 itself, and a
// pick rate is uncertain by more than ±22 percentage points (±98/√n at 50%). It is also where BuildOrderMinShare
// means at least one player.
var DefaultConfig = Config{
	BuildOrderDepth:    15,
	BuildOrderMinShare: 0.05,
	MinPlayers:         20,
}

// Validate returns an error if a value of the configuration is invalid.
func (c Config) Validate() error {
	if c.BuildOrderDepth <= 0 {
		return fmt.Errorf("build order depth: got %d, want > 0", c.BuildOrderDepth)
	}
	if c.BuildOrderMinShare < 0 || c.BuildOrderMinShare > 1 {
		return fmt.Errorf("build order min share: got %v, want from 0 to 1", c.BuildOrderMinShare)
	}
	if c.MinPlayers <= 0 {
		return fmt.Errorf("min players: got %d, want > 0", c.MinPlayers)
	}
	return nil
}

// Aggregator collects the games of reports, see Add, for Aggregate.
type Aggregator struct {
	// config is the configuration.
	config Config

	// replays is the number of replays given, aggregated or skipped.
	replays int

	// skipped provides the number of skipped replays by reason.
	skipped map[SkipReason]int

	// groups provides the aggregated games by group.
	groups map[groupKey][]game
}

// groupKey identifies a Group.
type groupKey struct {
	// mapName is the exact map name.
	mapName string

	// faction is the winner's faction.
	faction string
}

// game is what the statistics need of one aggregated game: of its winner.
type game struct {
	// player is the winner's name.
	player string

	// economy provides the winner's economy intervals, without the last one, which ends with the game.
	economy []report.EconomyInterval

	// buildOrder is the winner's opening build order.
	buildOrder []report.BuildOrderEntry

	// firstFinished provides the winner's first finished units.
	firstFinished []report.FirstFinishedEntry
}

// NewAggregator returns an Aggregator of no games with config.
// Returns an error if config is invalid.
func NewAggregator(config Config) (*Aggregator, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}
	return &Aggregator{
		config:  config,
		skipped: make(map[SkipReason]int),
		groups:  make(map[groupKey][]game),
	}, nil
}

// ReadReport reads the report next to the replay replayFilePath (utils.DemoReportFilePath).
// Returns the reason to skip the replay and an error which tells more if the report is missing (SkipNoReport), cannot
// be read (SkipInvalidReport) or is outdated (SkipOutdatedReport, see report.ValidateReportFile).
func ReadReport(replayFilePath string) (*report.Report, SkipReason, error) {
	data, err := os.ReadFile(utils.DemoReportFilePath(replayFilePath))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, SkipNoReport, err
	}
	if err != nil {
		return nil, SkipInvalidReport, err
	}
	var result report.Report
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, SkipInvalidReport, err
	}
	if result.FormatVersion < report.FormatVersion {
		return nil, SkipOutdatedReport, fmt.Errorf("the report has format version %d, this program writes %d",
			result.FormatVersion, report.FormatVersion)
	}
	if result.EventsFormatVersion < widget.FormatVersion {
		return nil, SkipOutdatedReport, fmt.Errorf(
			"the report is of an events file with format version %d, the widget writes %d",
			result.EventsFormatVersion, widget.FormatVersion)
	}
	return &result, "", nil
}

// Skip counts a replay skipped for reason, such as one whose report ReadReport could not read.
func (a *Aggregator) Skip(reason SkipReason) {
	a.replays++
	a.skipped[reason]++
}

// Add aggregates the game of r: its winner's economy, opening build order and first finished units, in the group of
// the map and the winner's faction. Returns why the game is skipped, see SkipReason, or "" if it was aggregated.
func (a *Aggregator) Add(r *report.Report) SkipReason {
	if reason := skipReason(r); reason != "" {
		a.Skip(reason)
		return reason
	}
	a.replays++
	winner := winningPlayer(r)
	key := groupKey{mapName: r.Metadata.Map, faction: winner.Faction}
	var economy []report.EconomyInterval
	if winner.Economy != nil && len(winner.Economy.Intervals) > 0 {
		economy = winner.Economy.Intervals[:len(winner.Economy.Intervals)-1]
	}
	a.groups[key] = append(a.groups[key], game{
		player:        winner.Name,
		economy:       economy,
		buildOrder:    winner.OpeningBuildOrder,
		firstFinished: winner.FirstFinished,
	})
	return ""
}

// Group is the statistics of the winners of one faction on one map.
type Group struct {
	// Map is the exact map name, like "Isidis crack 1.1".
	Map string `json:"map"`

	// Faction is the winners' faction, like "Cortex".
	Faction string `json:"faction"`

	// Games is the number of games.
	Games int `json:"games"`

	// UniquePlayers is the number of different players who won them, told apart by name.
	UniquePlayers int `json:"uniquePlayers"`

	// Economy provides the economy per interval of the reports, oldest first, see EconomyInterval.
	Economy []EconomyInterval `json:"economy"`

	// BuilderBuildOrders provides the opening build orders (report.Player.OpeningBuildOrder) of each builder, like the
	// commander and the first factory, each as a prefix tree: the first steps, most common first, each with the steps
	// which followed it. One tree per builder splits less than one of all builders together, in which builders
	// working at the same time interleave their steps at random.
	BuilderBuildOrders []BuilderBuildOrder `json:"builderBuildOrders"`

	// Milestones provides when units were first finished, see Milestone, earliest median first.
	Milestones []Milestone `json:"milestones"`
}

// Replays returns the number of replays given so far, aggregated or skipped.
func (a *Aggregator) Replays() int {
	return a.replays
}

// Skipped returns the number of replays skipped so far, by reason.
func (a *Aggregator) Skipped() map[SkipReason]int {
	return maps.Clone(a.skipped)
}

// Aggregate computes the statistics of the games added so far: one group per map and winner's faction, sorted by map
// and faction. Groups with fewer than Config.MinPlayers unique players are left out; their economy intervals are not
// trimmed by it, as each interval tells its own number of games and players. Returns the groups and the number of
// groups left out.
func (a *Aggregator) Aggregate() ([]Group, int) {
	groups := make([]Group, 0, len(a.groups))
	small := 0
	for key, games := range a.groups {
		if len(playerNames(games)) < a.config.MinPlayers {
			small++
			continue
		}
		groups = append(groups, newGroup(key, games, a.config))
	}
	slices.SortFunc(groups, func(a, b Group) int {
		return cmp.Or(cmp.Compare(a.Map, b.Map), cmp.Compare(a.Faction, b.Faction))
	})
	return groups, small
}

// newGroup computes the statistics of the games of one group.
func newGroup(key groupKey, games []game, config Config) Group {
	weights := gameWeights(games)
	players := len(playerNames(games))
	return Group{
		Map:                key.mapName,
		Faction:            key.faction,
		Games:              len(games),
		UniquePlayers:      players,
		Economy:            newEconomy(games),
		BuilderBuildOrders: newBuilderBuildOrders(games, weights, players, config),
		Milestones:         newMilestones(games, weights, players, config),
	}
}

// gameWeights returns the weight of each game, by index: 1 divided by the number of games of its player, so that each
// player's games weigh 1 together.
func gameWeights(games []game) []float64 {
	counts := make(map[string]int)
	for _, game := range games {
		counts[game.player]++
	}
	weights := make([]float64, len(games))
	for i, game := range games {
		weights[i] = 1 / float64(counts[game.player])
	}
	return weights
}

// playerNames returns the set of the players of games.
func playerNames(games []game) map[string]bool {
	names := make(map[string]bool)
	for _, game := range games {
		names[game.player] = true
	}
	return names
}
