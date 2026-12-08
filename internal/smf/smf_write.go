package smf

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
)

// mapSizeStep is the step of a map's width and height in squares: the engine needs multiples of 128.
const mapSizeStep = 128

// Map is what WriteSMF writes. Sizes are in heightmap squares, heights in elmos, all grids in row order.
type Map struct {
	// Width and Height are the map size in squares, multiples of 128.
	Width, Height int

	// MinHeight and MaxHeight are the heights that the heightmap values 0 and 65535 stand for.
	MinHeight, MaxHeight float32

	// ID is the map id of the header; the engine does not use it.
	ID int32

	// Heights provides the (Width+1) × (Height+1) vertex heights.
	Heights []float64

	// TypeMap and MetalMap provide Width/2 × Height/2 bytes each.
	TypeMap, MetalMap []byte

	// TileFile is the name of the SMT file, which the engine looks up under maps/ in the archive, and TileCount the
	// number of tiles in it.
	TileFile  string
	TileCount int

	// TileIndex provides Width/4 × Height/4 tile numbers, each below TileCount: one per 32×32 texels.
	TileIndex []int32

	// Minimap is the 1024×1024 minimap with all its DXT1 levels (EncodeDXT1Mips), 699048 bytes.
	Minimap []byte
}

// WriteSMF writes m as an SMF file to w: header, heightmap, type map, minimap, metal map, tile section and an empty
// feature section, with no extra headers (so no grass map). Returns an error, before writing anything, if a size or
// length of m is wrong or a tile index is not below TileCount.
func WriteSMF(w io.Writer, m Map) error {
	if err := m.validate(); err != nil {
		return err
	}

	heightmapSize := 2 * len(m.Heights)
	tilesSize := 3*4 + len(m.TileFile) + 1 + 4*len(m.TileIndex)
	h := header{
		Version:         1,
		MapID:           m.ID,
		MapX:            int32(m.Width),  //nolint:gosec // Checked by validate.
		MapY:            int32(m.Height), //nolint:gosec // Checked by validate.
		SquareSize:      SquareSize,
		TexelsPerSquare: TexelsPerSquare,
		TileSize:        TileSize,
		MinHeight:       m.MinHeight,
		MaxHeight:       m.MaxHeight,
		HeightmapPtr:    headerSize,
	}
	copy(h.Magic[:], smfMagic)
	h.TypeMapPtr = h.HeightmapPtr + int32(heightmapSize) //nolint:gosec // Checked by validate.
	h.MinimapPtr = h.TypeMapPtr + int32(len(m.TypeMap))  //nolint:gosec // Checked by validate.
	h.MetalMapPtr = h.MinimapPtr + int32(len(m.Minimap)) //nolint:gosec // Checked by validate.
	h.TilesPtr = h.MetalMapPtr + int32(len(m.MetalMap))  //nolint:gosec // Checked by validate.
	h.FeaturePtr = h.TilesPtr + int32(tilesSize)         //nolint:gosec // Checked by validate.

	heights := make([]uint16, len(m.Heights))
	scale := 65535 / (float64(m.MaxHeight) - float64(m.MinHeight))
	for i, height := range m.Heights {
		v := math.Round((height - float64(m.MinHeight)) * scale)
		heights[i] = uint16(min(max(v, 0), 65535))
	}

	tileHeader := []int32{1, int32(m.TileCount), int32(m.TileCount)} //nolint:gosec // Checked by validate.
	for _, section := range []any{
		h, heights, m.TypeMap, m.Minimap, m.MetalMap,
		tileHeader, append([]byte(m.TileFile), 0), m.TileIndex,
		[]int32{0, 0},
	} {
		if err := binary.Write(w, binary.LittleEndian, section); err != nil {
			return err
		}
	}
	return nil
}

// validate checks the sizes and lengths of m, so that every offset fits into an int32.
func (m Map) validate() error {
	if m.Width <= 0 || m.Height <= 0 || m.Width%mapSizeStep != 0 || m.Height%mapSizeStep != 0 ||
		m.Width > 64*mapSizeStep || m.Height > 64*mapSizeStep {
		return fmt.Errorf("map size %d×%d, want multiples of %d up to %d", m.Width, m.Height, mapSizeStep,
			64*mapSizeStep)
	}
	if !(m.MinHeight < m.MaxHeight) {
		return fmt.Errorf("heights %g to %g, want min below max", m.MinHeight, m.MaxHeight)
	}
	if err := m.validateLengths(); err != nil {
		return err
	}
	return m.validateTiles()
}

// validateTiles checks the tile count, the tile file name and that every tile index is below the tile count.
func (m Map) validateTiles() error {
	if m.TileCount <= 0 || m.TileCount > math.MaxInt32 {
		return fmt.Errorf("tile count %d, want a positive int32", m.TileCount)
	}
	if m.TileFile == "" || len(m.TileFile) > 255 {
		return fmt.Errorf("tile file %q, want 1 to 255 bytes", m.TileFile)
	}
	for i, tile := range m.TileIndex {
		if tile < 0 || int(tile) >= m.TileCount {
			return fmt.Errorf("tile index %d: tile %d, want 0 to %d", i, tile, m.TileCount-1)
		}
	}
	return nil
}

// validateLengths checks the length of every grid of m against its size.
func (m Map) validateLengths() error {
	for _, section := range []struct {
		name   string
		length int
		want   int
	}{
		{"heights", len(m.Heights), (m.Width + 1) * (m.Height + 1)},
		{"type map", len(m.TypeMap), m.Width / 2 * m.Height / 2},
		{"metal map", len(m.MetalMap), m.Width / 2 * m.Height / 2},
		{"tile index", len(m.TileIndex), m.Width / 4 * m.Height / 4},
		{"minimap", len(m.Minimap), minimapChainSize},
	} {
		if section.length != section.want {
			return fmt.Errorf("%s: %d values, want %d", section.name, section.length, section.want)
		}
	}
	return nil
}
