# events

## Overview

Reads the events file `<replay name>_events.json` that the analytics widget writes while a replay plays back headless
(widget template under `internal/replay/player/widget/template/`). The file is one JSON object: `formatVersion`, the
`events` in frame order (each a `frame` plus one key named after its widget call-in or `Spring` function), then what is written once at the
end: `game`, `sides`, `teams`, `teamStats`, `unitDefs`, `weaponDefs` and `end`. The package documentation is in
`doc.go`.

## Interface

- `Read(reader io.Reader) (*File, error)` / `ReadFile(filePath string)` [file.go]: parse and `File.Validate`.
- `ReadFormatVersion(reader)` / `ReadFormatVersionFile(filePath)` [file.go]: parse only `FormatVersion` and `End`.
- `ValidateEventsFile(filePath string) error` [file.go]: error if missing, incomplete, or older than
  `widget.FormatVersion` (`internal/replay/player/widget`).
- `File` [file.go:File] with `Validate` and `ValidateEnd`.
- `Event` [event.go:Event] (one pointer per type: `UnitCreated`, `UnitFinished`, `UnitDestroyed`, `UnitGiven`,
  `UnitIdle`, `UnitCommand`, `UnitCmdDone`, `TeamDied`, `GameOver`, `TeamResources`), `Event.Validate`,
  `Event.UnitDefIDs`.
- Event payloads: `UnitCreated`, `UnitFinished`, `UnitDestroyed`, `UnitGiven` [unit.go]; `UnitIdle`, `UnitCommand`,
  `UnitCmdDone` [command.go]; `TeamDied` [team_died.go]; `GameOver` [game_over.go]; `TeamResources` (level and
  storage of metal and energy, read right after each statistics entry of the team; the storage still counts a dead
  unit until the engine deletes it) [team_resources.go].
- Once-written data: `Game` (with `MetalSpots` and `GeoSpots`, BAR's own spots from `WG.resource_spot_finder` as
  `Position`s [common.go], empty when BAR had none) and `Game.AverageWindOrFallback` [game.go], `Side` [side.go], `Team` [team.go],
  `TeamStats` [team_stats.go], `UnitDef` (with `MetalStorage`, `EnergyStorage`, `SightDistance`,
  `AirSightDistance`, `RadarDistance`, `SonarDistance`, `RadarDistanceJam`, `Speed`, `Health` and `Weapons`) and
  `UnitWeapon` (`WeaponDef`, `OnlyTargets`: the category names the weapon may aim at, empty for unrestricted)
  [unit_def.go], `WeaponDef` (with `Range`) [weapon_def.go].
- `End`, `EndReason` with `EndReasonGameOver`, `EndReasonStalled`, `EndReasonNeverStarted`, `EndReasonShutdown`,
  `EndReasonSpeedNotRaised` [end.go].
- Constants: `GameSpeed` (30) [common.go], `EnvDamageReclaimed` (-12), `EnvDamageKilledByLua` (-21) [unit.go],
  `MaxExplosionDelayFrames` (128) [weapon_def.go].

## Invariants

- Only `End.Reason == EndReasonGameOver` is accepted; a file without `End` is incomplete [file.go:ValidateEnd].
- `File.Validate` also requires a positive map size, at most one event type per event, non-decreasing frames, an end
  frame not before the last event, and every unit def referred to by an event or a team's `StartUnit` present in
  `UnitDefs`, and every unit def weapon's `WeaponDef` present in `WeaponDefs` [file.go:Validate,
  file.go:validateUnitWeapons, event.go:Validate, event.go:UnitDefIDs].
- A build command has `CmdID < 0`; its built unit def is `-CmdID` [event.go:withBuild, command.go:UnitCommand].
- Unknown event types and fields are ignored, so newer widget files still read [doc.go; event.go:Event].
- A field the widget may omit is a pointer when its zero value is valid (e.g. `BuilderID`, `AttackerID`,
  `StartUnit`) [doc.go; unit.go; team.go].
- An events file whose `FormatVersion` is below `widget.FormatVersion` is outdated [file.go:ValidateEventsFile].
- Every `UnitDestroyed` of a team from its `TeamDied` frame on is BAR's removal, not a combat loss
  [team_died.go:TeamDied].
- Command events cover commanders, constructors and factories only [command.go].

## Side Effects

- `ReadFile`, `ReadFormatVersionFile` and `ValidateEventsFile` open and read the named file; nothing is written
  [file.go].

## Verification

- Run: `go test ./internal/events/...` (from the repository root)
