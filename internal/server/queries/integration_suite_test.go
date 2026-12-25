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

// shortly does something while the spec is already waiting for it. The spec doesn't end
// before it is done, because what it waits for can come while the rest still runs.
func shortly(something func()) {
	done := make(chan struct{})
	timer := time.AfterFunc(20*time.Millisecond, func() {
		defer close(done)
		// A failed Expect panics, and on this goroutine that would end the
		// whole test run instead of the spec.
		defer GinkgoRecover()

		something()
	})

	DeferCleanup(func() {
		if !timer.Stop() {
			<-done
		}
	})
}
