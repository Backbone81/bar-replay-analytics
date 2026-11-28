package cmd

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/spf13/cobra"

	"github.com/backbone81/bar-replay-analytics/internal/aggregate"
	"github.com/backbone81/bar-replay-analytics/internal/utils"
)

// The flags of replayAggregateCmd.
var (
	replayAggregateOutput             string
	replayAggregateBuildOrderDepth    int
	replayAggregateBuildOrderMinShare float64
	replayAggregateMinPlayers         int
	replayAggregateFilterMaps         []string
	replayAggregateFilterPlayers      []string
)

// replayAggregateCmd writes the statistics of the reports of many replays.
var replayAggregateCmd = &cobra.Command{
	Use:         "aggregate <replay>...",
	Annotations: map[string]string{needsBarDataDir: "true"}, //nolint:goconst
	Short:       "Write statistics of the winners of many replays as JSON",
	Long: `Reads the reports of replays (from 'replay report') and writes statistics of the winners, per map and faction,
to aggregate.json in the current directory (--output for another file): the economy per interval as percentiles, the
opening build order of each builder as a prefix tree, and when units were first finished. Made for the games of strong
players, such as those 'replay download-top' downloads, to compare a player's game with.

Only 1v1 games of two humans with a winner count, and of those only the winner. Games with game options which change
the economy (such as quick start, starting resources or multipliers) or with a bonus for a player are skipped, as are
replays without a current report: report them first. Each player weighs the same, however many games they won.
Maps and factions with fewer than --min-players different winners are left out: too few for meaningful statistics.

--filter-map and --filter-player select the replays to aggregate; a replay must match both if both are given.

<replay> is a path to a .sdfz file or to a folder; a relative path is relative to the demos/ folder of the BAR data
directory. A folder stands for the .sdfz files directly in it (not in its subfolders), such as "leaderboard" for
demos/leaderboard/.`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		start := time.Now()

		aggregator, err := aggregate.NewAggregator(aggregate.Config{
			BuildOrderDepth:    replayAggregateBuildOrderDepth,
			BuildOrderMinShare: replayAggregateBuildOrderMinShare,
			MinPlayers:         replayAggregateMinPlayers,
		})
		if err != nil {
			return err
		}

		replayFilePaths, err := utils.ResolveReplayPaths(barDataDir, args)
		if err != nil {
			return err
		}

		filter := utils.Filter{
			MapNames:    replayAggregateFilterMaps,
			PlayerNames: replayAggregateFilterPlayers,
		}

		for _, filePath := range replayFilePaths {
			if err := cmd.Context().Err(); err != nil {
				return err
			}
			if err := addReplay(aggregator, filePath, filter); err != nil {
				return err
			}
		}

		result, smallGroups := aggregator.Aggregate()
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		if err := utils.WriteFile(replayAggregateOutput, data, 0o644); err != nil {
			return err
		}

		attributes := []any{
			"total", aggregator.Replays(),
			"aggregated", aggregator.Replays() - skippedCount(aggregator.Skipped()),
			"groups", len(result),
			"groups-below-min-players", smallGroups,
		}
		skipped := aggregator.Skipped()
		for _, reason := range slices.Sorted(maps.Keys(skipped)) {
			attributes = append(attributes, "skipped-"+string(reason), skipped[reason])
		}
		attributes = append(attributes,
			"output", replayAggregateOutput,
			"duration", time.Since(start).Round(time.Second),
		)
		log.Info("Finished all replays", attributes...)
		return nil
	},
}

// addReplay adds the game of the replay filePath to aggregator if it matches filter, or counts why it is skipped.
// Returns an error if a filter is given and the replay cannot be read.
func addReplay(aggregator *aggregate.Aggregator, filePath string, filter utils.Filter) error {
	shortFilePath := utils.RelativePath(utils.DemosDir(barDataDir), filePath)
	// Only a filter needs the replay itself: a missing report does not tell the map and the players.
	if len(filter.MapNames) > 0 || len(filter.PlayerNames) > 0 {
		replayInfo, err := utils.ReadReplayInfo(filePath)
		if err != nil {
			return fmt.Errorf("reading replay %s: %w", shortFilePath, err)
		}
		if !filter.Matches(replayInfo) {
			return nil
		}
	}

	r, reason, err := aggregate.ReadReport(filePath)
	if reason != "" {
		log.Info("Skipping replay", "file-path", shortFilePath, "reason", reason, "error", err)
		aggregator.Skip(reason)
		return nil
	}
	if reason := aggregator.Add(r); reason != "" {
		log.Info("Skipping replay", "file-path", shortFilePath, "reason", reason)
	}
	return nil
}

// skippedCount returns the number of skipped replays of skipped, which provides them by reason.
func skippedCount(skipped map[aggregate.SkipReason]int) int {
	count := 0
	for _, n := range skipped {
		count += n
	}
	return count
}

func init() {
	replayCmd.AddCommand(replayAggregateCmd)
	flags := replayAggregateCmd.Flags()
	flags.StringVar(
		&replayAggregateOutput,
		"output",
		"aggregate.json",
		"The file to write the statistics to, replacing an existing one. A relative path is relative to the current "+
			"directory.",
	)
	flags.IntVar(
		&replayAggregateBuildOrderDepth,
		"build-order-depth",
		aggregate.DefaultConfig.BuildOrderDepth,
		"The most steps a build order tree follows.",
	)
	flags.Float64Var(
		&replayAggregateBuildOrderMinShare,
		"build-order-min-share",
		aggregate.DefaultConfig.BuildOrderMinShare,
		"The smallest share of a group's players, from 0 to 1, a build order step, a builder's build order or a "+
			"milestone needs to be listed.",
	)
	flags.IntVar(
		&replayAggregateMinPlayers,
		"min-players",
		aggregate.DefaultConfig.MinPlayers,
		"The fewest different winners a map and faction needs to be listed.",
	)
	flags.StringArrayVar(
		&replayAggregateFilterMaps,
		"filter-map",
		nil,
		"Select the replays whose mapname contains this text, ignoring case, so \"argent strata\" selects every "+
			"version of Argent Strata. Repeat for several maps.",
	)
	flags.StringArrayVar(
		&replayAggregateFilterPlayers,
		"filter-player",
		nil,
		"Select the replays in which a player or an AI (not a spectator) has this name, ignoring case. Repeat for "+
			"several players.",
	)
}
