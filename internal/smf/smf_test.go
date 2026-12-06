package smf_test

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"image/color"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/backbone81/bar-replay-analytics/internal/smf"
)

// testMinimapPtr is where newSMF puts the minimap, after a gap that ReadSMF must skip.
const testMinimapPtr = 100

var _ = Describe("ReadMinimap", func() {
	It("reads the minimap of a .sdz archive in a subfolder", func() {
		archive := writeZip(map[string][]byte{"maps/test.SMF": newSMF(nil), "mapinfo.lua": []byte("return {}")})

		minimap, info, err := smf.ReadMinimap(archive)

		Expect(err).NotTo(HaveOccurred())
		Expect(info).To(Equal(smf.Info{Entry: "maps/test.SMF", MapX: 1280, MapY: 768}))
		Expect(minimap.Bounds().Dx()).To(Equal(1024))
		Expect(minimap.Bounds().Dy()).To(Equal(1024))
		// Every block: c0 red, c1 blue, indices 0 in the first row, 1 in the second, 2 and 3 below (c0 > c1).
		Expect(minimap.RGBAAt(0, 0)).To(Equal(color.RGBA{R: 255, A: 255}))
		Expect(minimap.RGBAAt(1023, 1)).To(Equal(color.RGBA{B: 255, A: 255}))
		Expect(minimap.RGBAAt(2, 2)).To(Equal(color.RGBA{R: 170, B: 85, A: 255}))
		Expect(minimap.RGBAAt(1023, 1023)).To(Equal(color.RGBA{R: 85, B: 170, A: 255}))
	})

	It("reads the minimap of a .sd7 archive", func() {
		minimap, info, err := smf.ReadMinimap(filepath.Join("testdata", "minimap.sd7"))

		Expect(err).NotTo(HaveOccurred())
		Expect(info).To(Equal(smf.Info{Entry: "maps/test.smf", MapX: 1280, MapY: 768}))
		Expect(minimap.RGBAAt(0, 0)).To(Equal(color.RGBA{R: 255, A: 255}))
	})

	It("decodes a block with c0 <= c1 into three colours and transparent black", func() {
		data := newSMF(func(block []byte) {
			binary.LittleEndian.PutUint16(block[0:], 0x001f) // blue
			binary.LittleEndian.PutUint16(block[2:], 0xf800) // red
		})
		minimap, _, err := smf.ReadSMF(bytes.NewReader(data), int64(len(data)))

		Expect(err).NotTo(HaveOccurred())
		Expect(minimap.RGBAAt(0, 0)).To(Equal(color.RGBA{B: 255, A: 255}))
		Expect(minimap.RGBAAt(0, 1)).To(Equal(color.RGBA{R: 255, A: 255}))
		Expect(minimap.RGBAAt(0, 2)).To(Equal(color.RGBA{R: 127, B: 127, A: 255}))
		Expect(minimap.RGBAAt(0, 3)).To(Equal(color.RGBA{}))
	})

	DescribeTable("rejects an archive which is not one map",
		func(entries map[string][]byte) {
			Expect(smf.ReadMinimap(writeZip(entries))).Error().To(HaveOccurred())
		},
		Entry("no .smf", map[string][]byte{"mapinfo.lua": nil}),
		Entry("two .smf", map[string][]byte{"a.smf": newSMF(nil), "b.smf": newSMF(nil)}),
		Entry("a folder named x.smf", map[string][]byte{"x.smf/": nil}),
	)

	DescribeTable("rejects an invalid SMF file",
		func(offset int, value []byte) {
			data := newSMF(nil)
			copy(data[offset:], value)
			Expect(smf.ReadSMF(bytes.NewReader(data), int64(len(data)))).Error().To(HaveOccurred())
		},
		Entry("wrong magic", 0, []byte("spring map filX")),
		Entry("version 2", 16, le32(2)),
		Entry("squareSize 16", 32, le32(16)),
		Entry("minimapPtr past the end", 64, le32(testMinimapPtr+1)),
		Entry("minimapPtr inside the header", 64, le32(4)),
	)

	It("rejects an unknown extension", func() {
		archive := filepath.Join(GinkgoT().TempDir(), "map.zip")
		Expect(os.WriteFile(archive, nil, 0o600)).To(Succeed())

		Expect(smf.ReadMinimap(archive)).Error().To(HaveOccurred())
	})
})

// newSMF returns a Spring map file of 1280×768 squares (10240×6144 elmos), with its minimap at testMinimapPtr and
// nothing after it. Every block of the minimap has c0 red, c1 blue and indices 0, 1, 2, 3 by row, changed by block if
// not nil.
func newSMF(block func([]byte)) []byte {
	data := make([]byte, testMinimapPtr+1024*1024/2)
	copy(data, "spring map file\x00")
	copy(data[16:], le32(1))
	copy(data[24:], le32(1280))
	copy(data[28:], le32(768))
	copy(data[32:], le32(8))
	copy(data[64:], le32(testMinimapPtr))
	for i := testMinimapPtr; i < len(data); i += 8 {
		binary.LittleEndian.PutUint16(data[i:], 0xf800)
		binary.LittleEndian.PutUint16(data[i+2:], 0x001f)
		copy(data[i+4:], []byte{0x00, 0x55, 0xaa, 0xff})
		if block != nil {
			block(data[i : i+8])
		}
	}
	return data
}

// le32 returns v as 4 little-endian bytes.
func le32(v uint32) []byte {
	return binary.LittleEndian.AppendUint32(nil, v)
}

// writeZip writes entries into a new .sdz archive and returns its path. A name ending in "/" is a folder.
func writeZip(entries map[string][]byte) string {
	GinkgoHelper()
	archive := filepath.Join(GinkgoT().TempDir(), "map.sdz")
	file, err := os.Create(archive)
	Expect(err).NotTo(HaveOccurred())
	writer := zip.NewWriter(file)
	for name, content := range entries {
		entry, err := writer.Create(name)
		Expect(err).NotTo(HaveOccurred())
		_, err = entry.Write(content)
		Expect(err).NotTo(HaveOccurred())
	}
	Expect(writer.Close()).To(Succeed())
	Expect(file.Close()).To(Succeed())
	return archive
}
