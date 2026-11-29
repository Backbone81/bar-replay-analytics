# aggregate

## Overview

Package `aggregate` turns the reports (package `report`) of many games into statistics of strong players, for a coach
to compare a player's game with. It groups games per map and faction and computes three things for each group: the
economy per interval as percentiles, the opening build orders of each builder as prefix trees, and when units were
first finished (milestones). The `replay aggregate` command (`cmd/bar-replay-analytics/cmd/replay_aggregate.go`) uses
it to write `aggregate.json`. The shipped baseline `internal/coaching/template/duel-aggregates.json` is made with it.

An `Aggregator` takes one report at a time (`Add`) and keeps only what the statistics need, so thousands of reports
fit in memory. `Aggregate` computes the statistics. The package names things like the report does: a player is the
engine's team, and a team is the engine's allyteam.

## Interface

- `Config` with `BuildOrderDepth`, `BuildOrderMinShare`, `MinPlayers`; `Config.Validate()`
  [aggregator.go:Config, Config.Validate]
- `DefaultConfig`: depth 15, min share 0.05, min players 20 [aggregator.go:DefaultConfig]
- `NewAggregator(config Config) (*Aggregator, error)`: returns an error for an invalid config
  [aggregator.go:NewAggregator]
- `ReadReport(replayFilePath string) (*report.Report, SkipReason, error)` reads the report next to a replay
  (`utils.DemoReportFilePath`) [aggregator.go:ReadReport]
- `(*Aggregator).Add(r *report.Report) SkipReason`, `Skip(reason)`, `Replays() int`,
  `Skipped() map[SkipReason]int`, `Aggregate() ([]Group, int)` [aggregator.go:Aggregator]
- `NonDefaultGameOptions(modOptions tdf.Section) []string`: the economy-changing game options that are set away from
  their default, sorted [filter.go:NonDefaultGameOptions]
- `SkipReason` and its constants: `SkipNoReport`, `SkipInvalidReport`, `SkipOutdatedReport`, `SkipNotDuel`, `SkipAI`,
  `SkipGameOptions`, `SkipIncomeMultiplier`, `SkipNoWinner`, `SkipUnknownFaction` [filter.go:SkipReason]
- JSON output types:
  - `Group` (`map`, `faction`, `games`, `uniquePlayers`, `economy`, `builderBuildOrders`, `milestones`)
    [aggregator.go:Group]
  - `EconomyInterval`, `ResourcesPercentiles`, `ResourcePercentiles`, `MetalExtractorsPercentiles`,
    `BuilderClassesPercentiles`, `BuilderUsePercentiles` [economy.go]
  - `BuilderBuildOrder`, `BuildOrderStep`, `Milestone` [build_order.go]
  - `Percentiles` (`p25`/`p50`/`p75`) and `TimePercentiles` [percentile.go]

## Invariants

- A game is aggregated only if all of these hold: it is a 1v1 (2 teams, 2 players, one player per team, no
  `Controllers`); no AI played; no economy-changing game option is away from its default; every player's
  `IncomeMultiplier` is 1; it has a winner; and the winner's faction is neither empty nor "Random". The checks run in
  that order and the first failure is the `SkipReason` [filter.go:skipReason, isDuel, gameOptionDefaults].
- Only the winner of each game is aggregated [aggregator.go:Add, filter.go:winningPlayer].
- Game options count as non-default after normalization: surrounding whitespace trimmed, lower case, `false`/`true`
  become `0`/`1`, and numbers take their shortest form. Every `multiplier_*` option has a default of `1`
  [filter.go:normalizeOptionValue, multiplierOptionPrefix].
- `ReadReport` reports a report as outdated (`SkipOutdatedReport`) if its `FormatVersion` < `report.FormatVersion`,
  or if its `EventsFormatVersion` < `widget.FormatVersion` [aggregator.go:ReadReport].
- Groups are keyed by the exact map name and the winner's faction, nothing else [aggregator.go:groupKey].
- Each player's games weigh 1 together. For build orders and milestones, each of a player's n games in the group weighs
  1/n [aggregator.go:gameWeights]. The economy weighs each interval on its own: only the games that reach the interval
  count, so a player's k games there weigh 1/k each [economy.go:newEconomyInterval]. Pick rates are shares of the
  group's unique players, not of games [build_order.go:shareOf].
- Economy intervals are matched across games by their time span (`Time`), not by their index, and sorted by start,
  then end [economy.go:newEconomy].
- A game's last economy interval, which ends with the game, is dropped [aggregator.go:Add].
- `Aggregate` leaves out groups with fewer than `MinPlayers` unique players and returns how many it left out. Groups
  are sorted by map, then faction [aggregator.go:Aggregate].
- Build order steps, builders and milestones are listed only when their share is at least `BuildOrderMinShare`
  (tolerance `1e-9`). Trees stop at `BuildOrderDepth`. Siblings are sorted by pick rate, highest first (stable).
  Milestones are sorted by median time, then name [build_order.go:newBuildOrderSteps, newBuilderBuildOrders,
  newMilestones, shareTolerance].
- Milestones merge unit defs that share a name (such as the Armada and Cortex Metal Extractor) and take the earliest
  time of any of them in each game [build_order.go:newMilestones].
- Build order entries with an empty `Builder` are ignored. Identical steps in a different order stay separate
  branches [build_order.go:newBuilderBuildOrders, BuildOrderStep].
- Percentiles are weighted, with linear interpolation between values at the midpoints of their weights. No values
  give zeros. `Percentiles` are rounded to 2 decimals and pick rates to 3. `TimePercentiles` and
  `BuildOrderStep.TimeMedian` are not rounded; they are `report.Duration`s, which print whole seconds
  [percentile.go:weightedPercentile, newPercentiles, newTimePercentiles, roundTo2, roundTo3].

## Side Effects

- `ReadReport` reads one file from disk, `<replay>_report.json` (via `utils.DemoReportFilePath`)
  [aggregator.go:ReadReport].
- Everything else works in memory: there is no network access, and the package writes no files. The caller writes
  `aggregate.json`.
- `Aggregator` is not safe for concurrent use: it has no locks [aggregator.go:Aggregator].

## Verification

- Run: `go test ./internal/aggregate/...`
