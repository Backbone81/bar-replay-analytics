package smf

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
)

// WriteSMT writes an SMT file to w: the header (magic, version 1, tile count, tile size 32, compression 1 for DXT1)
// and tiles, the encoded tiles one after the other (EncodeDXT1Mips of 32×32 texels each). Returns an error, before
// writing anything, if the length of tiles is not a multiple of TileBytes.
func WriteSMT(w io.Writer, tiles []byte) error {
	count := len(tiles) / TileBytes
	if len(tiles)%TileBytes != 0 || count > math.MaxInt32 {
		return fmt.Errorf("tiles: %d bytes, want a multiple of %d", len(tiles), TileBytes)
	}
	var magic [16]byte
	copy(magic[:], smtMagic)
	for _, section := range []any{magic, []int32{1, int32(count), TileSize, 1}, tiles} {
		if err := binary.Write(w, binary.LittleEndian, section); err != nil {
			return err
		}
	}
	return nil
}
