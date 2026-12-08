# mapgen

## Overview

Generates a random, symmetric 1v1 map for BAR from a seed and parameters, as a `.sdz` map archive, for the hidden and
experimental `mapgen` command (`../../cmd/bar-replay-analytics/cmd/mapgen.go`). The design is
`docs/designs/mapgen.md` in the workspace above this repo; it is built in stages. Stage 1 (now): the writers and a
flat map of one colour at half the maximum height, no metal, the two starts of the design's Decisions table.

## Interface

- `Params` with `Validate()`, `Name()` (`mapgen-<Version>-<seed>-<hash>`) and `Description(attempt)`;
  `ParseSize("10x12")`; `Version`, `MinSize`, `MaxSize`, `MaxWater`, `Symmetries`, `Erosions` [params.go]
- `Generate(p) (name, archive, error)` [generate.go]
- `MapInfo(p, attempt, starts)`, `LuaString`, `MaxMetal`, `ExtractorRadius` [mapinfo.go, mapinfo.lua.tmpl]
- `Archive(name, mapinfo, smf, smt)` [archive.go]
- `Point` [placement.go]

## Pipeline

Validate, then (later stages) terrain, placement, metal map and self-check per attempt; then texture and minimap,
SMF, SMT, `mapinfo.lua` and the archive: `mapinfo.lua`, `maps/<name>.smf`, `maps/<name>.smt`, in that order, deflated,
all modified at the time of writing. Only the uncompressed entries repeat for the same seed, not the archive
bytes.

## Invariants

- The map name's hash covers every parameter but the seed and the attempt; `parameterLines` is the one place their
  text is written, for both the hash and the description [params.go].
- Every validation error starts with the flag's name (`--size:` …) [params.go:Validate].
- Determinism: every random draw comes from a generator seeded with the seed (and later the attempt); no map
  iteration where order matters, no parallel sums. A change that alters the output for an existing seed raises
  `Version`.
- Licence: no code from BAR or the engine is copied or ported here; format facts are looked up and stated in prose.
- Imports only `internal/smf`, `internal/utils` and the standard library.

## Verification

- Run: `go test ./internal/mapgen/...` (from the repository root)
