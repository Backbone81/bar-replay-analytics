# cmd (Cobra command tree)

## Overview

Package `cmd` holds the Cobra command tree of the `bar-replay-analytics` CLI. Each file defines one command and
registers it in its `init()`. The command flags go into package-level variables. The commands themselves hold no
analysis logic: they parse flags and arguments and pass the work to `internal/` packages (`demo`, `tdf`, `report`,
`aggregate`, `smf`, `mapimage`, `mapgen`, `replay/player`, `replay/player/widget`, `replay/downloader`, `barlive`, `coaching`, `utils`,
`logger`).

## Interface

Exported symbol:

- `Execute()` (`root.go:Execute`) runs `rootCmd` under a context that Ctrl-C (`os.Interrupt`) or `SIGTERM` cancels.
  It calls `os.Exit(1)` on any error. `main.main` is its only caller.

Command tree (`Use` strings and flags as defined in source):

| Command | File / symbol | Args | Flags | Delegates to |
| --- | --- | --- | --- | --- |
| `bar-replay-analytics` | `root.go:rootCmd` | none | persistent `--bar-data-dir` (default `""`, autodetect) | `utils.BarDataDir` |
| `init` | `init.go:initCmd` | `cobra.NoArgs` | none | `utils.WriteTemplate(log, coaching.Template, ".")` |
| `install-widget` | `install_widget.go:installWidgetCmd` | `cobra.NoArgs` | none | `utils.WriteTemplate(log, widget.Template, utils.AnalyticsWidgetDir(barDataDir))` |
| `replay` | `replay.go:replayCmd` | group only | none | none |
| `replay inspect <replay>` | `replay_inspect.go:replayInspectCmd` | `cobra.ExactArgs(1)` | none | `demo.ReadFile(..., demo.ReadUntilEnd)` then `writeJSON` |
| `replay script <replay>` | `replay_script.go:replayScriptCmd` | `cobra.ExactArgs(1)` | none | `demo.ReadFile`, `tdf.Parse(replay.SetupScript)` then `writeJSON` |
| `replay play <replay>...` | `replay_play.go:replayPlayCmd` | `cobra.MinimumNArgs(1)` | `--parallel` (0), `--engine-threads` (`replayplayer.DefaultConfig.WorkerThreadCount`), `--filter-map`, `--filter-player`, `--max-replays` (0) | `replayplayer.NewBatchPlayer(...).Run` |
| `replay report <replay>...` | `replay_report.go:replayReportCmd` | `cobra.MinimumNArgs(1)` | `--opening-length`, `--opening-interval-length`, `--interval-length` (`report.DefaultConfig.*`), `--filter-map`, `--filter-player` | `utils.ResolveReplayPaths`, `utils.ReadReplayInfo`, `report.ValidateReportFile`, `report.WriteReport` |
| `replay map <replay>` | `replay_map.go:replayMapCmd` | `cobra.ExactArgs(1)` | `--layers` (`grid`; `grid`, `spawns`, `losses`, `kills`, `mexes`, `geos`), `--player`, `--from` (`0:00`), `--to` (end), `--mark` (repeatable `x,z,label`), `--output` (`<replay name>_map_<layers>[_<from>-<to>].png`) | `utils.ResolveReplayPaths`, `report.ReadReport`, `report.Deaths`, `utils.MapArchivePath`, `smf.ReadMinimap`, `mapimage.Draw`, `mapimage.Legend`, `utils.WriteFile` |
| `replay aggregate <replay>...` | `replay_aggregate.go:replayAggregateCmd` | `cobra.MinimumNArgs(1)` | `--output` (`aggregate.json`), `--build-order-depth`, `--build-order-min-share`, `--min-players` (`aggregate.DefaultConfig.*`), `--filter-map`, `--filter-player` | `aggregate.NewAggregator`, `aggregate.ReadReport`, `Aggregator.Add/Skip/Aggregate` |
| `mapgen` (hidden, experimental) | `mapgen.go:mapgenCmd` | `cobra.NoArgs` | `--size` (`10x10`), `--min-height` (-100), `--max-height` (300), `--water` (0.15), `--steepness` (0.5), `--symmetry` (`point`), `--erosion` (`none`), `--seed` (random), `--install` | `mapgen.ParseSize`, `Params.Validate`, `mapgen.Generate`, `utils.MapsDir`, `utils.CreateFile` |
| `replay download-top` | `replay_download_top.go:replayDownloadTopCmd` | `cobra.NoArgs` | `--game-type` (`duel`), `--top` (10), `--days` (7), `--map`, `--dry-run` | `replaydownloader.New(...).Run` |

Unexported helpers that other files in the package share:

- `needsBarDataDir` (`root.go`): annotation key. Only commands that set it get the data dir resolved in
  `rootCmd.PersistentPreRunE`.
- `barDataDir`, `log` (`root.go`): the shared data dir and the logger (`logger.New(os.Stderr)`).
- `replayPath(arg)` (`root.go`): returns `arg` if that file exists, otherwise `<demos dir>/arg`.
- `writeJSON(value)` (`root.go`): indented JSON to stdout.
- `addReplay`, `skippedCount` (`replay_aggregate.go`) and `toGameType` (`replay_download_top.go`; maps `duel`,
  `small-team`, `large-team` and `ffa` to `barlive.GameType*`, and passes any other value through unchanged).

## Invariants

- The BAR data dir is autodetected only when `--bar-data-dir` is empty and the command has the `needsBarDataDir`
  annotation (`root.go:rootCmd.PersistentPreRunE`). Every command except `init`, `mapgen` and the `replay` group sets
  that annotation. `mapgen` looks the data dir up itself, and only with `--install` (`mapgen.go:mapgenDir`), since an
  annotation cannot depend on a flag.
- `init` and `install-widget` never overwrite a file. They stop with an error at the first file that exists
  (`utils.WriteTemplate`, as stated in `init.go:initCmd.Long` and `install_widget.go:installWidgetCmd.Long`).
- `inspect` and `script` take one file path. If the file does not exist, the name is looked up in `demos/`
  (`root.go:replayPath`). `play`, `report` and `aggregate` take files or folders. Relative paths are resolved against
  `demos/`, and a folder means the `.sdfz` files directly in it (`utils.ResolveReplayPaths`).
- `map` resolves its one argument like `report` but needs exactly one `.sdfz`, checks every flag before reading
  anything, uses the report's default config so the grid matches a report written with defaults, and fails when the
  map archive is missing or its size differs from the events file's (`replay_map.go`).
- With both `--filter-map` and `--filter-player` given, a replay must match both (`utils.Filter.Matches`).
- `report` reads the header and start script of every replay (`utils.ReadReplayInfo`), even without a filter, so a
  replay file it cannot read fails the command before its report is checked. It skips a replay whose report is
  current (`report.ValidateReportFile`) and stops at the first failing replay (`replay_report.go:replayReportCmd.RunE`).
- `aggregate` reads the replay file itself only when a filter is set, and then a replay file it cannot read fails the
  command. Replays with missing, invalid or outdated reports are counted by skip reason and do not fail it
  (`replay_aggregate.go:addReplay`, `aggregate.ReadReport`).
- `play`, `report` and `aggregate` check `cmd.Context().Err()` between replays, or pass the context on, so Ctrl-C stops
  them (`root.go:Execute`).
- `SilenceUsage: true` (`root.go:rootCmd`): errors do not print the usage text.
- Any change to what these commands do or write must also update `internal/coaching/template/AGENTS.md`. This is a
  repo owner rule, not something the code enforces. The one exception: hidden experimental commands that the coach
  does not use (`mapgen`).

## Side Effects

- `init` writes the coaching workspace template (`AGENTS.md`, `player.md`, `training-log.md`,
  `duel-aggregates.json`, `work/`) into the current directory (`init.go`).
- `install-widget` writes the analytics widget into `LuaUI/Widgets/bar-replay-analytics/` of the data dir
  (`install_widget.go`).
- `replay play` starts `spring-headless` processes and downloads missing engines, games and maps into the data dir. It
  writes `<replay>_events.json` and `<replay>.log` next to each replay and uses temporary write dirs
  (`internal/replay/player`).
- `replay report` writes or replaces `<replay>_report.json` next to each replay (`report.WriteReport`).
- `replay map` writes or replaces one PNG (`--output`, default in the current directory) through `utils.WriteFile`,
  logging when it replaces a file, and prints its absolute path and the legend to stdout (`replay_map.go`).
- `replay aggregate` writes or replaces `--output` (default `aggregate.json` in the current directory) through
  `utils.WriteFile` (`replay_aggregate.go`).
- `replay download-top` makes network calls to the BAR web services and writes `.sdfz` files plus `index.json` into
  `demos/leaderboard/`. Each download goes to a `.part-<random>` file first (`replay_download_top.go`,
  `internal/replay/downloader`).
- `mapgen` creates one `<name>.sdz` in the current directory, or with `--install` in the data dir's `maps/` (created
  if missing), through `utils.CreateFile`: it never overwrites, and checks before generating that the file does not
  exist (`mapgen.go`).
- `inspect` and `script` print JSON to stdout. All commands log to stderr (`root.go:log`).
- `Execute` installs a signal handler for `os.Interrupt` and `SIGTERM` (`signal.NotifyContext`).

## Verification

- Run: `go test ./cmd/...` from the module root. The package has no test files, so this only checks that it compiles.
  Run `go test ./...` for the whole module.
