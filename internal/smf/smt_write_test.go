package smf_test

import (
	"bytes"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/backbone81/bar-replay-analytics/internal/smf"
)

var _ = Describe("WriteSMT", func() {
	It("writes the header and the tiles", func() {
		tiles := bytes.Repeat([]byte{9}, 2*smf.TileBytes)
		var data bytes.Buffer

		Expect(smf.WriteSMT(&data, tiles)).To(Succeed())

		Expect(string(data.Bytes()[:16])).To(Equal("spring tilefile\x00"))
		Expect(data.Bytes()[16:32]).To(Equal(bytes.Join([][]byte{le32(1), le32(2), le32(32), le32(1)}, nil)))
		Expect(data.Bytes()[32:]).To(Equal(tiles))
	})

	It("rejects tiles whose length is not a multiple of TileBytes", func() {
		var data bytes.Buffer

		Expect(smf.WriteSMT(&data, make([]byte, smf.TileBytes+1))).NotTo(Succeed())
		Expect(data.Len()).To(BeZero())
	})
})
