package mapimage

import "math"

// The radius of a heat map dot in pixels is DotRadiusFactor·sqrt(metal), clamped to DotRadiusMin..DotRadiusMax: a
// 50-metal unit gets about 3.5 px, a 2000-metal one about 22 px.
const (
	DotRadiusFactor = 0.5
	DotRadiusMin    = 2
	DotRadiusMax    = 24
)

// DotRadius returns the radius in pixels of the dot of a unit worth metal.
func DotRadius(metal float64) float64 {
	return min(max(DotRadiusFactor*math.Sqrt(metal), DotRadiusMin), DotRadiusMax)
}

// HeatBuffer returns the metal per pixel of dots on a map of width × height pixels, scale pixels per elmo, row by row.
// Each dot spreads its metal evenly over the pixels within its radius that lie on the map, so its whole metal stays on
// the map. A dot whose centre is off the map adds nothing.
func HeatBuffer(dots []Dot, width int, height int, scale float64) []float64 {
	buffer := make([]float64, width*height)
	var pixels []int
	for _, dot := range dots {
		cx, cz := float64(dot.X)*scale, float64(dot.Z)*scale
		if cx < 0 || cz < 0 || cx >= float64(width) || cz >= float64(height) {
			continue
		}
		r := DotRadius(dot.Metal)
		pixels = pixels[:0]
		for y := max(0, int(cz-r)); y <= min(height-1, int(cz+r)); y++ {
			for x := max(0, int(cx-r)); x <= min(width-1, int(cx+r)); x++ {
				if math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cz) <= r {
					pixels = append(pixels, y*width+x)
				}
			}
		}
		for _, i := range pixels {
			buffer[i] += dot.Metal / float64(len(pixels))
		}
	}
	return buffer
}

// HeatOpacity returns the opacity of a pixel of v metal in a picture whose highest pixel is peak: log(1+v)/log(1+peak),
// 0 for no peak.
func HeatOpacity(v float64, peak float64) float64 {
	if peak <= 0 {
		return 0
	}
	return math.Log1p(v) / math.Log1p(peak)
}

// heat is the heat maps of a picture, of its map area.
type heat struct {
	losses, kills []float64

	// peak is the highest pixel of both.
	peak float64
}

// newHeat returns the heat maps of p on a map area of width × height pixels, scale pixels per elmo.
func newHeat(p Picture, width int, height int, scale float64) heat {
	h := heat{losses: HeatBuffer(p.Losses, width, height, scale), kills: HeatBuffer(p.Kills, width, height, scale)}
	for i := range h.losses {
		h.peak = max(h.peak, h.losses[i], h.kills[i])
	}
	return h
}
