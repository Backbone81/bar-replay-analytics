package smf_test

import (
	"bytes"
	"encoding/binary"
	"image/color"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/backbone81/bar-replay-analytics/internal/smf"
)

var _ = Describe("WriteSMF", func() {
	It("writes a map that ReadSMF reads back", func() {
		var data bytes.Buffer
		Expect(smf.WriteSMF(&data, newMap(256, 128))).To(Succeed())

		minimap, info, err := smf.ReadSMF(bytes.NewReader(data.Bytes()), int64(data.Len()))

		Expect(err).NotTo(HaveOccurred())
		Expect(info).To(Equal(smf.Info{MapX: 256, MapY: 128}))
		Expect(minimap.RGBAAt(500, 500)).To(Equal(rounded565(color.RGBA{R: 40, G: 120, B: 60, A: 255})))
	})

	It("writes a map that ReadMinimap reads from an archive", func() {
		var data bytes.Buffer
		Expect(smf.WriteSMF(&data, newMap(128, 128))).To(Succeed())

		_, info, err := smf.ReadMinimap(writeZip(map[string][]byte{"maps/x.smf": data.Bytes()}))

		Expect(err).NotTo(HaveOccurred())
		Expect(info.MapX).To(Equal(128))
	})

	It("points the header's offsets at sections of the right length", func() {
		m := newMap(128, 256)
		m.Heights[0], m.Heights[1] = -100, 300
		m.MetalMap[0] = 7
		var buffer bytes.Buffer
		Expect(smf.WriteSMF(&buffer, m)).To(Succeed())
		data := buffer.Bytes()
		field := func(offset int) int { return int(binary.LittleEndian.Uint32(data[offset:])) }

		Expect(string(data[:16])).To(Equal("spring map file\x00"))
		Expect(field(36)).To(Equal(8))
		Expect(field(40)).To(Equal(32))
		heightmap, typeMap, tiles, minimap, metal, features := field(52), field(56), field(60), field(64), field(68),
			field(72)
		Expect(heightmap).To(Equal(80))
		Expect(binary.LittleEndian.Uint16(data[heightmap:])).To(Equal(uint16(0)))
		Expect(binary.LittleEndian.Uint16(data[heightmap+2:])).To(Equal(uint16(65535)))
		Expect(typeMap - heightmap).To(Equal(2 * 129 * 257))
		Expect(minimap - typeMap).To(Equal(64 * 128))
		Expect(metal - minimap).To(Equal(699048))
		Expect(data[metal]).To(Equal(byte(7)))
		Expect(tiles - metal).To(Equal(64 * 128))
		Expect(data[tiles : tiles+12]).To(Equal(append(append(le32(1), le32(3)...), le32(3)...)))
		Expect(string(data[tiles+12 : tiles+18])).To(Equal("x.smt\x00"))
		Expect(features - tiles).To(Equal(18 + 4*32*64))
		Expect(data[features:]).To(Equal(make([]byte, 8)))
		Expect(field(76)).To(Equal(0))
	})

	DescribeTable("rejects a wrong map",
		func(change func(m *smf.Map)) {
			m := newMap(128, 128)
			change(&m)
			var data bytes.Buffer

			Expect(smf.WriteSMF(&data, m)).NotTo(Succeed())
			Expect(data.Len()).To(BeZero())
		},
		Entry("width not a multiple of 128", func(m *smf.Map) { m.Width = 64 }),
		Entry("heights too short", func(m *smf.Map) { m.Heights = m.Heights[1:] }),
		Entry("metal map too long", func(m *smf.Map) { m.MetalMap = append(m.MetalMap, 0) }),
		Entry("tile index past the tile count", func(m *smf.Map) { m.TileIndex[5] = 3 }),
		Entry("minimap without its mip levels", func(m *smf.Map) { m.Minimap = m.Minimap[:524288] }),
		Entry("min height not below max height", func(m *smf.Map) { m.MinHeight = m.MaxHeight }),
	)
})

// newMap returns a flat map of width × height squares with 3 tiles in x.smt and a minimap of one colour.
func newMap(width int, height int) smf.Map {
	minimap := newImage(1024, func(int, int) color.RGBA { return color.RGBA{R: 40, G: 120, B: 60, A: 255} })
	return smf.Map{
		Width:     width,
		Height:    height,
		MinHeight: -100,
		MaxHeight: 300,
		Heights:   make([]float64, (width+1)*(height+1)),
		TypeMap:   make([]byte, width/2*height/2),
		MetalMap:  make([]byte, width/2*height/2),
		TileFile:  "x.smt",
		TileCount: 3,
		TileIndex: make([]int32, width/4*height/4),
		Minimap:   smf.EncodeDXT1Mips(minimap),
	}
}
