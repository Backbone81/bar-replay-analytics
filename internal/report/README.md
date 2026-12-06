# report

## Overview

Package `report` turns one replay into the coaching report that `replay report` writes as `<replay>_report.json`.
`NewReport` takes three inputs: the replay (`demo.Demo`, with its `TeamStatistics` history and trailer), its parsed
start script (`tdf.Section`) and the events file of its playback (`events.File`, written by the analytics widget). From
them it builds a `Report`: game metadata, a map grid, the teams, and for each player the economy, combat, loss
locations, resurrections, opening build order, first finished units, builders and factories. A person or an AI coach reads the
report as it is, so it holds totals and per-interval aggregates, not raw events. Times are game time, written as
`m:ss`. Names follow the BAR UI: a report "player" is the engine's team, a report "team" is the engine's allyteam
(`doc.go`).

Callers: `cmd/bar-replay-analytics/cmd/replay_report.go` (`WriteReport`, `ValidateReportFile`, `DefaultConfig` for
the flag defaults and `WithOpeningLength`, `WithOpeningIntervalLength`, `WithIntervalLength`) and
`internal/aggregate` (reads the `Report` types back from JSON and compares `FormatVersion`) and
`cmd/bar-replay-analytics/cmd/replay_map.go` (`ReadReport`, `Deaths`, `Window`, `MapGrid.Cell`, `ColumnEdge`, `RowEdge`,
`ColumnName`, `ParseDuration`).

## Interface

Entry points:
- `[report.go:NewReport]` `NewReport(replay *demo.Demo, setupScript *tdf.Section, eventsFile *events.File, options ...Option) (*Report, error)`.
  It starts from `DefaultConfig` and applies the options.
- `[report.go:ReadReport]` `ReadReport(filePath string, options ...Option) (*Report, *events.File, error)` reads
  `<replay>_events.json` (refusing a format below the widget's) and the replay and returns the report with the events
  file, writing nothing.
- `[report.go:WriteReport]` `WriteReport(filePath string, options ...Option) error` calls `ReadReport`, then writes the
  indented JSON to `<replay>_report.json` next to the replay.
- `[death.go:Deaths]` `Deaths(eventsFile, players, playerID, window, endFrame) []Death`: the kills and losses of one
  player as `Combat` counts them, each with frame, metal and the position the unit died at (a kill: where the victim
  died), inside a `[death.go:Window]` (`From`, `To`; zero `To` is the end of the game) with the interval rule of
  `[interval.go:frameSpan.holds]`.
- `[report.go:ValidateReportFile]` `ValidateReportFile(filePath string) error`: an error means the report is missing,
  unreadable or outdated (by `FormatVersion` or by the events format version), so it must be written again.
- `[report.go:FormatVersion]` the report format version, currently `3`.

Configuration:
- `[config.go:Config]` has the fields `OpeningLength`, `OpeningIntervalLength`, `IntervalLength`,
  `OpeningBuildOrderLength`, `IdleStretchLength`, `MapGridCellSize` and `EmptyStorageFraction`. `[config.go:Config.Validate]` checks them.
- `[config.go:DefaultConfig]` is 10 min opening in 1 min intervals, then 5 min intervals; 5 min opening build order;
  1 min idle stretches; 2048 elmo grid cells; empty storage below 10%.
- `[option.go:Option]` and the `With*` setters `WithOpeningLength`, `WithOpeningIntervalLength`, `WithIntervalLength`,
  `WithOpeningBuildOrderLength`, `WithIdleStretchLength`, `WithMapGridCellSize` and `WithEmptyStorageFraction`.

Report types, which are also the JSON schema of `<replay>_report.json`:
- `[report.go:Report]` has `FormatVersion`, `EventsFormatVersion`, `Metadata`, `MapGrid`, `Teams` and `Players`.
- `[metadata.go:Metadata]` holds the engine and game version, map, game ID, start time, duration, winning teams, and the
  mod and map options.
- `[team.go:Team]` and `[player.go:Player]`, with `[player.go:AI]`.
- `[economy.go:Economy]`, `EconomyInterval`, `Resources` and `Resource` (`Wasted` is the engine's excess).
- `[metal_extractor.go:MetalExtractors]` counts `Tech1` and `Tech2`.
- `[stored.go:Stored]` and `StoredResource`: level, overflow, empty fraction and storage, per interval and for the
  game.
- `[value.go:Value]` and `UnitValue`: metal and count of the finished units held at each interval's end, by category.
- `[builder.go:Builder]`, `BuildCount`, `BuilderClasses` and `BuilderUse`; `[factory.go:FactoryClasses]`.
  `Player.Factories` is a `[]Builder` too.
- `[combat.go:Combat]`, `CombatInterval`, `Casualties`, `UnitTypeCasualties`, `DeadUnits` and `Production`.
- `[loss_location.go:LossLocationInterval]` and `CellLosses`.
- `[map_grid.go:MapGrid]`, `Size` and `StartPosition`; `MapGrid.Cell(x, z)`, `MapGrid.ColumnEdge(i)`,
  `MapGrid.RowEdge(i)` (the elmo a column or row starts at, from the same formula as `Cell`, not multiples of
  `CellSize`) and `ColumnName(i)`.
- `[resurrection.go:Resurrection]`, `ResurrectionInterval` and `Resurrected`.
- `[build_order.go:BuildOrderEntry]` and `[first_finished.go:FirstFinishedEntry]`.

Time types and constants:
- `[duration.go:Duration]` is written to JSON as `"m:ss"`, rounded to whole seconds, with minutes not carried over
  into hours and a leading `-` when negative. `[duration.go:ParseDuration]` reads that form back.
- `[interval.go:Interval]` is written to JSON as `"m:ss-m:ss"`; reading one rejects a negative end.
- `[common.go:GameSpeed]` is 30 frames per second.
- `[resurrection.go:ResurrectEnergyCostFactor]` is 0.5.

No subdirectories with code. `testdata/` holds the golden reports `report.json` and `report_intervals.json`.

## Invariants

Versioning:
- Raise `FormatVersion` whenever the report of the same replay and events file would differ (a field added, removed or
  computed differently). The golden test fails on every such change to remind you
  (`[report.go:FormatVersion]`, `report_test.go` "golden report").
- `WriteReport` refuses an events file whose `FormatVersion` is lower than `widget.FormatVersion`
  (`[report.go:WriteReport]`).

Input checks in `NewReport`, each of which returns an error:
- an invalid `Config`;
- a start script that the engine would refuse, such as a missing team leader, a reference to a team that does not
  exist, or more than one of `handicap`, `advantage` and `incomemultiplier` (`[player.go:newPlayers]`,
  `[player.go:incomeMultiplier]`);
- a different number of players in the statistics and in the start script, unless the statistics are empty;
- an events file that fails `Validate`;
- an events file of another map, game version or player count (`[report.go:validateEventsGame]`);
- a builder in the opening build order whose unit def has no build speed (`[build_order.go]`);
- a `techlevel` custom param that is not a number, on a metal extractor (`[metal_extractor.go:isTech2]`), a builder
  (`[builder.go:builderClassOf]`) or a factory (`[factory.go:factoryClassOf]`).

IDs and ordering:
- Player and team IDs are the engine's team and allyteam IDs. Start script sections are renumbered without gaps in the
  order of their numbers, as `CGameSetup::LoadTeams` does (`[team.go:newTeams]`, `[player.go:newPlayers]`). Gaia is
  never a player or a team.
- Interval boundaries depend only on `Config` and the statistics period, never on the game. They are rounded up to
  whole statistics periods. The last interval ends with the game, so it may be shorter
  (`[interval.go:newIntervalSpans]`).
- `Economy`, `Combat` and `Resurrection` share the same intervals (an `Economy` built from the totals alone has
  none, see below). `LossLocations` merges the opening into one interval
  (`[loss_location.go:lossLocationSpans]`).
- An event exactly at an interval's end counts in that interval. Events after the last interval count in the last one.

Sources:
- The economy comes from the replay's `TeamStatistics` history, or from the events file's `TeamStats` when that holds
  more entries for the player (a replay from the replay database holds only the totals)
  (`[economy.go:economyHistory]`). `Economy` is nil when neither source has statistics of the player, and its
  `Intervals` are empty when the history holds only the totals (`[economy.go]`).
- `Player.Faction` is the start script's `side`, replaced by the side of the player's start unit when the events file
  holds it (`[player.go:setFactionFromStartUnit]`).

Unit tracking:
- Unit IDs are reused after a unit dies. Every event pass resets what it knows of an ID on `UnitCreated`
  (`[built_unit.go:builtUnits]`, `[builder.go:newBuilderActivities]`, `[combat.go:newCombatHistories]`).
- A built unit was started by a builder and finished in a later frame. A unit finished in the frame it was created is
  left out of build orders and first finished units (`[built_unit.go:builtUnits]`). It counts under `Resurrection`
  only if its builder's unit def can resurrect (`CanResurrect`) (`[resurrection.go:newResurrectionHistories]`).

Builders:
- A builder is a mobile builder that is not a factory and cannot resurrect, so nano turrets are excluded. A unit def
  with the custom param `iscommander` is a commander; tech level 2 or more is tech 2 (`[builder.go:builderClassOf]`,
  `[metal_extractor.go:isTech2]`).
- A builder is idle from `UnitIdle` or a `UnitCommand` with `CommandCount == 0` until a `UnitCommand` with
  `CommandCount > 0` (`[builder.go:newBuilderActivities]`).
- Factories (`IsFactory`) are followed by the same tracker with `factoryClassOf` and the same idle rule. Tiers by
  `techlevel`: below 2 (or missing) `tech1`, below 3 `tech2`, else `tech3` (`[factory.go]`, `[metal_extractor.go:techLevel]`).

Stored resources and value:
- Level and storage come from the `TeamResources` readings, each standing for the time until the next one (or the
  game's end, or the player's `TeamDied`, after which readings are left out). A reading counts in the interval its
  frame is in. `OverflowFraction` comes from the statistics' excess per 15-s period, weighted by the period's overlap
  with the interval (`[stored.go:storedIn]`). `Economy.Stored` is nil without at least 2 statistics entries.
- Value is held at the end of each interval (after the changes of that frame); a unit counts in the first matching
  category: economy (commander, builder, unitgroup `metal`/`energy`), army, defense, other (`[value.go:valueCategoryOf]`).

Combat:
- A loss is not counted when its metal came back: reclaimed by its own player or an ally, or a metal extractor that a
  gadget killed without an attacker, which is an upgrade refund (`[combat.go:isRefunded]`).
- Kills of own or allied units are not counted.
- Units of a player count neither as kills nor as losses from that player's `TeamDied` on (`[combat.go:addDeath]`).
- A unit killed by the death explosion of an allied unit is credited to whoever killed the exploded unit, down the
  chain (`[death_explosion.go:deathExplosionCredits.credit]`). A unit hit after its attacker died stays unattributed;
  the report does not guess the owner.
- A finished unit that is reclaimed counts with build progress 1, so with its full metal and energy cost
  (`[combat.go:addDeath]`).
- `UnitTypeCasualties.KilledBy` lists at most 3 killer names (`[combat.go:killedByLength]`).

Map grid:
- Cells are at most `MapGridCellSize` per side. Columns are named A, B, ... along x and rows 1, 2, ... along z, so A1
  is the top left corner. Positions off the map are clamped to the edge cell (`[map_grid.go:MapGrid.Cell]`).

Rounding:
- `IdleFraction`, `BuilderUse` and the fractions of `StoredResource` are rounded to 2 decimals, its amounts to whole
  units.
- `DeadUnits` metal and energy are rounded to whole amounts, and `Production` to tenths.
- `BuildRate` is rounded to 2 decimals.
- `Resurrected` metal value and energy spent are rounded to whole amounts (`[resurrection.go:Resurrected.rounded]`).

## Side Effects

- `[report.go:WriteReport]` reads `<replay>_events.json` (`events.ReadFile`) and the `.sdfz` replay
  (`demo.ReadFile(..., demo.ReadUntilEnd)`). It writes `<replay>_report.json` next to the replay with mode `0644` and
  replaces any existing report. The write goes through `utils.WriteFile`: a temporary `.part-*` file that is then
  renamed.
- `[report.go:ValidateReportFile]` reads the report file it is given.
- `NewReport` and everything else in the package are pure: no I/O and no global state changes. `Config` is copied
  before the options are applied, so `DefaultConfig` stays unchanged.
- Running the test with `-update` overwrites `testdata/report.json` and `testdata/report_intervals.json`
  (`suite_test.go:update`).

## Verification

- Run: `go test ./internal/report/...` from the repository root.
- After an intended change to the report output, raise `FormatVersion`, then regenerate the golden files with
  `go test ./internal/report -update`.
