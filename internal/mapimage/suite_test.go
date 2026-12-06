package mapimage_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestMapImage(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "MapImage Suite")
}
