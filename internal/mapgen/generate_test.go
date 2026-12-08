package mapgen_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/backbone81/bar-replay-analytics/internal/mapgen"
	"github.com/backbone81/bar-replay-analytics/internal/smf"
)

var _ = Describe("Generate", func() {
	It("writes a 4x4 map whose archive ReadMinimap opens", func() {
		p := defaultParams()
		p.Width, p.Height = 4, 6

		name, archive, err := mapgen.Generate(p)
		Expect(err).NotTo(HaveOccurred())
		archivePath := filepath.Join(GinkgoT().TempDir(), name+".sdz")
		Expect(os.WriteFile(archivePath, archive, 0o600)).To(Succeed())

		_, info, err := smf.ReadMinimap(archivePath)

		Expect(err).NotTo(HaveOccurred())
		Expect(info).To(Equal(smf.Info{Entry: "maps/" + name + ".smf", MapX: 256, MapY: 384}))
	})

	It("rejects invalid parameters", func() {
		p := defaultParams()
		p.Width = 3

		Expect(mapgen.Generate(p)).Error().To(MatchError(HavePrefix("--size:")))
	})
})
