package smf

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"io"
)

const (
	// minimapSize is the size of the minimap's first DXT1 level, 1024×1024 pixels in 4×4 blocks of 8 bytes.
	minimapSize = MinimapWidth * MinimapWidth / 2

	// MinimapWidth is the width and height of the minimap in pixels: the minimap is always square.
	MinimapWidth = 1024
)

// ReadSMF reads the minimap of the SMF file r of size bytes, reading no more than size bytes of r. Returns an error if
// the header's magic, version (1) or squareSize (8) is wrong, if the map size is not positive, or if the minimap lies
// outside size.
func ReadSMF(r io.Reader, size int64) (*image.RGBA, Info, error) {
	r = io.LimitReader(r, size)
	var h header
	if err := binary.Read(r, binary.LittleEndian, &h); err != nil {
		return nil, Info{}, fmt.Errorf("header: %w", err)
	}
	if string(h.Magic[:]) != smfMagic {
		return nil, Info{}, errors.New("header: not a Spring map file")
	}
	if h.Version != 1 {
		return nil, Info{}, fmt.Errorf("header: version %d, want 1", h.Version)
	}
	if h.SquareSize != SquareSize {
		return nil, Info{}, fmt.Errorf("header: squareSize %d, want %d", h.SquareSize, SquareSize)
	}
	info := Info{MapX: int(h.MapX), MapY: int(h.MapY)}
	if info.MapX <= 0 || info.MapY <= 0 {
		return nil, Info{}, fmt.Errorf("header: map size %d×%d, want a positive one", info.MapX, info.MapY)
	}
	minimapPtr := int64(h.MinimapPtr)
	if minimapPtr < headerSize || minimapPtr+minimapSize > size {
		return nil, Info{}, fmt.Errorf("header: minimap at %d, want %d bytes within the file of %d", minimapPtr,
			minimapSize, size)
	}
	// Archive entries are streams, so skip to the minimap by reading.
	if _, err := io.CopyN(io.Discard, r, minimapPtr-headerSize); err != nil {
		return nil, Info{}, fmt.Errorf("minimap: %w", err)
	}
	data := make([]byte, minimapSize)
	if _, err := io.ReadFull(r, data); err != nil {
		return nil, Info{}, fmt.Errorf("minimap: %w", err)
	}
	return DecodeDXT1(data, MinimapWidth, MinimapWidth), info, nil
}
