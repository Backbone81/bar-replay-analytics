package smf

import (
	"encoding/binary"
	"image"
	"image/color"
)

// decodeDXT1 decodes data, DXT1 (BC1) compressed, into an image of width × height pixels, both multiples of 4: blocks
// of 4×4 pixels, row by row, each 8 bytes. data must hold width*height/2 bytes.
func decodeDXT1(data []byte, width int, height int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	block := 0
	for by := 0; by < height; by += 4 {
		for bx := 0; bx < width; bx += 4 {
			b := data[block*8 : block*8+8]
			block++
			c0 := binary.LittleEndian.Uint16(b[0:])
			c1 := binary.LittleEndian.Uint16(b[2:])
			palette := [4]color.RGBA{rgb565(c0), rgb565(c1)}
			if c0 > c1 {
				palette[2] = mix(palette[0], palette[1], 2, 1)
				palette[3] = mix(palette[0], palette[1], 1, 2)
			} else {
				palette[2] = mix(palette[0], palette[1], 1, 1)
				palette[3] = color.RGBA{} // transparent black
			}
			indices := binary.LittleEndian.Uint32(b[4:])
			for py := range 4 {
				for px := range 4 {
					img.SetRGBA(bx+px, by+py, palette[indices&3])
					indices >>= 2
				}
			}
		}
	}
	return img
}

// rgb565 returns the opaque colour of the 16-bit RGB565 value c, each channel widened to 8 bits.
func rgb565(c uint16) color.RGBA {
	r := uint8(c >> 11 & 0x1f)
	g := uint8(c >> 5 & 0x3f)
	b := uint8(c & 0x1f)
	return color.RGBA{R: r<<3 | r>>2, G: g<<2 | g>>4, B: b<<3 | b>>2, A: 0xff}
}

// mix returns the opaque colour (wa·a + wb·b) / (wa + wb).
func mix(a color.RGBA, b color.RGBA, wa int, wb int) color.RGBA {
	return color.RGBA{
		R: mixChannel(a.R, b.R, wa, wb),
		G: mixChannel(a.G, b.G, wa, wb),
		B: mixChannel(a.B, b.B, wa, wb),
		A: 0xff,
	}
}

// mixChannel returns (wa·a + wb·b) / (wa + wb).
func mixChannel(a uint8, b uint8, wa int, wb int) uint8 {
	return uint8((wa*int(a) + wb*int(b)) / (wa + wb)) //nolint:gosec // A weighted mean of two uint8.
}
