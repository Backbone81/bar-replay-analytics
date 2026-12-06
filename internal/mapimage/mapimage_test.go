package mapimage_test

import (
	"image"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/backbone81/bar-replay-analytics/internal/mapimage"
)

var _ = Describe("HeatBuffer", func() {
	// A map of 1024×512 pixels at 1/8 pixels per elmo: 8192×4096 elmos.
	const width, height, scale = 1024, 512, 0.125

	It("keeps the metal of dots inside the map", func() {
		dots := []mapimage.Dot{{X: 800, Z: 800, Metal: 50}, {X: 4000, Z: 2000, Metal: 2000}, {X: 4010, Z: 2005, Metal: 1}}

		Expect(sum(mapimage.HeatBuffer(dots, width, height, scale))).To(BeNumerically("~", 2051, 2051e-6))
	})

	It("keeps the whole metal of a dot on the edge on the map", func() {
		dots := []mapimage.Dot{{X: 0, Z: 0, Metal: 2000}}

		Expect(sum(mapimage.HeatBuffer(dots, width, height, scale))).To(BeNumerically("~", 2000, 2000e-6))
	})

	It("adds nothing for a dot whose centre is off the map", func() {
		dots := []mapimage.Dot{{X: -1, Z: 100, Metal: 2000}, {X: 100, Z: 4096, Metal: 2000}}

		Expect(sum(mapimage.HeatBuffer(dots, width, height, scale))).To(BeZero())
	})

	It("clamps the radius at both ends", func() {
		Expect(mapimage.DotRadius(0)).To(BeNumerically("==", mapimage.DotRadiusMin))
		Expect(mapimage.DotRadius(1e6)).To(BeNumerically("==", mapimage.DotRadiusMax))
		Expect(mapimage.DotRadius(50)).To(BeNumerically("~", 3.54, 0.01))
	})
})

var _ = Describe("HeatOpacity", func() {
	It("is 0 at 0, 1 at the peak and grows in between", func() {
		Expect(mapimage.HeatOpacity(0, 100)).To(BeZero())
		Expect(mapimage.HeatOpacity(100, 100)).To(BeNumerically("~", 1, 1e-12))
		Expect(mapimage.HeatOpacity(10, 100)).To(BeNumerically("<", mapimage.HeatOpacity(20, 100)))
		Expect(mapimage.HeatOpacity(5, 0)).To(BeZero())
	})
})

var _ = Describe("Draw", func() {
	It("draws the map area with its margins and title, the grid lines and the spawns", func() {
		picture := mapimage.Picture{
			Minimap:  image.NewRGBA(image.Rect(0, 0, 1024, 1024)),
			MapSizeX: 10240,
			MapSizeZ: 6144,
			Title:    []string{"Test map, Spieler ä"},
			Grid: &mapimage.Grid{
				ColumnEdges: []int{0, 2048, 4096, 6144, 8192, 10240},
				RowEdges:    []int{0, 2048, 4096, 6144},
				ColumnNames: []string{"A", "B", "C", "D", "E"},
			},
			Spawns: []mapimage.Spawn{{X: 1000, Z: 1000, Label: "Player", Team: 1}},
			Marks:  []mapimage.Mark{{X: 9000, Z: 5000, Label: "base"}},
		}

		img := mapimage.Draw(picture)

		titleLines := 1 + len(mapimage.Legend(picture))
		top := titleLines*13 + 2*4 + 24
		Expect(img.Bounds().Size()).To(Equal(image.Pt(24+1024, top+614)))
		// The column edge at 2048 elmos is at 204.8, drawn at pixel 204 of the map area, inside its row cells.
		Expect(img.RGBAAt(24+204, top+300)).To(Equal(mapimage.DarkColor))
		Expect(img.RGBAAt(24+100, top+100)).To(Equal(mapimage.TeamColors[1]))
	})
})

var _ = Describe("Legend", func() {
	It("counts what each active layer holds, and tells an empty layer from one that is off", func() {
		Expect(mapimage.Legend(mapimage.Picture{
			MapSizeX:   8192,
			MapSizeZ:   8192,
			Spawns:     []mapimage.Spawn{{}, {}},
			MetalSpots: []mapimage.Point{{}, {}, {}},
			GeoSpots:   []mapimage.Point{},
			Losses:     []mapimage.Dot{},
		})).To(Equal([]string{
			"spawns (circles by team): 2",
			"mex spots (grey squares): 3",
			"geo vents (green diamonds): 0",
			"losses (red): no units lost",
			"heat: opacity log(1+v)/log(1+peak) of metal per pixel v, peak 0.0 metal per pixel, own to this picture",
		}))
	})
})

// sum returns the sum of values.
func sum(values []float64) float64 {
	total := 0.0
	for _, v := range values {
		total += v
	}
	return total
}
