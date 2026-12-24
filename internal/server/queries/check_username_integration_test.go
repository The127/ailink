//go:build integration

package queries_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/queries"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("checking a username", func() {
	hasUsedAilink := func(username string) bool {
		GinkgoHelper()

		result, err := mediatr.Send[queries.CheckUsernameResult](ctx, environment.Mediator, queries.CheckUsername{Username: username})
		Expect(err).NotTo(HaveOccurred())

		return result.HasUsedAilink
	}

	It("knows who used ailink, also long ago", func() {
		Expect(environment.UseBrowser(ctx, "sam")).To(Succeed())
		environment.SetTime(integrationtest.Start.Add(10 * integrationtest.OwnerLimit))

		Expect(hasUsedAilink("sam")).To(BeTrue())
	})

	It("doesn't know a name with a typing mistake, or in other letters", func() {
		Expect(environment.UseBrowser(ctx, "sam")).To(Succeed())

		Expect(hasUsedAilink("smam")).To(BeFalse())
		Expect(hasUsedAilink("Sam")).To(BeFalse())
	})

	It("doesn't tell that someone who never came was invited", func() {
		_, err := environment.Room(ctx, "login", "lea")
		Expect(err).NotTo(HaveOccurred())

		Expect(hasUsedAilink("lea")).To(BeFalse())
	})
})
