//go:build integration

package queries_test

import (
	"ailink/internal/server/models"
	"ailink/internal/server/queries"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("finding an AI by its token", func() {
	It("knows no token it did not give out", func() {
		_, err := mediatr.Send[queries.FindAgentResult](ctx, environment.Mediator, queries.FindAgent{Token: "nope"})

		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	It("finds the AI", func() {
		roomID, err := environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		joined, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		result, err := mediatr.Send[queries.FindAgentResult](ctx, environment.Mediator, queries.FindAgent{Token: joined.Token})

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Agent.ID).To(Equal(joined.Agent.ID))
	})
})
