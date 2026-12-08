# smf

## Overview

The engine's map file formats, in two halves that share the format layout [format.go]:

- The reader: reads the minimap of a map from its map archive for `replay map`
  (`../../cmd/bar-replay-analytics/cmd/replay_map.go`). Map archives are untrusted input: nothing is unpacked to disk
  and nothing in them runs.
- The writer: writes the SMF and SMT files of a generated map for `mapgen` (`../mapgen`). It never reads archives,
  and the reader's checks are unchanged by it.

## Interface

Reader:

- `ReadMinimap(archivePath) (*image.RGBA, Info, error)` [archive.go]: opens a `.sd7` (`github.com/bodgit/sevenzip`) or
  `.sdz` (`archive/zip`) archive by its extension, finds its only regular `*.smf` entry (case ignored, any folder),
  and decodes the first level of its DXT1 minimap into a 1024×1024 image. It goes through the entries one at a time and
  opens only the `.smf` one, so the archive is streamed.
- `Info{Entry, MapX, MapY}` [archive.go]: the `.smf` entry's name and the map size in heightmap squares (8 elmos
  each); the caller checks it against the replay's map size.
- `ReadSMF(r, size)` [smf.go]: the same from a stream of `size` bytes; the fuzz target `FuzzReadSMF`.
- `MinimapWidth` (1024) [smf.go].
- `DecodeDXT1(data, width, height)` [dxt1.go]: also used by tests to check the encoder.
- `SquareSize` (8), `TexelsPerSquare` (8), `TileSize` (32), `TileBytes` (680) [format.go].

Writer:

- `EncodeDXT1(img)` and `EncodeDXT1Mips(img)` [dxt1_encode.go]: DXT1 by range fit (ends along the principal axis of
  the block's colour covariance, ties by colour value, so a mirrored block gets the same ends; RGB565 rounded to
  nearest; 4-colour mode; nearest palette entry of `DecodeDXT1`'s palette, lower index on ties). Mip levels are 2×2
  means rounded half up, down to 4×4: 680 bytes for a tile, 699048 for the minimap.
- `Map` and `WriteSMF(w, m)` [smf_write.go]: checks every size first (width and height multiples of 128, every grid's
  length, tile indices below `TileCount`, the minimap's whole mip chain), then writes header, heightmap, type map,
  minimap, metal map, tile section (1 file, its tile count and name, the indices) and an empty feature section; no
  extra headers, so no grass map. Heights are encoded linearly, `MinHeight` to 0 and `MaxHeight` to 65535.
- `WriteSMT(w, tiles)` [smt_write.go]: header (magic, version 1, tile count, tile size 32, compression 1) and the tiles
  as given.

## SMF header

Little-endian, 80 bytes, `SMFHeader` in `RecoilEngine/rts/Map/SMF/SMFFormat.h`: magic `"spring map file\0"` (0),
`version` (16, must be 1), map id (20), `mapx` (24), `mapy` (28), `squareSize` (32, must be 8), texels per square
(36), tile size (40), min and max height (44, 48, floats), then the offsets of heightmap (52), type map (56), tile
section (60), `minimapPtr` (64), metal map (68) and feature section (72), and the extra header count (76). The struct
`header` holds it for both reader and writer [format.go]. The minimap at
`minimapPtr` is 1024×1024 DXT1 (524288 bytes) followed by mipmaps, which are not read [dxt1.go].

## Invariants

- No or several regular `.smf` entries, an entry above 1 GiB (`maxSMFSize`), a wrong magic, version or square size,
  a map size that is not positive, or a minimap outside the entry fail, naming archive and entry.
- `ReadSMF` never reads more than `size` bytes of its reader (`io.LimitReader`); it skips to the minimap by reading,
  since archive entries can't seek.

## Known gap

A map that replaces its minimap in `mapinfo.lua` (`smf.minimapTex`) shows the minimap stored in the `.smf` file:
reading `mapinfo.lua` would need Lua.
