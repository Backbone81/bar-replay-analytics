# demo

## Overview

Reads BAR demo files (`.sdfz`, "replays" in the UI) as the Recoil engine writes them
(`rts/System/LoadSave/DemoRecorder.cpp`). A demo file is gzip-compressed; decompressed it holds, in this order, the
`DemoFileHeader`, the setup script, the demo stream (skipped, never kept), the winning allyteams, the player statistics
and the team statistics (Gaia excluded). The package documentation is in `doc.go`.

## Interface

- `Read(reader io.Reader, until ReadUntil) (*Demo, error)` [demo.go:Read]: decompresses, parses and validates a demo up
  to `until`.
- `ReadFile(filePath string, until ReadUntil) (*Demo, error)` [demo.go:ReadFile]: `Read` on a file.
- `ReadUncompressed(reader io.Reader, until ReadUntil) (*Demo, error)` [demo.go:ReadUncompressed]: `Read` for an
  already decompressed stream.
- `ReadUntil` with `ReadUntilEnd`, `ReadUntilHeader`, `ReadUntilSetupScript` [demo.go:ReadUntil].
- `Demo` [demo.go:Demo]: `FileHeader`, `SetupScript`, `WinningAllyTeams`, `PlayerStats`, `PlayerStatsByteSwapped`,
  `TeamStats`; `Demo.MarshalJSON` writes `WinningAllyTeams` as numbers, not base64.
- `DemoFileHeader` [demo_file_header.go:DemoFileHeader], `ReadDemoFileHeader`, and the helpers `MagicAsString`,
  `VersionStringAsString`, `GameIDAsString` (lowercase hex, bar-db's replay name), `GameTimeAsDuration`, `MarshalJSON`.
- `PlayerStatistics` / `ReadPlayerStatistics` [player_statistics.go], embedding `TeamControllerStatistics` /
  `ReadTeamControllerStatistics` [team_controller_statistics.go].
- `TeamStatistics` / `ReadTeamStatistics` [team_statistics.go]: one cumulative entry of a team's history.
- Constants and variables [common.go]: `ByteOrder` (little-endian), `MaxPlayers` (251), `MaxTeams` (255),
  `MaxSectionSize` (1 GiB, variable), `DemofileMagic`, `DemofileVersion` (5), `PlayerStatsByteOrderFixedVersion`
  (2026.09.01).

## Invariants

- Read validates every field of the sections it reads and rejects the whole file on the first invalid one
  [doc.go; demo_file_header.go:validate; team_statistics.go:validate; player_statistics.go:validate].
- Every section size is checked against `MaxSectionSize` before reading or skipping it, and a buffer grows only with
  the bytes actually read [demo.go:readSection, demo.go:skipSection].
- `ReadUntilEnd` rejects bytes after the team statistics and so makes gzip verify its checksum [demo.go:expectEnd].
  A partial read does not notice damage after the sections it reads [demo.go:ReadUntil].
- `DemoStreamSize == 0` (engine crashed while recording) returns only header and setup script; the statistics fields
  stay nil [demo.go:ReadUncompressed].
- `HeaderSize` may exceed `sizeof(DemoFileHeader)`: the extra bytes a newer engine appends are skipped
  [demo.go:readFileHeader].
- The setup script must hold no NUL byte and be valid UTF-8 [demo.go:readSetupScript].
- Team statistics follow the writer (`CDemoRecorder::WriteTeamStats`): `numTeams` uint32 counts, then each history;
  frames must not go backwards [demo.go:readTeamStatistics].
- For engines before `PlayerStatsByteOrderFixedVersion`, player statistics failing little-endian validation are read
  again big-endian and `PlayerStatsByteSwapped` is set [demo.go:readPlayerStatistics, engine_version.go:versionBefore].
- `WinningAllyTeams` are unchecked (may repeat or be Gaia's) [demo.go:Demo].
- `PlayerStatistics.MousePixels` is not validated (can be negative from an engine overflow)
  [player_statistics.go:PlayerStatistics].

## Side Effects

- `ReadFile` opens and reads the named file; nothing else touches the disk or network [demo.go:ReadFile].

## Verification

- Run: `go test ./internal/demo/...` (from the repository root)
