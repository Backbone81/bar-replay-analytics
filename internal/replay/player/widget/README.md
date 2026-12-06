# widget

## Overview

Package `widget` embeds the folder of the analytics widget ("Replay Analytics"), the BAR user widget that logs a
headless replay playback to an events file. The folder is `template/` (`dbg_replay_analytics.lua`, a README for the
end user, the GPL `LICENSE` and the dot files `.stylua.toml` and `.gitattributes`). The package also exports the
widget's name, its file name, its events format version and the log lines that the playback watchdog looks for.

`template/` is shipped. It is embedded into the binary and written out as it is: by the player into each playback's
write dir, and by the `install-widget` command into a data dir's `LuaUI/Widgets/`. Every file added there is shipped
too, so this contract lives here and not in `template/`.

## Interface

- `Template fs.FS` (`embed.go:Template`): the files of `template/`, dot files included (`//go:embed all:template`).
- `FileName = "dbg_replay_analytics.lua"` (`version.go:FileName`): the widget's file in `Template`.
- `Name = "Replay Analytics"` (`version.go:Name`): the `name` in the widget's `GetInfo`. BAR's widget handler enables
  the widget by this name. It must match `template/dbg_replay_analytics.lua` `widget:GetInfo`.
- `FormatVersion int` (`version.go:FormatVersion`): the `local FORMAT_VERSION = <n>` the widget sets. It is read from
  the embedded file when the package loads. The widget writes it into each events file as `"formatVersion"`. An
  events file with a lower version is outdated.
- `ActiveLogLine = "Replay Analytics: active"` (`log_lines.go:ActiveLogLine`): the widget logs this line once logging
  has started (`widget:Initialize`).
- `HeartbeatLogLine = "Replay Analytics: alive"` (`log_lines.go:HeartbeatLogLine`): the prefix of the line the widget
  logs every `HEARTBEAT_SECONDS` (60 s) of wall time, followed by `(frame N)` (`logHeartbeat`).
- The widget itself, `template/dbg_replay_analytics.lua`, works like this:
  - It is active only when `Spring.IsReplay()` is true and the engine is headless (`isHeadless`). Engines before
    2026.06.03 cannot tell, so it assumes headless there. In any other case it logs a message and removes itself.
    It also removes itself after logging `Replay Analytics: cannot write <path>` when it cannot open the events file.
  - It writes `events/<replay name>_events.json` into its own folder: `{"formatVersion", "events":[...], "game",
    "sides", "teams", "teamStats", "unitDefs", "weaponDefs", "end":{"frame","reason"}}`. The events are
    `unitCreated`, `unitFinished`, `unitDestroyed`, `unitGiven`, `unitIdle`, `unitCommand`, `unitCmdDone`,
    `teamDied`, `gameOver` and `teamResources`; `internal/events` reads and validates them. `game` also holds `metalSpots` and `geoSpots`,
    `{"x","z"}` of BAR's own spots (`WG.resource_spot_finder`'s `metalSpotsList`, `geoSpotsList`, rounded to whole
    elmos, `getSpots`), left out when BAR has none to give. `teamResources` is
    `Spring.GetTeamResources` of a team (level and storage of metal and energy), read in `GameFrame` at the first frame
    and whenever the team's statistics count (`Spring.GetTeamStatsHistory(teamID)`) grew, i.e. right after each new
    statistics entry (`readTeamResources`). Unit defs also carry storage, sight, radar, sonar and jammer ranges, speed,
    health and their `weapons` (weapon def and `onlyTargets` category names, `[]` for unrestricted,
    `getOnlyTargets`); weapon defs carry `range`. `unitIdle`, `unitCommand` and
    `unitCmdDone` are logged only for commanders, constructors and factories (`isCommandLogged`,
    `logIdleIfNoOrders`). A `unitCommand` is held back and written at the next frame, with
    the unit's `commandCount` then (`writePendingCommands`).
  - Before frame 1 it sends `specfullview 1`, `setmaxspeed 1000` and `setspeed 1000`. After that it sends
    `skip f99999999`. It quits with `quitforce` at game over (`gameover`), when the game frame stalls for 20 s
    (`stalled`), when the game does not start within 300 s (`never started`), or when the speed is still 1 after 30 s
    (`speed not raised`). Then it logs `Replay Analytics: done (<reason>)`. When the widget is shut down otherwise
    (`widget:Shutdown`), it closes the events file with the reason `shutdown` and sends no `quitforce`.

## Invariants

- The widget must set `local FORMAT_VERSION = <number>` exactly once. Otherwise `readFormatVersion` panics when the
  package loads (`version.go:formatVersionPattern`), and every test of an importing package fails.
- Raise `FORMAT_VERSION` whenever the events the widget writes change: an event, field or value is added, removed or
  computed differently. `BatchPlayer` plays a replay again when its events file has a lower version, and also
  when the file is missing, incomplete or cannot be read (`IsEventsFileCurrent`, `events.ValidateEventsFile`).
  `version_test.go:expectedLuaFilesHash` (a SHA-256 over the template's `.lua` files, line endings normalized) fails
  on any change to the `.lua` files, as a reminder. Update the hash after checking whether the version needs a raise.
- Keep the widget's `Spring.Echo` texts `"Replay Analytics: active"` and `"Replay Analytics: alive (...)"` exactly as
  `ActiveLogLine` and `HeartbeatLogLine` give them. Otherwise the player's watchdog stops every playback.
- The `"end"` object is written whenever logging stops (`closeEventsFile`). A file without it is incomplete. Its
  `reason` is `gameover` only if the game ended.
- The widget is unsynced and gives no orders, so it cannot desync a replay.
- The widget is GPL-2.0-or-later (`embed.go` package doc), and `LICENSE` ships with it.

## Side Effects

- The Go package has no side effects at run time. It only reads the embedded `Template` when it loads
  (`readFormatVersion`).
- The widget, when the engine runs it, does the following:
  - It creates `events/` in its folder and writes the events file there (`Spring.CreateDir`, `io.open`).
  - It logs to the engine's output (`Spring.Echo`).
  - It sends the engine commands `specfullview`, `setmaxspeed`, `setspeed`, `skip` and `quitforce`.

## Verification

- Run: `go test ./internal/replay/player/widget/...`
