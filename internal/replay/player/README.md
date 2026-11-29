# player

## Overview

Package `player` plays BAR replays back in `spring-headless` to write their events files. A `Player` first makes sure
that the replay's engine, map and game are in the data dir, and downloads what is missing. It then runs the engine
with a temporary write dir of its own. The embedded analytics widget writes the events file into that write dir. `Run`
copies the file next to the replay as `<replay name>_events.json`, and the engine's output goes to
`<replay name>.log`. A `BatchPlayer` plays many replays with several `Player`s in parallel. All of them share one
`AssetManager`, which serializes the downloads.

## Interface

- `Config`, `DefaultConfig`, `Config.Validate` (`config.go`): `Logger`, `DataDir` (default `data`), `WorkerThreadCount`
  (default 2), `AssetManager` (required), `ConcurrentReplays` (default 1), `Filter` (`utils.Filter`), `MaxReplays`
  (0 = no limit), `WidgetStartTimeout` (default 5 min), `WidgetHeartbeatTimeout` (default 3 min).
- `Option` and `With*` (`option.go`): `WithLogger`, `WithDataDir`, `WithWorkerThreadCount`, `WithAssetManager`,
  `WithConcurrentReplays`, `WithFilter`, `WithMaxReplays`, `WithWidgetStartTimeout`, `WithWidgetHeartbeatTimeout`,
  `WithConfig` (replaces the whole `Config`).
- `Player` (`player.go`):
  - `New(options...)` makes `DataDir` absolute and validates the `Config`.
  - `Prepare(ctx, *utils.ReplayInfo)` ensures the engine first, then the map and the game.
  - `Run(ctx, *utils.ReplayInfo)` plays the replay back and copies the events file.
  - `ErrRmlUiShutdownCrash` is the error of the known crash on exit (see Invariants).
- `BatchPlayer` (`batch_player.go`):
  - `NewBatchPlayer(options...)` makes `DataDir` absolute. A `ConcurrentReplays` of 0 becomes
    `min(NumCPU/2, available memory / 6 GiB)`, at least 1. A missing `AssetManager` is created from
    `DefaultAssetManagerConfig`.
  - `Run(ctx, paths...)` resolves the paths with `utils.ResolveReplayPaths`. A relative path is relative to the data
    dir's `demos/`, a folder stands for the replay files directly in it, and the result is sorted and deduplicated.
  - `IsEventsFileCurrent(replayFilePath)` reports whether the replay's events file is current.
- `AssetManager` (`asset_manager.go`): `NewAssetManager(AssetManagerConfig)`, `EnsureEngineVersion`, `EnsureMap`,
  `EnsureGame` (each fails if the engine version is not a release tag) and `DownloadFile(ctx, url, filePath)`.
- `AssetManagerConfig` (`asset_manager_config.go`): `Logger` (required), `DataDir` (default `"data"`) and
  `EngineDownloadURLTemplates` (at least one), checked by `Validate`. `NewAssetManager` makes `DataDir` absolute and
  fails when a template does not parse as a Go `text/template`.
- `DefaultAssetManagerConfig` and `EngineDownloadURLData{EngineVersion, OS}`: the engine download URL templates try
  BAR's CDN (`files-cdn.beyondallreason.dev/download?category=engine_<os>64&springname=<tag>`) first, then the
  RecoilEngine GitHub release `.7z`.
- `Inventory` (`inventory.go`): `NewInventory(dataDir)`, `EngineVersionAvailable`/`AddEngineVersion`,
  `MapAvailable`/`AddMap` (by normalized map name), `GameAvailable`/`AddGame` (by rapid name) and `Refresh`.
- `Watchdog` (`watchdog.go`): `NewWatchdog(startTimeout, heartbeatTimeout)`, `Write` (an `io.Writer` for the engine
  output) and `Watch(ctx, cancel)`. Its cancel causes are `ErrAnalyticsWidgetNotActive` and
  `ErrAnalyticsWidgetHeartbeatMissing`.
- Widget config (`widget_config.go`):
  - `ReadWidgetNameLiteral(source)` finds the `GetInfo` `name` as a Lua string literal, quotes included, with a regex.
    It never runs the Lua code.
  - `UserWidgetNameLiterals(widgetsDir)` reads the `.lua` files directly in the folder and one subfolder deep.
  - `WidgetConfig(nameLiterals)` builds the `order` list file. Every widget gets order 12345.
- Platform files: `exitedBySegfault` (`segfault_other.go`, `segfault_windows.go`, always false on Windows) and
  `terminate` (`terminate_other.go` sends SIGTERM, `terminate_windows.go` kills the process).
- Subdirectory: [widget](./widget/README.md), the embedded analytics widget, its name, format version and log lines.

## Invariants

- A `Player` is not safe for concurrent use, because `Run` keeps the write dir of the running playback. Use one per
  goroutine (`player.go:Player`). `Inventory` is not safe for concurrent use either. `AssetManager` is: it guards the
  inventory with `inventoryMutex` and holds `downloadMutex` for a whole download, so at most one download runs at a
  time. It checks the inventory again after taking the lock.
- `Prepare` ensures the engine before the map and the game, because those are downloaded with the `pr-downloader` of
  the replay's engine (`Player.Prepare`).
- The data dir is never the engine's write dir. The engine runs with the following settings (`runSpringHeadless`):
  - `--isolation`.
  - `--write-dir` set to a fresh `os.MkdirTemp("", "bar-replay-analytics-*")`.
  - `--config` set to the write dir's own `springsettings.cfg`, with `HostPortDefault = 0`, plus
    `WorkerThreadCount` when it is greater than 0.
  - `SPRING_DATADIR` set to the data dir.
  - The working directory is the write dir.
- An events file is copied next to the replay only if `events.ValidateEventsFile` accepts it, so an incomplete file
  never replaces the analysis of a whole game (`Player.Run`).
- An engine error fails the playback, with one exception: `spring-headless` older than 2025.06.04 that ended by
  SIGSEGV, on Linux, without the watchdog or the caller stopping it, and with a valid events file
  (`isRmlUiShutdownCrash`).
- No fixed time limit applies to a playback. The `Watchdog` cancels it if `widget.ActiveLogLine` does not come within
  `WidgetStartTimeout`, or if no further `ActiveLogLine`/`HeartbeatLogLine` comes within `WidgetHeartbeatTimeout`.
- `BatchPlayer` selects replays in file path order, before anything is downloaded. It reads only the
  header and the start script (`utils.ReadReplayInfo`). It skips replays that `Filter` does not match and replays
  whose events file is current. It stops after `MaxReplays` replays were handed to a `Player`, so replays that fail
  while playing count, but ones that `utils.ReadReplayInfo` cannot read do not. A failed replay does not stop the
  batch. `Prepare` has a 20-minute timeout per replay (`prepareReplay`).
- The widget config's order list has the data dir's user widgets plus `widget.Name`. BAR before commit `50fbf4d02f`
  enables only the user widgets in that list (`WidgetConfig`).

## Side Effects

- Next to each replay it writes or truncates `<replay name>.log` (`utils.DemoLogFilePath`), and it copies
  `<replay name>_events.json` there (`utils.DemoEventsFilePath`).
- It creates a temporary write dir per playback and removes it afterwards. Into it go the data dir's
  `cache/ArchiveCache*.lua` (copied), `springsettings.cfg`, the embedded widget folder and the widget handler config.
- It starts the processes `spring-headless` and the engine's `pr-downloader`. `pr-downloader` gets
  `PRD_HTTP_SEARCH_URL=https://files-cdn.beyondallreason.dev/find`,
  `PRD_RAPID_REPO_MASTER=https://repos-cdn.beyondallreason.dev/repos.gz` and `PRD_RAPID_USE_STREAMER=false`.
- Network: engine archives are downloaded with an HTTP GET (`DownloadFile`), and maps and rapid game packages with
  `pr-downloader`. All of them land in the data dir. An engine is unpacked into its engine folder, and its `.7z` is
  removed.
- It reads the data dir's engines, maps, games and `LuaUI/Widgets/*.lua` and `LuaUI/Widgets/*/*.lua`
  (`Inventory.Refresh`,
  `UserWidgetNameLiterals`).
- It logs to `Config.Logger`:
  - `Running replays concurrently`, `Starting replay`, `Finished replay`, `Skipping replay`,
    `Maximum number of replays is reached` and `Finished all replays` with the totals (info);
  - `Checking the events file of a known engine crash on exit` (warning);
  - `Reading replay failed`, `Preparing replay failed` and `Replay failed` (error);
  - `Downloading engine`, `Downloading map` and `Downloading game`.

## Verification

- Run: `go test ./internal/replay/player/...`
