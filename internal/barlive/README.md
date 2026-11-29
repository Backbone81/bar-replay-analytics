# barlive

## Overview

Package `barlive` is a client for the web services behind BAR Live Services (https://bar-rts.com):

- Teiserver's leaderboards (`server4.beyondallreason.info`)
- bar-db's replay database (`api.bar-rts.com`)
- the replay storage, an OpenStack Swift container on OVH, with files under `demos/<fileName>`

None of these services is documented. The package's behavior was taken from their source code (`teiserver/`, `bar-db/`
and `bar-live-services/` in the workspace) and checked against real responses in `testdata/`. Its callers are
`internal/replay/downloader` and the `replay download-top` command.

## Interface

- `Client`: `NewClient(log *slog.Logger, options ...Option) *Client`; safe for concurrent use [client.go:Client]
- `Config` (`Transport`, `TeiserverURL`, `ReplayAPIURL`, `StorageURL`, `MaxRequestRate`) and `DefaultConfig`
  [config.go]
- `Option` and the options `WithTransport`, `WithTeiserverURL`, `WithReplayAPIURL`, `WithStorageURL`,
  `WithMaxRequestRate` [option.go]
- Leaderboards (Teiserver) [leaderboard.go]:
  - `(*Client).LeaderboardSeasons(ctx)` calls `GET /teiserver/api/public/leaderboard`
  - `(*Client).Leaderboards(ctx, season)` calls `GET /teiserver/api/public/leaderboard/<season>`
  - `(*Client).LeaderboardSeason(ctx, season)`: season 0 means the active one, which is the last listed
  - `(*Client).Leaderboard(ctx, season, gameType)`
  - `FindLeaderboard(leaderboards, gameType)`
  - Types: `LeaderboardSeason`, `Leaderboard`, `LeaderboardPlayer`
- Replay search (bar-db) [replays.go]:
  - `(*Client).Replays(ctx, ReplaysQuery) (*ReplaysPage, error)` calls `GET /replays`
  - `ReplaysQuery`, with `Values() url.Values`
  - `DateRange`, `DurationRange`, `TrueSkillRange`
  - `ReplaysPage`, `ReplaySummary` (with `Duration()`)
  - `MaxReplaysLimit = 100`
- One replay (bar-db) [replay.go]:
  - `(*Client).Replay(ctx, id) (*Replay, error)` calls `GET /replays/<id>`
  - Types: `Replay` (with `Duration()`), `Map`, `AllyTeam`, `StartBox`, `Player`, `AI`, `Spectator`, `Color`,
    `Position`, `Awards`, `Award`
  - `ReplayPreset` with `ReplayPresetDuel`, `ReplayPresetTeam`, `ReplayPresetFFA`
- Storage [download.go]:
  - `(*Client).DownloadDemo(ctx, demoFileName) (io.ReadCloser, error)` calls `GET <StorageURL>/demos/<fileName>`,
    with the file name path-escaped
  - `(*Client).DownloadDemoIntoDir(ctx, *Replay, dir) (string, error)`
  - `ValidateDemoFileName(name) error`
- Game types [game_type.go]:
  - `GameType` with `GameTypeDuel`, `GameTypeSmallTeam`, `GameTypeLargeTeam`, `GameTypeFFA`
  - `SmallTeamMaxSize = 5`
  - `(GameType).ReplayPreset()`, `(GameType).Matches(*ReplaySummary)`
- Subpackage: [barlivetest](./barlivetest/README.md) provides a local fake of the three services for tests.

## Invariants

- Requests to Teiserver and bar-db share one rate limiter: `MaxRequestRate` requests per second, burst 1, default 5,
  where 0 means no limit. Storage downloads are not rate limited [client.go:NewClient, getJSON; config.go:Config].
- The client sets no timeout. Callers bound requests with a context deadline [client.go:Client].
- JSON calls send `Accept: application/json` and fail on any status but 200. Their errors start with
  `GET <url>:` [client.go:doGetJSON, getJSON].
- Demo file names must match `^[a-zA-Z0-9._ '-]+$` and must not be `.` or `..`. Both download functions check this
  before they use the name in a URL or path [download.go:demoFileNamePattern, ValidateDemoFileName].
- `DownloadDemo` fails on 404 (`demo file not found on remote server`) and on any status but 200 before it returns
  a body. Its errors also start with `GET <url>:`. The caller must close the body [download.go:downloadDemo].
- `DownloadDemoIntoDir` never overwrites: if a file of that name already exists, it returns an error matching
  `fs.ErrExist`. It writes through `utils.WriteFileFrom`, so `dir` never holds a partial file under the name. It then
  checks that the demo header's game ID equals `Replay.ID`; on a mismatch or a non-demo file, it removes the file
  [download.go:DownloadDemoIntoDir, checkNotExist, checkDemoGameID].
- Validation [replays.go:Replays, leaderboard.go]:
  - `Replays` rejects `Limit` outside 0..100 and `Page` < 0
  - `Leaderboards` rejects `season` <= 0
  - `LeaderboardSeason` rejects `season` < 0, and fails when Teiserver lists no seasons or not the requested one
  - `Leaderboard` fails when the season has no leaderboard for the game type
  - `Replay` rejects an empty ID
- `ReplaysQuery.Values` [replays.go:Values]:
  - repeats the key for each list item and sends each range as two values
  - sends `Date` as `[From, To+1 day)`, so the last day counts, and a zero `To` means the day `From`
  - sends `DurationRange` as `durationRangeMins`, in minutes
- `GameType.Matches` rejects any allyteam with an AI and doesn't count empty allyteams. Duel means 2 allyteams of 1
  player each. Small Team means 2 allyteams with the largest of 2 to 5 players. Large Team means the largest has more
  than 5 players. FFA means more than 2 allyteams of 1 player each [game_type.go:Matches].

## Side Effects

- Network: HTTP GET to Teiserver, bar-db and the OVH storage (default URLs in `DefaultConfig`) [config.go:DefaultConfig].
- Disk: `DownloadDemoIntoDir` creates `<dir>/<Replay.FileName>` with mode 0644, and removes it again if the game ID
  check fails [download.go:downloadDemoIntoFile, DownloadDemoIntoDir].
- Logging: one `Debug` line `HTTP GET` per request, with its URL, to the given `slog.Logger` [client.go:doGetJSON,
  download.go:downloadDemo].

## Verification

- Run: `go test ./internal/barlive/...`
