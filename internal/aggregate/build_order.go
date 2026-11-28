package aggregate

import (
	"cmp"
	"slices"

	"github.com/backbone81/bar-replay-analytics/internal/report"
)

// shareTolerance absorbs the rounding error of summed weights when a share is compared with Config.BuildOrderMinShare,
// so that 1 player in 20 has a share of 5%.
const shareTolerance = 1e-9

// BuildOrderStep is one step of a build order prefix tree: the players whose build orders begin with the steps from the
// root to this one, and what they built next. The steps are not merged in any way: two openings which build the same
// in another order are two branches.
type BuildOrderStep struct {
	// Name is the name of the unit or building, like "Metal Extractor".
	Name string `json:"name"`

	// PickRate is the share of the group's players whose build orders begin with this branch, from 0 to 1, with each
	// player's games weighing 1 together: a player who played it in 2 of 4 games adds half a player. It is a share of
	// the whole group, not of the step before.
	PickRate float64 `json:"pickRate"`

	// UniquePlayers is the number of different players who played this branch at least once.
	UniquePlayers int `json:"uniquePlayers"`

	// Games is the number of games which played this branch.
	Games int `json:"games"`

	// TimeMedian is the weighted median of when this step was finished in these games.
	TimeMedian report.Duration `json:"timeMedian"`

	// Next provides the steps which followed, most common first: only those with at least Config.BuildOrderMinShare,
	// and none beyond Config.BuildOrderDepth steps from the root. So the pick rates of Next add up to less than
	// PickRate where
	// build orders ended, split into rare steps, or the depth was reached.
	Next []BuildOrderStep `json:"next,omitempty"`
}

// BuilderBuildOrder is the opening build order of one builder or factory, like "Cortex Commander 1" or "Bot Lab 1"
// (report.BuildOrderEntry.Builder), as a prefix tree: what it started that was finished in the opening build order,
// in the order it was finished.
type BuilderBuildOrder struct {
	// Builder is the numbered name of the builder.
	Builder string `json:"builder"`

	// PickRate is the share of the group's players with this builder in their opening build order, see
	// BuildOrderStep.PickRate.
	PickRate float64 `json:"pickRate"`

	// UniquePlayers is the number of different players with this builder in their opening build order at least once.
	UniquePlayers int `json:"uniquePlayers"`

	// Games is the number of games with this builder in the opening build order.
	Games int `json:"games"`

	// BuildOrder provides the first steps of the builder, most common first, see BuildOrderStep.
	BuildOrder []BuildOrderStep `json:"buildOrder"`
}

// Milestone is when the players of a group first finished a unit (report.Player.FirstFinished), over the whole game.
type Milestone struct {
	// Name is the name of the unit or building, like "Advanced Bot Lab".
	Name string `json:"name"`

	// PickRate is the share of the group's players who built it, see BuildOrderStep.PickRate. A game too short to
	// reach it counts as not built.
	PickRate float64 `json:"pickRate"`

	// UniquePlayers is the number of different players who built it at least once.
	UniquePlayers int `json:"uniquePlayers"`

	// Games is the number of games it was built in.
	Games int `json:"games"`

	// Time provides the weighted percentiles of when the first one was finished, in the games it was built in.
	Time TimePercentiles `json:"time"`
}

// sequence is the build order of one game with the game's weight.
type sequence struct {
	// player is the game's winner.
	player string

	// weight is the game's weight, see gameWeights.
	weight float64

	// entries provides the build order.
	entries []report.BuildOrderEntry
}

// newBuildOrderTree returns the first steps of the prefix tree of sequences, see BuildOrderStep, with shares of
// players.
func newBuildOrderTree(sequences []sequence, players int, config Config) []BuildOrderStep {
	if steps := newBuildOrderSteps(sequences, 0, players, config); steps != nil {
		return steps
	}
	return []BuildOrderStep{}
}

// newBuildOrderSteps returns the steps at depth (0 for the first) of the prefix tree of sequences, which all begin with
// the same depth steps, with their next steps, see BuildOrderStep.
func newBuildOrderSteps(sequences []sequence, depth int, players int, config Config) []BuildOrderStep {
	if depth >= config.BuildOrderDepth {
		return nil
	}
	var names []string
	byName := make(map[string][]sequence)
	for _, sequence := range sequences {
		if len(sequence.entries) <= depth {
			continue
		}
		name := sequence.entries[depth].Name
		if _, ok := byName[name]; !ok {
			names = append(names, name)
		}
		byName[name] = append(byName[name], sequence)
	}

	var steps []BuildOrderStep
	for _, name := range names {
		branch := byName[name]
		share, branchPlayers := shareOf(branch, players)
		if share+shareTolerance < config.BuildOrderMinShare {
			continue
		}
		times := make([]weightedValue, len(branch))
		for i, sequence := range branch {
			times[i] = weightedValue{value: durationSeconds(sequence.entries[depth].Time), weight: sequence.weight}
		}
		steps = append(steps, BuildOrderStep{
			Name:          name,
			PickRate:      roundTo3(share),
			UniquePlayers: branchPlayers,
			Games:         len(branch),
			TimeMedian:    newTimePercentiles(times).P50,
			Next:          newBuildOrderSteps(branch, depth+1, players, config),
		})
	}
	slices.SortStableFunc(steps, func(a, b BuildOrderStep) int { return cmp.Compare(b.PickRate, a.PickRate) })
	return steps
}

// shareOf returns the share of players the weights of sequences add up to, and the number of players they are of.
func shareOf(sequences []sequence, players int) (float64, int) {
	weight := 0.0
	names := make(map[string]bool)
	for _, sequence := range sequences {
		weight += sequence.weight
		names[sequence.player] = true
	}
	return weight / float64(players), len(names)
}

// newBuilderBuildOrders returns the build order trees of the builders of games, see BuilderBuildOrder, with weights by
// game, most common builder first: only builders with at least Config.BuildOrderMinShare.
func newBuilderBuildOrders(games []game, weights []float64, players int, config Config) []BuilderBuildOrder {
	var builders []string
	byBuilder := make(map[string][]sequence)
	for i, game := range games {
		entries := make(map[string][]report.BuildOrderEntry)
		var gameBuilders []string
		for _, entry := range game.buildOrder {
			if entry.Builder == "" {
				continue
			}
			if _, ok := entries[entry.Builder]; !ok {
				gameBuilders = append(gameBuilders, entry.Builder)
			}
			entries[entry.Builder] = append(entries[entry.Builder], entry)
		}
		for _, builder := range gameBuilders {
			if _, ok := byBuilder[builder]; !ok {
				builders = append(builders, builder)
			}
			byBuilder[builder] = append(byBuilder[builder], sequence{
				player:  game.player,
				weight:  weights[i],
				entries: entries[builder],
			})
		}
	}

	result := []BuilderBuildOrder{}
	for _, builder := range builders {
		sequences := byBuilder[builder]
		share, builderPlayers := shareOf(sequences, players)
		if share+shareTolerance < config.BuildOrderMinShare {
			continue
		}
		result = append(result, BuilderBuildOrder{
			Builder:       builder,
			PickRate:      roundTo3(share),
			UniquePlayers: builderPlayers,
			Games:         len(sequences),
			BuildOrder:    newBuildOrderTree(sequences, players, config),
		})
	}
	slices.SortStableFunc(result, func(a, b BuilderBuildOrder) int { return cmp.Compare(b.PickRate, a.PickRate) })
	return result
}

// newMilestones returns the milestones of games, see Milestone, with weights by game, earliest median first: only units
// with at least Config.BuildOrderMinShare. Unit defs of the same name, like the Metal Extractor of Armada and Cortex,
// count as one, from the first of them.
func newMilestones(games []game, weights []float64, players int, config Config) []Milestone {
	var names []string
	times := make(map[string][]weightedValue)
	gamePlayers := make(map[string][]string)
	for i, game := range games {
		first := make(map[string]report.Duration)
		var gameNames []string
		for _, entry := range game.firstFinished {
			if time, ok := first[entry.Name]; !ok || entry.Time < time {
				if !ok {
					gameNames = append(gameNames, entry.Name)
				}
				first[entry.Name] = entry.Time
			}
		}
		for _, name := range gameNames {
			if _, ok := times[name]; !ok {
				names = append(names, name)
			}
			times[name] = append(times[name], weightedValue{value: durationSeconds(first[name]), weight: weights[i]})
			gamePlayers[name] = append(gamePlayers[name], game.player)
		}
	}

	result := []Milestone{}
	for _, name := range names {
		weight := 0.0
		for _, value := range times[name] {
			weight += value.weight
		}
		share := weight / float64(players)
		if share+shareTolerance < config.BuildOrderMinShare {
			continue
		}
		result = append(result, Milestone{
			Name:          name,
			PickRate:      roundTo3(share),
			UniquePlayers: countDistinct(gamePlayers[name]),
			Games:         len(times[name]),
			Time:          newTimePercentiles(times[name]),
		})
	}
	slices.SortStableFunc(result, func(a, b Milestone) int {
		return cmp.Or(cmp.Compare(a.Time.P50, b.Time.P50), cmp.Compare(a.Name, b.Name))
	})
	return result
}

// countDistinct returns the number of distinct values of values.
func countDistinct(values []string) int {
	set := make(map[string]bool)
	for _, value := range values {
		set[value] = true
	}
	return len(set)
}
