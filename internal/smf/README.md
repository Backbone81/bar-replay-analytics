# smf

## Overview

Reads the minimap of a map from its map archive for `replay map` (`../../cmd/bar-replay-analytics/cmd/replay_map.go`).
Map archives are untrusted input: nothing is unpacked to disk and nothing in them runs.

## Interface

- `ReadMinimap(archivePath) (*image.RGBA, Info, error)` [archive.go]: opens a `.sd7` (`github.com/bodgit/sevenzip`) or
  `.sdz` (`archive/zip`) archive by its extension, finds its only regular `*.smf` entry (case ignored, any folder),
  and decodes the first level of its DXT1 minimap into a 1024×1024 image. It goes through the entries one at a time and
  opens only the `.smf` one, so the archive is streamed.
- `Info{Entry, MapX, MapY}` [archive.go]: the `.smf` entry's name and the map size in heightmap squares (8 elmos
  each); the caller checks it against the replay's map size.
- `ReadSMF(r, size)` [smf.go]: the same from a stream of `size` bytes; the fuzz target `FuzzReadSMF`.
- `MinimapWidth` (1024) [smf.go].

## SMF header

Little-endian, 80 bytes, `SMFHeader` in `RecoilEngine/rts/Map/SMF/SMFFormat.h`: magic `"spring map file\0"` (0),
`version` (16, must be 1), `mapx` (24), `mapy` (28), `squareSize` (32, must be 8), `minimapPtr` (64). The minimap at
`minimapPtr` is 1024×1024 DXT1 (524288 bytes) followed by mipmaps, which are not read [dxt1.go].

## Invariants

- No or several regular `.smf` entries, an entry above 1 GiB (`maxSMFSize`), a wrong magic, version or square size,
  a map size that is not positive, or a minimap outside the entry fail, naming archive and entry.
- `ReadSMF` never reads more than `size` bytes of its reader (`io.LimitReader`); it skips to the minimap by reading,
  since archive entries can't seek.

## Known gap

A map that replaces its minimap in `mapinfo.lua` (`smf.minimapTex`) shows the minimap stored in the `.smf` file:
reading `mapinfo.lua` would need Lua.
