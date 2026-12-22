//go:build integration

package commands_test

import (
	"ailink/internal/commands"
	"ailink/internal/queries"
	"sync"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("marking as read", func() {
	It("only moves forward, also when many mark at once", func() {
		roomID, err := env.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		joined, err := env.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		var marks sync.WaitGroup
		for id := range 20 {
			marks.Go(func() {
				defer GinkgoRecover()

				_, err := mediatr.Send[commands.MarkReadResult](ctx, env.Mediator, commands.MarkRead{AgentID: joined.Agent.ID, MessageID: id + 1})
				Expect(err).NotTo(HaveOccurred())
			})
		}

		marks.Wait()

		found, err := mediatr.Send[queries.FindAgentResult](ctx, env.Mediator, queries.FindAgent{Token: joined.Token})

		Expect(err).NotTo(HaveOccurred())
		Expect(found.Agent.LastReadID).To(Equal(20))
	})
})
