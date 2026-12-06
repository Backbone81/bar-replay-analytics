# mapimage

## Overview

Draws the picture of `replay map` (`../../cmd/bar-replay-analytics/cmd/replay_map.go`) from plain data, all positions
in elmos. It knows nothing of replays, events files or reports.

## Interface

- `Picture` [picture.go]: `Minimap`, `MapSizeX`, `MapSizeZ`, `Title` lines, `Grid` (`ColumnEdges`, `RowEdges` with the
  map's end last, `ColumnNames`), `Spawns` (`X`, `Z`, `Label`, `Team`), `MetalSpots`, `GeoSpots` (`Point`), `Marks`
  (`X`, `Z`, `Label`), `Losses`, `Kills` (`Dot`: `X`, `Z`, `Metal`). A nil `Grid` or list is a layer that is off; an
  empty non-nil list is a layer that is on with nothing in it.
- `Draw(p) *image.RGBA` [draw.go]: a title strip (`Title`, then `Legend`), a margin of 24 px left and top for the
  column letters and row numbers, and the map area, long side 1024 px, the square minimap stretched to the map's shape
  (`golang.org/x/image/draw.ApproxBiLinear`). Order: minimap, heat maps, grid, mex spots, geo vents, spawns, marks,
  title.
- `Legend(p) []string` [legend.go]: one line per active layer: counts, the metal of kills and losses, and the heat
  map's peak. `replay map` prints the same lines.
- Heat map helpers, exported for the tests: `HeatBuffer`, `HeatOpacity`, `DotRadius` and the constants
  `DotRadiusFactor`, `DotRadiusMin`, `DotRadiusMax`; colours `DarkColor`, `TeamColors` [heat.go, draw.go].

## Heat map [heat.go]

Each death is a disc of radius `clamp(0.5·sqrt(metal), 2, 24)` px (`DotRadiusFactor`, `DotRadiusMin`,
`DotRadiusMax`; start values, to be tuned) whose metal is spread evenly over its pixels on the map, so a dot keeps its
whole metal; a dot whose centre is off the map is dropped. Losses and kills have a buffer each, sharing one peak; a
pixel of `v` metal is blended over the minimap with opacity `log(1+v)/log(1+peak)`, red `#e03030` for losses, blue
`#3070e0` for kills.

## Colours and text

Grid lines 1 px `#202020` with a `#e0e0e0` line on each side; mex spots 7 px hollow squares `#c0c0c0`; geo vents 9 px
hollow diamonds `#40d040`; spawns 6 px discs with a dark rim, one of eight colours by `Team mod 8`; marks an 11 px
white cross with a dark outline and the label in a dark box. Text is `basicfont.Face7x13` with a 1 px dark outline;
runes other than printable ASCII are drawn as `?`. Labels are kept inside the picture, overlapping labels are not
moved.
