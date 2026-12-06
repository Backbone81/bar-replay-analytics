package smf_test

import (
	"bytes"
	"testing"

	"github.com/backbone81/bar-replay-analytics/internal/smf"
)

// countingReader counts the bytes read from r.
type countingReader struct {
	r *bytes.Reader
	n int64
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	return n, err
}

// FuzzReadSMF feeds ReadSMF with mutations of a valid SMF file, followed by more bytes than the size it is given. It
// must not panic, and must not read past that size.
func FuzzReadSMF(f *testing.F) {
	f.Add(newSMFHead(), int64(testMinimapPtr+1024*1024/2))
	f.Add([]byte("spring map file\x00"), int64(16))

	f.Fuzz(func(t *testing.T, head []byte, size int64) {
		if size < 0 || size > 1<<21 {
			return
		}
		data := make([]byte, size+64)
		copy(data, head)
		reader := &countingReader{r: bytes.NewReader(data)}
		minimap, _, err := smf.ReadSMF(reader, size)
		if reader.n > size {
			t.Fatalf("read %d bytes, want at most %d", reader.n, size)
		}
		if err == nil && minimap == nil {
			t.Fatal("got neither a minimap nor an error")
		}
	})
}

// newSMFHead returns the header and the gap before the minimap of newSMF.
func newSMFHead() []byte {
	return newSMF(nil)[:testMinimapPtr]
}
