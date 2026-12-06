package smf_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestSMF(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "SMF Suite")
}
