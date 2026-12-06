package mapimage

import "image"

// Picture is what Draw draws. Positions are in elmos. A nil Grid or a nil list means its layer is off; an empty
// non-nil list means the layer is on with nothing to draw, which Legend tells apart.
type Picture struct {
	// Minimap is the map's minimap, square; Draw stretches it to the map's shape.
	Minimap image.Image

	// MapSizeX and MapSizeZ are the map's size in elmos.
	MapSizeX, MapSizeZ int

	// Title provides the lines above the legend in the title strip.
	Title []string

	// Grid is the report's map grid.
	Grid *Grid

	// Spawns provides the start positions.
	Spawns []Spawn

	// MetalSpots provides the mex spots, GeoSpots the geothermal vents.
	MetalSpots, GeoSpots []Point

	// Marks provides the points the coach marks.
	Marks []Mark

	// Losses provides where the player's units died, Kills where the units the player killed died.
	Losses, Kills []Dot
}

// Grid is the map grid: the elmo at which each column and row starts, with the end of the map last, and the column
// names.
type Grid struct {
	ColumnEdges, RowEdges []int
	ColumnNames           []string
}

// Point is a position.
type Point struct {
	X, Z int
}

// Spawn is a start position of a player of team Team, labelled Label.
type Spawn struct {
	X, Z  int
	Label string
	Team  int
}

// Mark is a point the coach marks, labelled Label.
type Mark struct {
	X, Z  int
	Label string
}

// Dot is a unit which died at X, Z, worth Metal.
type Dot struct {
	X, Z  int
	Metal float64
}
