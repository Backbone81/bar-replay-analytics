package mapgen_test

import (
	"archive/zip"
	"bytes"
	"io"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/backbone81/bar-replay-analytics/internal/mapgen"
)

var _ = Describe("Archive", func() {
	It("writes the entries in order, modified now", func() {
		archive, err := mapgen.Archive("m", []byte("info"), []byte("smf"), []byte("smt"))
		Expect(err).NotTo(HaveOccurred())

		reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))

		Expect(err).NotTo(HaveOccurred())
		Expect(reader.File).To(HaveLen(3))
		Expect([]string{reader.File[0].Name, reader.File[1].Name, reader.File[2].Name}).To(
			Equal([]string{"mapinfo.lua", "maps/m.smf", "maps/m.smt"}))
		for i, file := range reader.File {
			content, err := file.Open()
			Expect(err).NotTo(HaveOccurred())
			Expect(io.ReadAll(content)).To(Equal([]byte([]string{"info", "smf", "smt"}[i])))
			Expect(file.Method).To(Equal(zip.Deflate))
			Expect(file.Modified).To(BeTemporally("~", time.Now(), time.Minute))
		}
	})
})
