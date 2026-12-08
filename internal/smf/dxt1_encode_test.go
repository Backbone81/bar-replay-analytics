package smf_test

import (
	"image"
	"image/color"
	"math/rand/v2"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/backbone81/bar-replay-analytics/internal/smf"
)

var _ = Describe("EncodeDXT1", func() {
	It("encodes a single colour as that colour rounded to RGB565", func() {
		img := newImage(4, func(int, int) color.RGBA { return color.RGBA{R: 100, G: 150, B: 200, A: 255} })

		decoded := smf.DecodeDXT1(smf.EncodeDXT1(img), 4, 4)

		Expect(decoded.RGBAAt(3, 3)).To(Equal(rounded565(color.RGBA{R: 100, G: 150, B: 200, A: 255})))
	})

	DescribeTable("encodes a block of two colours as those colours rounded to RGB565",
		func(a color.RGBA, b color.RGBA) {
			img := newImage(4, func(x int, y int) color.RGBA {
				if (x+y)%3 == 0 {
					return a
				}
				return b
			})

			decoded := smf.DecodeDXT1(smf.EncodeDXT1(img), 4, 4)

			Expect(decoded.RGBAAt(0, 0)).To(Equal(rounded565(a)))
			Expect(decoded.RGBAAt(1, 0)).To(Equal(rounded565(b)))
		},
		Entry("correlated", color.RGBA{R: 10, G: 20, B: 30, A: 255}, color.RGBA{R: 200, G: 210, B: 220, A: 255}),
		Entry("anti-correlated, red and green", color.RGBA{R: 255, A: 255}, color.RGBA{G: 255, A: 255}),
	)

	It("encodes a block and its mirror image to the same end colours", func() {
		rng := rand.New(rand.NewPCG(1, 2))
		img := newImage(4, func(int, int) color.RGBA { return randomColour(rng) })
		mirrored := newImage(4, func(x int, y int) color.RGBA { return img.RGBAAt(3-x, y) })

		Expect(smf.EncodeDXT1(mirrored)[:4]).To(Equal(smf.EncodeDXT1(img)[:4]))
	})

	It("encodes noise with a small error", func() {
		rng := rand.New(rand.NewPCG(3, 4))
		base := randomColour(rng)
		img := newImage(64, func(int, int) color.RGBA {
			return color.RGBA{
				R: base.R/2 + uint8(rng.IntN(64)), G: base.G/2 + uint8(rng.IntN(64)),
				B: base.B/2 + uint8(rng.IntN(64)), A: 255,
			}
		})

		decoded := smf.DecodeDXT1(smf.EncodeDXT1(img), 64, 64)

		var sum int
		for y := range 64 {
			for x := range 64 {
				a, b := img.RGBAAt(x, y), decoded.RGBAAt(x, y)
				sum += absDiff(a.R, b.R) + absDiff(a.G, b.G) + absDiff(a.B, b.B)
			}
		}
		Expect(float64(sum) / (64 * 64 * 3)).To(BeNumerically("<", 12))
	})

	DescribeTable("encodes the mip chain",
		func(width int, size int) {
			img := newImage(width, func(int, int) color.RGBA { return color.RGBA{R: 1, A: 255} })

			Expect(smf.EncodeDXT1Mips(img)).To(HaveLen(size))
		},
		Entry("of a tile", 32, smf.TileBytes),
		Entry("of the minimap", 1024, 699048),
	)
})

// newImage returns a width × width image with the colour of each pixel.
func newImage(width int, colour func(x int, y int) color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, width))
	for y := range width {
		for x := range width {
			img.SetRGBA(x, y, colour(x, y))
		}
	}
	return img
}

// rounded565 returns c rounded to RGB565 and widened back to 8 bits, as a decoder shows it.
func rounded565(c color.RGBA) color.RGBA {
	r, g, b := (int(c.R)*31+127)/255, (int(c.G)*63+127)/255, (int(c.B)*31+127)/255
	return color.RGBA{R: uint8(r<<3 | r>>2), G: uint8(g<<2 | g>>4), B: uint8(b<<3 | b>>2), A: 255}
}

// randomColour returns an opaque random colour.
func randomColour(rng *rand.Rand) color.RGBA {
	return color.RGBA{R: uint8(rng.IntN(256)), G: uint8(rng.IntN(256)), B: uint8(rng.IntN(256)), A: 255}
}

// absDiff returns |a − b|.
func absDiff(a uint8, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}
