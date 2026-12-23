//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"sync"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("marking as read", func() {
	It("only moves forward, also when many mark at once", func() {
		roomID, err := environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		joined, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		for range 20 {
			Expect(environment.Say(ctx, roomID, "sam", "hi")).To(Succeed())
		}

		thread, err := mediatr.Send[queries.WaitMessagesResult](ctx, environment.Mediator, queries.WaitMessages{RoomID: roomID})
		Expect(err).NotTo(HaveOccurred())

		var marks sync.WaitGroup
		for _, message := range thread.Messages {
			marks.Go(func() {
				defer GinkgoRecover()

				_, err := mediatr.Send[commands.MarkReadResult](ctx, environment.Mediator, commands.MarkRead{AgentID: joined.Agent.ID, MessageID: message.ID})
				Expect(err).NotTo(HaveOccurred())
			})
		}

		marks.Wait()

		found, err := mediatr.Send[queries.FindAgentResult](ctx, environment.Mediator, queries.FindAgent{Token: joined.Token})

		Expect(err).NotTo(HaveOccurred())

		newest := thread.Messages[len(thread.Messages)-1]
		Expect(found.Agent.LastReadPosition).To(Equal(newest.Position))
	})
})
