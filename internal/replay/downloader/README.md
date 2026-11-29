# downloader

## Overview

Package `downloader` fetches the recent replays of the top players of a BAR leaderboard into a folder (by default
`demos/leaderboard`). It reads the current season and its leaderboard from teiserver, then lists each player's replays
on bar-db (https://api.bar-rts.com), and downloads each replay that is not on disk yet from the replay storage. All
three go through `barlive.Client`. A `index.ReplayIndex` maps replay IDs to file names, so the downloader does not
have to ask bar-db for the file name of a replay it already has.

## Interface

- `Config`, `DefaultConfig`, `Config.Validate` (`config.go`): `Logger`, `Dir` (default `demos/leaderboard`),
  `Players` (default 10), `Days` (default 7), `Maps`, `GameType` (`barlive.GameType`, required), `Client`, `Index` and
  `DryRun`.
- `Option` and `With*` (`option.go`): `WithLogger`, `WithDir`, `WithPlayers`, `WithDays`, `WithMap` (appends, so it
  can repeat), `WithGameType`, `WithClient`, `WithIndex` and `WithDryRun`.
- `Downloader` (`downloader.go`):
  - `New(options...)` creates a `barlive.Client` and opens `<Dir>/index.json` if they are not given.
  - `Run(ctx)` fetches the replays.
  - `Close()` saves the index, except in a dry run.

## Invariants

- `Players` and `Days` must be at least 1. `Logger`, `GameType`, `Client` and `Index` are required (`Config.Validate`).
- `Run` fails if the current season (`LeaderboardSeason(ctx, 0)`) has no game type equal to `Config.GameType`. It also
  fails if the game type has no `ReplayPreset` (`fetchLeaderboard`).
- The replay query asks for the following (`fetchPlayerReplays`):
  - the game type's preset, `EndedNormally=true` and `HasBots=false`;
  - the player's name, `Config.Maps`, and the last `Days` days in UTC;
  - pages of `barlive.MaxReplaysLimit`, until a page is not full.

  Each replay must then also pass `GameType.Matches`.
- An error stops only the current player, unless the context is canceled. The errors of all players are joined and
  returned. Replays more than 12 months old may be listed but not downloadable.
- A demo file name from bar-db is checked with `barlive.ValidateDemoFileName` before it is used in a path.
- The index and the disk are reconciled for each replay (`fetchPlayerReplay`):
  - An index entry whose file is missing is removed.
  - A file on disk without an index entry is added.
  - A downloaded file is added.
- A dry run downloads nothing and does not save the index.

## Side Effects

- Network, through `barlive.Client`:
  - `LeaderboardSeason` and `Leaderboard` on teiserver;
  - `Replays` and `Replay` on bar-db;
  - `DownloadDemoIntoDir` from the replay storage.
- Disk:
  - creates `Config.Dir` (`0o755`);
  - writes the downloaded `.sdfz` files there;
  - `Close` writes `<Dir>/index.json`, unless it is a dry run.
- Logs progress to `Config.Logger`, with the player and their rating, and the ID, date, duration and map of each
  replay.

## Verification

- Run: `go test ./internal/replay/downloader/...`
