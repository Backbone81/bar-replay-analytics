# internal

## Overview

The packages behind the `bar-replay-analytics` commands (`../cmd/bar-replay-analytics/cmd/`). Go's `internal/`
rule keeps them private to this module. The data flows like this: `demo` and `tdf` read a replay file and its start
script. `replay/player` plays the replay back with the embedded analytics widget (`replay/player/widget`), and
`events` validates the events file the widget writes. `report` combines the replay, its start script and the events
file into `<replay>_report.json`. `smf` reads a map's minimap from its archive, and `mapimage` draws it with the
report's grid, spawns, spots and kills and losses for `replay map`. `aggregate` turns many reports into statistics of strong players. `barlive` and
`replay/downloader` fetch the replays of top players, and `coaching` embeds the coaching agent's workspace that
`init` writes. `utils` and `logger` are shared by all of them. `mapgen` (hidden, experimental) generates a random
map and writes it with the writer half of `smf`.

## Subdirectories & Boundaries

- aggregate: [./aggregate/README.md](./aggregate/README.md) - statistics of the winners of standard 1v1 games
  between humans, grouped by map and faction: economy percentiles, build order trees for each builder, milestones.
  Reads reports only; no network, no writes.
- barlive: [./barlive/README.md](./barlive/README.md) - HTTP client for Teiserver leaderboards, the bar-db replay
  API and the replay storage, with a shared rate limit and downloads that check the game ID and never overwrite.
  - barlive/barlivetest: [./barlive/barlivetest/README.md](./barlive/barlivetest/README.md) - fake BAR web
    services on a local `httptest` server, for tests.
- coaching: [./coaching/README.md](./coaching/README.md) - embeds `template/` (`AGENTS.md`, player and training log
  templates, `duel-aggregates.json`), which `init` writes into the current folder.
- demo: [./demo/README.md](./demo/README.md) - reads and validates `.sdfz` replays: header, start script, winners,
  player and team statistics.
- events: [./events/README.md](./events/README.md) - reads and validates the analytics widget's
  `<replay>_events.json`, checked against the widget's `FormatVersion`.
- mapgen: [./mapgen/README.md](./mapgen/README.md) - hidden and experimental: generates a random symmetric 1v1 map
  from a seed as a `.sdz` archive. Imports only `smf`, `utils` and the standard library.
- mapimage: [./mapimage/README.md](./mapimage/README.md) - draws a map picture (minimap, grid, spawns, spots,
  marks, heat maps of kills and losses) from plain data in elmos, and its legend.
- logger: [./logger/README.md](./logger/README.md) - compact `log/slog` handler for console output.
- replay: [./replay/README.md](./replay/README.md) - playback (`player`, `player/widget`), leaderboard replay
  downloads (`downloader`) and their index (`index`).
- report: [./report/README.md](./report/README.md) - builds the coaching report from a replay, its start script
  and its events file. `FormatVersion` must be raised when the output changes.
- smf: [./smf/README.md](./smf/README.md) - reads the minimap of a map archive (`.sd7`, `.sdz`) from its `.smf`
  file, without unpacking or running anything; untrusted input. Also writes SMF and SMT files and encodes DXT1 for
  `mapgen`; the writer never reads archives.
- tdf: [./tdf/README.md](./tdf/README.md) - parses TDF start scripts like the engine's `parse_tdf.lua`.
- utils: [./utils/README.md](./utils/README.md) - BAR data dir discovery and well-known paths, installed assets,
  replay resolution and filters, writes through a temporary file and a rename, safe 7z extraction, template
  writing, available memory.
