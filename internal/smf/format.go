package smf

// The sizes of a map's grids and tiles that both the SMF and the SMT file use.
const (
	// SquareSize is the side of a heightmap square in elmos.
	SquareSize = 8

	// TexelsPerSquare is the number of texture texels along the side of a heightmap square.
	TexelsPerSquare = 8

	// TileSize is the side of a texture tile in texels.
	TileSize = 32

	// TileBytes is the size of one tile in the SMT file: its DXT1 levels 32, 16, 8 and 4 texels wide.
	TileBytes = 680
)

const (
	// smfMagic starts an SMF file.
	smfMagic = "spring map file\x00"

	// smtMagic starts an SMT file.
	smtMagic = "spring tilefile\x00"

	// headerSize is the size of header, as binary.Size gives it.
	headerSize = 80

	// minimapChainSize is the size of the minimap with all its DXT1 levels, from 1024 down to 4 pixels.
	minimapChainSize = 699048
)

// header is the SMF header, all little-endian. The section offsets are bytes from the start of the file. Fields must
// stay exported for encoding/binary.
type header struct {
	Magic           [16]byte
	Version         int32
	MapID           int32
	MapX            int32
	MapY            int32
	SquareSize      int32
	TexelsPerSquare int32
	TileSize        int32
	MinHeight       float32
	MaxHeight       float32
	HeightmapPtr    int32
	TypeMapPtr      int32
	TilesPtr        int32
	MinimapPtr      int32
	MetalMapPtr     int32
	FeaturePtr      int32
	ExtraHeaders    int32
}
