package mapgen

import "github.com/backbone81/bar-replay-analytics/internal/smf"

// elmosPerMapUnit is the side of a BAR map unit in elmos.
const elmosPerMapUnit = 512

// Point is a position on the map in elmos: X from left to right, Z from top to bottom.
type Point struct {
	X, Z float64
}

// startPositions returns the start of each player: on the middle line at a fifth of the map from either side,
// left and right (mirror-x, and point on a map at least as wide as high) or top and bottom.
func startPositions(p Params) [2]Point {
	x, z := float64(p.Width*elmosPerMapUnit), float64(p.Height*elmosPerMapUnit)
	if p.Symmetry == "mirror-y" || p.Symmetry == "point" && x < z {
		return [2]Point{
			{X: x / 2, Z: 0.2 * z},
			{X: x / 2, Z: 0.8 * z},
		}
	}
	return [2]Point{
		{X: 0.2 * x, Z: z / 2},
		{X: 0.8 * x, Z: z / 2},
	}
}

// squares returns the map size of p in heightmap squares.
func squares(p Params) (int, int) {
	return p.Width * elmosPerMapUnit / smf.SquareSize, p.Height * elmosPerMapUnit / smf.SquareSize
}
