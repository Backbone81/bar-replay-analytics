# BAR Replay Analytics

Analyze your [Beyond All Reason](https://www.beyondallreason.info/) games from their replays, and let an AI agent
coach you.

`bar-replay-analytics` plays a replay back at maximum speed in the background and turns it into a report: your
economy minute by minute, what you kept in storage, metal extractors, army and economy value over time, idle
constructors and factories, what you killed and lost, your build order, side by side with your opponent's. It also
downloads the replays of the best players from the leaderboards, so you can compare your games with theirs.

The report is written for an AI agent (Claude Code, Codex, …) to read and coach you from. The tool ships the
instructions for that agent.

## Quick start

**1. Install the tool.** Download the file for your system from the
[latest release](https://github.com/backbone81/bar-replay-analytics/releases/latest):

| System | File |
| --- | --- |
| Windows | `bar-replay-analytics_<version>_windows_amd64.exe` |
| Linux | `bar-replay-analytics_<version>_linux_amd64` |

It is a single program with nothing else to install. Rename it to `bar-replay-analytics` (`bar-replay-analytics.exe`
on Windows) and put it into a folder on your `PATH`, or run it from where it is. On Linux, make it executable first
(`chmod +x bar-replay-analytics`). The release's `checksums.txt` lists the SHA-256 of every file.

If you have [Go](https://go.dev/dl/), you can build and install it instead:

```sh
go install github.com/backbone81/bar-replay-analytics/cmd/bar-replay-analytics@latest
```

It lands in `go/bin/` in your home folder. Add that folder to your `PATH` if `bar-replay-analytics` is not found.

**2. Check that it finds BAR.** The tool works in your BAR data folder, which holds `demos/`, where BAR saves every
game you play. It looks for it where the BAR installers put it:

| Install | BAR data folder |
| --- | --- |
| Windows | `%LOCALAPPDATA%\Programs\Beyond-All-Reason\data` |
| Linux, AppImage | `~/.local/state/Beyond All Reason` (`$XDG_STATE_HOME/Beyond All Reason`) |
| Linux, Flatpak | `~/.var/app/info.beyondallreason.bar/data` |
| Linux, AUR package (Arch Linux, CachyOS) | `~/.local/share/BeyondAllReason` (`$XDG_DATA_HOME/BeyondAllReason`) |

It uses the first of these that holds BAR. If BAR is somewhere else, the commands say so; then pass the folder with
`--bar-data-dir "<BAR data>"` to every command. Do the same if you have several BAR installs and want another one
than the first.

**3. Get coached.** Make a folder for your coaching, set it up for the agent and start your AI agent there:

```sh
bar-replay-analytics init
```

This writes the agent's instructions (`AGENTS.md`), templates of the player profile and training log it keeps, and a
`work/` folder. It never overwrites a file: existing ones are reported as an error.

Ask the agent to analyze your last game. It asks you a few questions about yourself first, then plays your replays
back, reads their reports and keeps a training log, so later games are compared with earlier ones. Playing back a
one-hour game takes about one and a half minutes; the first playback also downloads the engine, game version and map the replay needs, as the BAR lobby does.

## Usage

A replay is the name of a file in `demos/` or a path to one. `replay play`, `replay report` and `replay aggregate` also
take folders, such as `leaderboard` for `demos/leaderboard/`: every `.sdfz` file directly in it. Every command
explains its options with `--help`.

```sh
# Analyze replays
bar-replay-analytics replay play <replay>...         # play back, several at a time: <replay>_events.json
bar-replay-analytics replay report <replay>...       # the reports (need the playback): <replay>_report.json
bar-replay-analytics replay aggregate <replay>...    # statistics of the winners of many reports: aggregate.json
bar-replay-analytics replay map <replay> ...         # a picture of the map: <replay>_map_*.png
bar-replay-analytics replay script <replay>          # map, players, AIs and game options, no playback needed
bar-replay-analytics replay inspect <replay>         # everything the replay file holds

# Leaderboards and replays of strong players
bar-replay-analytics replay download-top [--game-type duel] [--top 10] [--days 7] [--map "<mapname>"] [--dry-run]

# Set up the current folder for an AI coach
bar-replay-analytics init

# Install the analytics widget into LuaUI/Widgets/bar-replay-analytics/ (not needed for replay play)
bar-replay-analytics install-widget
```

Good to know:

- **Playback needs about 5 GB of memory per replay.** `replay play` plays several replays at once, as many as your
  CPU and memory allow; `--parallel` sets the number.
- **Results go next to the replay:** `<replay>_events.json` and `<replay>.log` (the engine's output) from the
  playback, `<replay>_report.json` from the report. BAR's replay browser lists only the `.sdfz` files, so it does not
  show them.
- **Playback leaves your BAR install alone.** It adds only what it downloads (engines, game versions, maps), like the
  lobby, and its results next to the replays. Its analytics widget is built in and runs only in the playback. Your
  settings, widgets and `infolog.txt` stay untouched.
- **Only new or outdated replays are played back.** `replay play` skips a replay whose events file is complete and
  of the analytics widget's current format version (`formatVersion` in the file), so `replay play leaderboard` after
  a download plays only the new games, and after an update of the tool the ones its widget would log differently.
  To play a replay again, delete its `<replay>_events.json`. Each report records its own `formatVersion` and the
  `eventsFormatVersion` it was made from; `replay report` likewise skips a replay whose report has the current
  versions of both (delete the report to make it again).
- **Games that crashed or did not end** (length 0:00 in the lobby) are skipped: their replay can run for hours.
- **Replays on engines before 2025.06.04 play back too,** although their headless engine crashes on exit (on Linux a
  SIGSEGV in its RmlUi shutdown, fixed in engine commit `fa34eeb176`). `replay play` logs a warning and keeps the
  events file if the replay was played to its end; any other engine error still fails the playback. On Windows such
  a crash still fails it.
- **Downloaded replays go to `demos/leaderboard/`**, so they don't crowd the replay list in the BAR lobby. Running
  `download-top` again fetches only what is new; `--dry-run` logs the missing games of the players of the active
  season's leaderboard without downloading them. `--game-type` is `duel`, `small-team`, `large-team` or `ffa`;
  `--map` takes the exact mapname from `replay script`, version included, and can be repeated.
- **`replay aggregate` compares you with strong players.** It reads the reports of many replays, such as
  `replay aggregate leaderboard` after `download-top`, `replay play` and `replay report` there, and writes
  `aggregate.json` (`--output` for another file): per map and faction, the winners' economy per interval as
  percentiles, their opening build orders and when they first finished each unit. Only 1v1 games between two humans
  with standard economy settings count, and of those only the winner. `init` ships such statistics for the duel
  leaderboard as `duel-aggregates.json`.

## Development

Needs Go and Docker (for the linter).

```sh
make build   # tidy, format, vet, lint, then build ./bar-replay-analytics
make test    # the same checks, then all tests
make fuzz    # run the fuzz tests until they stop finding new inputs (see scripts/fuzz.sh)
```

Two tests make sure the format versions are increased when the output changes:

- **Events:** `internal/replay/player/widget` holds a hash of the widget's `.lua` files. When the widget
  changes, it fails and prints the new hash: if the events it writes change, increase `FORMAT_VERSION` in
  `dbg_replay_analytics.lua` (the only definition; Go reads it from there), then set the new hash.
- **Report:** `internal/report/testdata/report*.json` are the reports of a test game. When a report changes, the test
  fails: if that is intended, increase `report.FormatVersion` and update the files with
  `go test ./internal/report -update`.

The template of the coaching agent's workspace that `init` writes is `internal/coaching/template/`, built into
the binary.

## Code map

`cmd/bar-replay-analytics` is the only binary; it parses the command line (Cobra) and hands the work to the
packages in `internal/`. A replay goes through these steps: `replay play` plays it back in `spring-headless` with
the embedded analytics widget and copies the widget's events file next to the replay, `replay report` builds the
report from the replay, its start script and the events file, and `replay aggregate` combines many reports.
`replay download-top` fetches leaderboard replays from the BAR web services, and `init` writes the embedded
coaching workspace.

### Subdirectories & System Boundaries

- cmd: [./cmd/README.md](./cmd/README.md) - the `bar-replay-analytics` main package and its command tree.
- internal: [./internal/README.md](./internal/README.md) - replay and events parsing, playback, report, aggregate,
  BAR web services client, coaching template, shared helpers.
- scripts: [./scripts/README.md](./scripts/README.md) - developer scripts: `fuzz.sh` (`make fuzz`),
  `release-notes.sh` (`make release-notes`), `anonymize_testdata.py` (test data of `internal/barlive`).

### Global Invariants

- Two format versions guard outdated output: the widget's `FORMAT_VERSION` in
  `internal/replay/player/widget/template/dbg_replay_analytics.lua` (read by `widget.FormatVersion`, checked by
  `events.ValidateEventsFile`) and `report.FormatVersion`. `replay play` and `replay report` skip a replay whose
  output is current, `report.WriteReport` refuses an outdated events file, and `aggregate.ReadReport` skips outdated
  reports. Tests fail as a reminder when the widget's `.lua` files or the golden reports change.
- The BAR data dir is never the engine's write dir: every playback gets a temporary write dir and its own
  `springsettings.cfg` (`internal/replay/player`).
- Replays, events files and web service responses are untrusted: they are parsed and validated, never executed;
  demo file names and engine versions are checked before they are used in paths (`barlive.ValidateDemoFileName`,
  `utils.ValidateEngineVersion`), and 7z extraction rejects path escapes (`utils.Extract7z`).
- Files are written through a temporary `.part-*` file and a rename (`utils.WriteFile`, `utils.WriteFileFrom`);
  `init`, `install-widget` and demo downloads never overwrite an existing file.
- The embedded folders `internal/coaching/template/` and `internal/replay/player/widget/template/` ship every file in
  them (`//go:embed all:template`). A change to what the tool does or writes also updates
  `internal/coaching/template/AGENTS.md`.

### Global Side Effects

- BAR data dir: engines, maps and games are downloaded into it (BAR CDN, GitHub releases as a fallback for engines,
  `pr-downloader` for games); `<replay>_events.json`, `<replay>.log` and `<replay>_report.json` are written next to the
  replays; `download-top` writes `.sdfz` files and `index.json` into `demos/leaderboard/`; `install-widget` writes
  into `LuaUI/Widgets/`.
- Processes: `spring-headless` and `pr-downloader`, several in parallel.
- Network: Teiserver (`server4.beyondallreason.info`), bar-db (`api.bar-rts.com`) and the replay storage, through
  `internal/barlive` with a shared rate limit.
- Current folder: `init` writes the coaching workspace, `replay aggregate` writes `aggregate.json` (`--output`).

### System Verification

- Run: `go test ./...` (or `make test`, which first tidies, formats, vets and lints).
