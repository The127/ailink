//go:build integration

package commands_test

import (
	"ailink/internal/integrationtest"
	"context"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var (
	env *integrationtest.Environment
	ctx context.Context
)

func TestCommands(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "commands")
}

var _ = BeforeEach(func(specContext SpecContext) {
	ctx = context.WithoutCancel(specContext)

	var err error

	env, err = integrationtest.New(ctx, GinkgoT().TempDir())
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(env.Close)
})
