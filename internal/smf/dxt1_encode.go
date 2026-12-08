package smf

import (
	"encoding/binary"
	"image"
	"image/color"
	"math"
)

// powerIterations is the number of power iterations that find a block's main colour direction.
const powerIterations = 8

// EncodeDXT1 encodes img, whose sides are multiples of 4, as DXT1 (BC1): blocks of 4×4 pixels, row by row, each
// 8 bytes. The alpha channel is ignored. The ends of each block are found by range fit (see encodeBlock), so the result
// depends only on the colours of a block, never on where in the block they are.
func EncodeDXT1(img *image.RGBA) []byte {
	bounds := img.Bounds()
	data := make([]byte, 0, bounds.Dx()*bounds.Dy()/2)
	var block [16]color.RGBA
	for by := bounds.Min.Y; by < bounds.Max.Y; by += 4 {
		for bx := bounds.Min.X; bx < bounds.Max.X; bx += 4 {
			for i := range block {
				block[i] = img.RGBAAt(bx+i%4, by+i/4)
			}
			data = encodeBlock(data, &block)
		}
	}
	return data
}

// EncodeDXT1Mips encodes img, a square whose side is a power of two of at least 4, and each level halved from it down
// to 4×4, one after the other: 680 bytes for a 32×32 tile, 699048 for the 1024×1024 minimap. Each level's pixel is the
// mean of 2×2 pixels of the level above, rounded half up.
func EncodeDXT1Mips(img *image.RGBA) []byte {
	data := EncodeDXT1(img)
	for img.Bounds().Dx() > 4 {
		img = halve(img)
		data = append(data, EncodeDXT1(img)...)
	}
	return data
}

// halve returns img at half its width and height.
func halve(img *image.RGBA) *image.RGBA {
	bounds := img.Bounds()
	half := image.NewRGBA(image.Rect(0, 0, bounds.Dx()/2, bounds.Dy()/2))
	for y := range half.Rect.Dy() {
		for x := range half.Rect.Dx() {
			sx, sy := bounds.Min.X+2*x, bounds.Min.Y+2*y
			a, b := img.RGBAAt(sx, sy), img.RGBAAt(sx+1, sy)
			c, d := img.RGBAAt(sx, sy+1), img.RGBAAt(sx+1, sy+1)
			half.SetRGBA(x, y, color.RGBA{
				R: mean4(a.R, b.R, c.R, d.R),
				G: mean4(a.G, b.G, c.G, d.G),
				B: mean4(a.B, b.B, c.B, d.B),
				A: mean4(a.A, b.A, c.A, d.A),
			})
		}
	}
	return half
}

// mean4 returns the mean of four bytes, rounded half up.
func mean4(a uint8, b uint8, c uint8, d uint8) uint8 {
	return uint8((int(a) + int(b) + int(c) + int(d) + 2) / 4) //nolint:gosec // The mean of four uint8.
}

// encodeBlock appends the 8 bytes of block to data. The main direction of the block's colours is the principal axis of
// their covariance; the ends are the pixels with the lowest and highest projection on it, ties broken by colour value.
// The ends are rounded to RGB565 and ordered so the first is greater (4-colour mode); each pixel takes the nearest
// entry of the palette DecodeDXT1 builds, the lower index on ties.
func encodeBlock(data []byte, block *[16]color.RGBA) []byte {
	axis := mainAxis(block)
	lowest, highest := block[0], block[0]
	lowP, highP := project(block[0], axis), project(block[0], axis)
	for _, pixel := range block[1:] {
		p := project(pixel, axis)
		if p < lowP || p == lowP && colourValue(pixel) < colourValue(lowest) {
			lowest, lowP = pixel, p
		}
		if p > highP || p == highP && colourValue(pixel) > colourValue(highest) {
			highest, highP = pixel, p
		}
	}

	c0, c1 := toRGB565(highest), toRGB565(lowest)
	if c0 < c1 {
		c0, c1 = c1, c0
	}
	data = binary.LittleEndian.AppendUint16(data, c0)
	data = binary.LittleEndian.AppendUint16(data, c1)
	if c0 == c1 {
		return binary.LittleEndian.AppendUint32(data, 0)
	}

	palette := [4]color.RGBA{rgb565(c0), rgb565(c1)}
	palette[2] = mix(palette[0], palette[1], 2, 1)
	palette[3] = mix(palette[0], palette[1], 1, 2)
	var indices uint32
	for i, pixel := range block {
		best, bestDistance := 0, distance(pixel, palette[0])
		for j := 1; j < len(palette); j++ {
			if d := distance(pixel, palette[j]); d < bestDistance {
				best, bestDistance = j, d
			}
		}
		indices |= uint32(best) << (2 * i)
	}
	return binary.LittleEndian.AppendUint32(data, indices)
}

// mainAxis returns the principal axis of the colour covariance of block, or zero if the block has one colour. The
// covariance is summed in integers, so it does not depend on the order of the pixels.
func mainAxis(block *[16]color.RGBA) [3]float64 {
	var sum [3]int
	var sumProducts [3][3]int
	for _, pixel := range block {
		c := channels(pixel)
		for i := range 3 {
			sum[i] += c[i]
			for j := range 3 {
				sumProducts[i][j] += c[i] * c[j]
			}
		}
	}
	// 256 times the covariance, exact in integers.
	var covariance [3][3]float64
	start := 0
	for i := range 3 {
		for j := range 3 {
			covariance[i][j] = float64(len(block)*sumProducts[i][j] - sum[i]*sum[j])
		}
		if covariance[i][i] > covariance[start][start] {
			start = i
		}
	}
	axis := covariance[start]
	if axis == [3]float64{} {
		return axis
	}
	for range powerIterations {
		var next [3]float64
		for i := range 3 {
			next[i] = covariance[i][0]*axis[0] + covariance[i][1]*axis[1] + covariance[i][2]*axis[2]
		}
		largest := math.Max(math.Abs(next[0]), math.Max(math.Abs(next[1]), math.Abs(next[2])))
		for i := range 3 {
			axis[i] = next[i] / largest
		}
	}
	return axis
}

// channels returns the red, green and blue of c.
func channels(c color.RGBA) [3]int {
	return [3]int{int(c.R), int(c.G), int(c.B)}
}

// project returns the projection of c on axis.
func project(c color.RGBA, axis [3]float64) float64 {
	return float64(c.R)*axis[0] + float64(c.G)*axis[1] + float64(c.B)*axis[2]
}

// colourValue returns red, green and blue of c as one number, for breaking ties.
func colourValue(c color.RGBA) int {
	return int(c.R)<<16 | int(c.G)<<8 | int(c.B)
}

// toRGB565 returns c rounded to the nearest RGB565 value.
func toRGB565(c color.RGBA) uint16 {
	r := (int(c.R)*31 + 127) / 255
	g := (int(c.G)*63 + 127) / 255
	b := (int(c.B)*31 + 127) / 255
	return uint16(r<<11 | g<<5 | b) //nolint:gosec // 5, 6 and 5 bits.
}

// distance returns the squared RGB distance of a and b.
func distance(a color.RGBA, b color.RGBA) int {
	dr, dg, db := int(a.R)-int(b.R), int(a.G)-int(b.G), int(a.B)-int(b.B)
	return dr*dr + dg*dg + db*db
}
