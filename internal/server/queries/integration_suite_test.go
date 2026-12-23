//go:build integration

package queries_test

import (
	"ailink/internal/server/integrationtest"
	"context"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var (
	environment *integrationtest.Environment
	ctx         context.Context
)

func TestQueries(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "queries")
}

var _ = BeforeEach(func(specContext SpecContext) {
	ctx = context.WithoutCancel(specContext)
	environment = integrationtest.NewForSpec(ctx)
})

// shortly does something while the spec is already waiting for it.
func shortly(something func()) {
	timer := time.AfterFunc(20*time.Millisecond, func() {
		// A failed Expect panics, and on this goroutine that would end the
		// whole test run instead of the spec.
		defer GinkgoRecover()

		something()
	})
	DeferCleanup(timer.Stop)
}
