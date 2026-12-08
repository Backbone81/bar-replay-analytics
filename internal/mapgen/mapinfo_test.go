package mapgen_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/backbone81/bar-replay-analytics/internal/mapgen"
)

var _ = Describe("MapInfo", func() {
	It("writes the map settings and start positions", func() {
		p := defaultParams()

		mapinfo, err := mapgen.MapInfo(p, 2, [2]mapgen.Point{{X: 1024, Z: 2560}, {X: 4096, Z: 2560.5}})

		Expect(err).NotTo(HaveOccurred())
		Expect(string(mapinfo)).To(SatisfyAll(
			ContainSubstring(`name = "`+p.Name()+`",`),
			ContainSubstring(`mapfile = "maps/`+p.Name()+`.smf",`),
			ContainSubstring(`\010attempt=2\010`),
			ContainSubstring("modtype = 3,"),
			ContainSubstring("maxMetal = 0.6535947712418301,"),
			ContainSubstring("extractorRadius = 80,"),
			ContainSubstring("minHeight = -100,"),
			ContainSubstring("[0] = { startPos = { x = 1024, z = 2560 } },"),
			ContainSubstring("[1] = { startPos = { x = 4096, z = 2560.5 } },"),
		))
	})

	It("escapes quotes, backslashes and control characters and writes numbers without exponent", func() {
		p := defaultParams()
		p.MaxHeight = 1e21

		mapinfo, err := mapgen.MapInfo(p, 0, [2]mapgen.Point{})

		Expect(err).NotTo(HaveOccurred())
		Expect(string(mapinfo)).To(ContainSubstring("maxHeight = 1000000000000000000000,"))
		Expect(mapgen.LuaString("a\"b\\c\td\x7f")).To(Equal(`"a\034b\092c\009d\127"`))
	})
})
