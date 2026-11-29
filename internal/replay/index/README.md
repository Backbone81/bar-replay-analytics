# index

## Overview

Package `index` keeps a JSON file that records which demo file in a folder holds which replay, by bar-db replay ID. A
tool that fetches replays into the folder (the [downloader](../downloader/README.md)) can then tell which replays it
already has without reading every demo file. It also does not have to ask bar-db for their file names: a bar-db
search returns no file names, only `Client.Replay` does.

## Interface

- `ReplayIndex` (`replay_index.go`): an in-memory map from replay ID to file name, together with the path of its
  index file.
- `Open(filePath string) (*ReplayIndex, error)`: reads the index file. If the file is missing or empty, it starts an
  empty index. It returns any other read error and any JSON error. The file is a flat JSON object,
  `{"<replay ID>": "<file name>"}`.
- `(*ReplayIndex).Save() error`: writes the map as indented JSON. It creates the parent folder first.
- `(*ReplayIndex).Add(replayId, fileName)`, `Remove(replayId)` and `Get(replayId) (string, bool)`.

## Invariants

- `Open` reads only the index file. It neither lists nor reads the demo files, so the index can be stale. Callers must
  check that the file exists, as the downloader does.
- The file names are stored as given. Validating them before use in a path is the caller's job (the downloader uses
  `barlive.ValidateDemoFileName`).
- A `ReplayIndex` has no locking and is not safe for concurrent use.

## Side Effects

- `Open` reads the index file.
- `Save` creates the parent folder (`0o755`) and writes the file (`0o644`) with `utils.WriteFile`.
- `Add`, `Remove` and `Get` change or read only the in-memory map.

## Verification

- Run: `go test ./internal/replay/index/...`
