package smf

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"io"
)

const (
	// headerSize is the size of the SMF header (SMFHeader in rts/Map/SMF/SMFFormat.h).
	headerSize = 80

	// minimapSize is the size of the minimap's first DXT1 level, 1024×1024 pixels in 4×4 blocks of 8 bytes.
	minimapSize = MinimapWidth * MinimapWidth / 2

	// MinimapWidth is the width and height of the minimap in pixels: the minimap is always square.
	MinimapWidth = 1024
)

// smfMagic is the magic of the SMF header.
var smfMagic = []byte("spring map file\x00")

// ReadSMF reads the minimap of the SMF file r of size bytes, reading no more than size bytes of r. Returns an error if
// the header's magic, version (1) or squareSize (8) is wrong, if the map size is not positive, or if the minimap lies
// outside size.
func ReadSMF(r io.Reader, size int64) (*image.RGBA, Info, error) {
	r = io.LimitReader(r, size)
	header := make([]byte, headerSize)
	if _, err := io.ReadFull(r, header); err != nil {
		return nil, Info{}, fmt.Errorf("header: %w", err)
	}
	if !bytes.Equal(header[:16], smfMagic) {
		return nil, Info{}, errors.New("header: not a Spring map file")
	}
	if version := headerField(header, 16); version != 1 {
		return nil, Info{}, fmt.Errorf("header: version %d, want 1", version)
	}
	if squareSize := headerField(header, 32); squareSize != 8 {
		return nil, Info{}, fmt.Errorf("header: squareSize %d, want 8", squareSize)
	}
	info := Info{MapX: int(headerField(header, 24)), MapY: int(headerField(header, 28))}
	if info.MapX <= 0 || info.MapY <= 0 {
		return nil, Info{}, fmt.Errorf("header: map size %d×%d, want a positive one", info.MapX, info.MapY)
	}
	minimapPtr := int64(headerField(header, 64))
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
	return decodeDXT1(data, MinimapWidth, MinimapWidth), info, nil
}

// headerField returns the little-endian int32 at offset of header.
func headerField(header []byte, offset int) int32 {
	return int32(binary.LittleEndian.Uint32(header[offset:])) //nolint:gosec // The format stores an int32.
}
