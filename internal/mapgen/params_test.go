package mapgen_test

import (
	"math"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/backbone81/bar-replay-analytics/internal/mapgen"
)

// defaultParams returns the parameters of the command's default flags with seed 42.
func defaultParams() mapgen.Params {
	return mapgen.Params{
		Width: 10, Height: 10, MinHeight: -100, MaxHeight: 300, Water: 0.15, Steepness: 0.5,
		Symmetry: "point", Erosion: "none", Seed: 42,
	}
}

var _ = Describe("Params", func() {
	It("accepts the defaults", func() {
		Expect(defaultParams().Validate()).To(Succeed())
	})

	DescribeTable("rejects a parameter out of range, naming its flag",
		func(change func(p *mapgen.Params), flag string) {
			p := defaultParams()
			change(&p)

			Expect(p.Validate()).To(MatchError(HavePrefix(flag + ":")))
		},
		Entry("odd width", func(p *mapgen.Params) { p.Width = 9 }, "--size"),
		Entry("too small", func(p *mapgen.Params) { p.Height = 2 }, "--size"),
		Entry("too large", func(p *mapgen.Params) { p.Width = 18 }, "--size"),
		Entry("too much water", func(p *mapgen.Params) { p.Water = 0.9 }, "--water"),
		Entry("NaN water", func(p *mapgen.Params) { p.Water = math.NaN() }, "--water"),
		Entry("water without depth", func(p *mapgen.Params) { p.MinHeight = 0 }, "--min-height"),
		Entry("depth without water", func(p *mapgen.Params) { p.Water = 0 }, "--min-height"),
		Entry("infinite depth", func(p *mapgen.Params) { p.MinHeight = math.Inf(-1) }, "--min-height"),
		Entry("max height not above 0", func(p *mapgen.Params) { p.MaxHeight = 0 }, "--max-height"),
		Entry("max height below min height", func(p *mapgen.Params) {
			p.Water, p.MinHeight, p.MaxHeight = 0, 50, 40
		}, "--max-height"),
		Entry("steepness above 1", func(p *mapgen.Params) { p.Steepness = 1.5 }, "--steepness"),
		Entry("unknown symmetry", func(p *mapgen.Params) { p.Symmetry = "rotate" }, "--symmetry"),
		Entry("unknown erosion", func(p *mapgen.Params) { p.Erosion = "rain" }, "--erosion"),
	)

	It("parses a size", func() {
		width, height, err := mapgen.ParseSize("10x12")

		Expect(err).NotTo(HaveOccurred())
		Expect([]int{width, height}).To(Equal([]int{10, 12}))
	})

	DescribeTable("rejects a size in another form",
		func(size string) {
			_, _, err := mapgen.ParseSize(size)

			Expect(err).To(MatchError(HavePrefix("--size:")))
		},
		Entry("one number", "10"),
		Entry("a capital X", "10X12"),
		Entry("no height", "10x"),
		Entry("three numbers", "10x12x14"),
	)

	It("names the map by version, seed and a hash of the other parameters", func() {
		Expect(defaultParams().Name()).To(MatchRegexp(`^mapgen-v1-42-[0-9a-f]{8}$`))
	})

	DescribeTable("changes the name with every parameter",
		func(change func(p *mapgen.Params)) {
			p := defaultParams()
			change(&p)

			Expect(p.Name()).NotTo(Equal(defaultParams().Name()))
		},
		Entry("width", func(p *mapgen.Params) { p.Width = 12 }),
		Entry("height", func(p *mapgen.Params) { p.Height = 12 }),
		Entry("min height", func(p *mapgen.Params) { p.MinHeight = -101 }),
		Entry("max height", func(p *mapgen.Params) { p.MaxHeight = 301 }),
		Entry("water", func(p *mapgen.Params) { p.Water = 0.2 }),
		Entry("steepness", func(p *mapgen.Params) { p.Steepness = 0.6 }),
		Entry("symmetry", func(p *mapgen.Params) { p.Symmetry = "mirror-x" }),
		Entry("erosion", func(p *mapgen.Params) { p.Erosion = "thermal" }),
		Entry("seed", func(p *mapgen.Params) { p.Seed = 43 }),
	)

	It("keeps the name's hash but records the attempt in the description", func() {
		p := defaultParams()

		Expect(p.Description(1)).To(ContainSubstring("attempt=1\n"))
		Expect(p.Description(0)).To(ContainSubstring("seed=42\n"))
		Expect(p.Description(0)).To(HaveSuffix("symmetry=point\nerosion=none\n"))
	})
})
