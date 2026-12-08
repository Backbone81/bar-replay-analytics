# utils

## Overview

Shared helpers of the CLI: locating the BAR data dir and the well-known paths in it, listing installed engines, maps
and games, resolving and filtering replays, reading a replay's summary (via `../demo/README.md` and
`../tdf/README.md`), atomic file writes, safe 7z extraction, embedded-template writing and available memory.

## Interface

- Data dir: `BarDataDir()`, `IsBarDataDir(dir)`, `BarDataDirCandidates(goos, homeDir)` [bar_data_dir.go].
- Paths in a data dir [well_known_paths.go]: `DemosDir`, `EngineDir`, `EngineVersionDir`, `PrDownloaderFilePath`,
  `SpringHeadlessFilePath`, `MapsDir`, `RapidDir`, `PackagesDir`, `WidgetsDir`, `AnalyticsWidgetDir`,
  `AnalyticsWidgetEventsDir`, `WidgetHandlerConfigFilePath` (`LuaUI/Config/BYAR.lua`), `LauncherLogsDir`, `CacheDir`,
  `SpringsettingsCfgFilePath`; next to a replay: `DemoEventsFilePath` (`_events.json`), `DemoReportFilePath`
  (`_report.json`), `DemoLogFilePath` (`.log`).
- Assets [assets.go]: `ValidateEngineVersion`, `EngineVersions(dataDir)`, `Maps(dataDir)`, `MapArchivePath(dataDir, mapName)`,
  `Games(dataDir)`,
  `NormalizeMapName`.
- Replays: `ResolveReplayPaths(dataDir, paths)` [replays.go]; `ReplayInfo`, `ReadReplayInfo(filePath)`,
  `GetPlayerNames(game *tdf.Section)` [replay_info.go]; `Filter{MapNames, PlayerNames}` with `Matches`
  [filter.go].
- Files [files.go]: `FileExists`, `DirExists`, `ExecutableExists`, `WriteFile`, `WriteFileFrom`, `CopyFile`;
  `RelativePath(basePath, targetPath)` [relative_path.go].
- `Extract7z(ctx, archiveFilePath, destinationDir)` [extract_7z.go].
- `WriteTemplate(log, fsys, dir)` [write_template.go].
- `MemoryAvailable() int` [memory_linux.go, memory_windows.go].

## Invariants

- An engine version must match `^\d{4}\.\d{2}\.\d{2}$` (it is untrusted replay data that ends up in paths and URLs)
  [assets.go:ValidateEngineVersion]; `EngineVersions` counts an engine only with both `spring-headless` and
  `pr-downloader` [assets.go:EngineVersions].
- A data dir is one holding `launcher-logs/` [bar_data_dir.go:IsBarDataDir]; candidates are only defined for `linux`
  and `windows` [bar_data_dir.go:BarDataDirCandidates]. Linux: Flatpak, the AppImage's `<documents dir>/Beyond All
  Reason` and `$XDG_STATE_HOME/Beyond All Reason`, and the AUR package's `$XDG_DATA_HOME/BeyondAllReason`. Windows:
  `%LOCALAPPDATA%\Programs\Beyond-All-Reason\data`, and no candidate at all when `LOCALAPPDATA` is unset.
- Missing `engine/`, `maps/`, `rapid/` or `packages/` folders yield empty results, not errors [assets.go].
- `Games` lists only rapid versions whose `<md5>.sdp` package is in `packages/` [assets.go:gamesFromVersions].
- Relative replay paths resolve against `<dataDir>/demos`; a folder stands for the `.sdfz` files directly in it;
  results are sorted and deduplicated [replays.go].
- `ReadReplayInfo` reads only header and setup script and fails without a positive stream size or game time,
  without `game\gametype` / `game\mapname`, or when a player's `spectator` value is neither `0` nor `1`
  [replay_info.go:ReadReplayInfo, GetPlayerNames]. Spectators are not player names; an AI without a `name` is named
  by its `shortname` [replay_info.go:GetPlayerNames].
- `Filter`: empty fields match everything; map names match by case-insensitive substring, player names by
  case-insensitive equality [filter.go].
- `WriteFile`/`WriteFileFrom`/`CopyFile` write a `.part-*` temp file and rename it, so the target is never incomplete
  [files.go:WriteFileFrom].
- `Extract7z` rejects entries leaving the destination and anything but folders and regular files, and replaces the
  destination only once everything is unpacked [extract_7z.go].
- `WriteTemplate` never overwrites: it stops at the first existing file with an error wrapping `fs.ErrExist`
  [files.go:CreateFile].
- `CreateFile` never overwrites (exclusive create, an error wrapping `fs.ErrExist`) and removes the partial file if
  writing fails. Unlike `WriteFile` it is not atomic: a reader can see the file while it is written [files.go].
- `RelativePath` returns the target unchanged if it lies outside the base [relative_path.go:RelativePath].
- `MemoryAvailable` returns 0 when it cannot read the value [memory_linux.go, memory_windows.go].

## Side Effects

- Reads the file system (data dir listings, `versions.gz`, `$XDG_CONFIG_HOME/user-dirs.dirs`, `/proc/meminfo`) and
  environment variables (`LOCALAPPDATA`, `XDG_STATE_HOME`, `XDG_DATA_HOME`, `XDG_CONFIG_HOME`) [bar_data_dir.go,
  assets.go, memory_linux.go].
- Writes files and folders: atomic writes and copies [files.go], unpacking into and replacing `destinationDir`
  [extract_7z.go], creating template files and folders [write_template.go]. `Creating file` is logged before each
  file is written, so the existing file that stops it is logged too.
- Calls `GlobalMemoryStatusEx` in `kernel32.dll` on Windows [memory_windows.go].

## Verification

- Run: `go test ./internal/utils/...` (from the repository root)
