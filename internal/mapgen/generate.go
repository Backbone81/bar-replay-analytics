package mapgen

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"image"
	"image/color"
	"image/draw"

	"github.com/backbone81/bar-replay-analytics/internal/smf"
)

// flatColour is the colour of the whole ground until the texture is generated.
var flatColour = color.RGBA{R: 86, G: 120, B: 52, A: 255}

// Generate returns the name and the .sdz archive of the map of p. Returns an error if p is not valid.
//
// shortcut: a flat map of one colour at half the maximum height with no metal and no attempt loop, until the
// stages of the design replace each part.
func Generate(params Params) (string, []byte, error) {
	if err := params.Validate(); err != nil {
		return "", nil, err
	}
	const attempt = 0
	name := params.Name()
	width, height := squares(params)

	heights := make([]float64, (width+1)*(height+1))
	for i := range heights {
		heights[i] = params.MaxHeight / 2
	}
	tile := smf.EncodeDXT1Mips(uniformImage(smf.TileSize, flatColour))
	minimap := smf.EncodeDXT1Mips(uniformImage(smf.MinimapWidth, flatColour))

	var smfBytes bytes.Buffer
	err := smf.WriteSMF(&smfBytes, smf.Map{
		Width:     width,
		Height:    height,
		MinHeight: float32(params.MinHeight),
		MaxHeight: float32(params.MaxHeight),
		ID:        mapID(name),
		Heights:   heights,
		TypeMap:   make([]byte, width/2*height/2),
		MetalMap:  make([]byte, width/2*height/2),
		TileFile:  name + ".smt",
		TileCount: 1,
		TileIndex: make([]int32, width/4*height/4),
		Minimap:   minimap,
	})
	if err != nil {
		return "", nil, err
	}
	var smtBytes bytes.Buffer
	if err := smf.WriteSMT(&smtBytes, tile); err != nil {
		return "", nil, err
	}
	mapinfo, err := MapInfo(params, attempt, startPositions(params))
	if err != nil {
		return "", nil, err
	}
	archive, err := Archive(name, mapinfo, smfBytes.Bytes(), smtBytes.Bytes())
	if err != nil {
		return "", nil, err
	}
	return name, archive, nil
}

// mapID returns the map id of the SMF header: the first 4 bytes of the SHA-256 of name.
func mapID(name string) int32 {
	hash := sha256.Sum256([]byte(name))
	return int32(binary.LittleEndian.Uint32(hash[:])) //nolint:gosec // Any 32 bits will do.
}

// uniformImage returns a square image of width pixels in colour.
func uniformImage(width int, colour color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, width))
	draw.Draw(img, img.Bounds(), image.NewUniform(colour), image.Point{}, draw.Src)
	return img
}
