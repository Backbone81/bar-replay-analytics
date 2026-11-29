# replay

## Overview

`internal/replay` groups the packages that get BAR replays and play them back. `downloader` fetches the top players'
replays from the BAR web services into a folder, and `index` remembers which file there holds which replay. `player`
plays replays back in `spring-headless` with the embedded analytics widget (`player/widget`). It writes
`<replay name>_events.json` and `<replay name>.log` next to each replay. The folder has no Go files of its own.
Reading a replay's header and start script (`ReadReplayInfo`, `ReplayInfo`) is done in `internal/utils`, and the
events file format check (`ValidateEventsFile`) in `internal/events`.

## Subdirectories & Boundaries

- downloader: [./downloader/README.md](./downloader/README.md) - fetches the replays of the top N leaderboard players
  of a game type from the last N days into `demos/leaderboard`, through `barlive.Client` (teiserver, bar-db, replay
  storage). It reconciles the folder with an `index.ReplayIndex`, and has a dry run mode.
- index: [./index/README.md](./index/README.md) - `ReplayIndex`, a JSON map from replay ID to demo file name, with
  `Open`, `Save`, `Add`, `Remove` and `Get`. It does not check the disk.
- player: [./player/README.md](./player/README.md) - `Player`, `BatchPlayer`, `AssetManager`, `Inventory`,
  `Watchdog` and the widget config.
  - Each playback gets its own temporary write dir with `--isolation`, and the data dir is used read-only apart from
    downloads.
  - Downloads are serialized.
  - Replays whose events file is current are skipped.
  - The watchdog checks the widget's heartbeat.
- player/widget: [./player/widget/README.md](./player/widget/README.md) - the embedded analytics widget folder
  (`Template`), its `Name`, `FileName` and `FormatVersion`, and the log lines `ActiveLogLine` and `HeartbeatLogLine`
  that the player's watchdog looks for.
