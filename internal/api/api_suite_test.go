package api_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// TestAPI is the suite bootstrap: every behavior spec in this package runs
// through Ginkgo, while the table tests in routes_test.go and
// routes_registry_test.go stay as the fast regression face of the same
// contract.
func TestAPI(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "API Suite")
}
