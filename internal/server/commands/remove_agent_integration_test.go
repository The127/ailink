//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"context"
	"sync"

	"github.com/The127/golinq/linq"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("removing an AI", func() {
	It("works for its owner only", func() {
		roomID, err := environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		joined, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		remove := func(owner string) error {
			_, err := mediatr.Send[commands.RemoveAgentResult](ctx, environment.Mediator,
				commands.RemoveAgent{RoomID: roomID, AgentID: joined.Agent.ID, Owner: owner})

			return err
		}

		Expect(remove("sam")).To(MatchError(models.ErrNoAgent))
		Expect(remove("karo")).To(Succeed())
		Expect(remove("karo")).To(MatchError(models.ErrNoAgent))
	})

	It("removes an AI that reads while it is removed", func() {
		roomID, err := environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		joined, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.Say(ctx, roomID, "sam", "hi")).To(Succeed())
		thread, err := mediatr.Send[queries.WaitMessagesResult](ctx, environment.Mediator, queries.WaitMessages{RoomID: roomID})
		Expect(err).NotTo(HaveOccurred())

		read := false

		environment.DB.OnSaving(func(context.Context, *linq.SaveContext) error {
			if !read {
				read = true

				_, err := mediatr.Send[commands.MarkReadResult](ctx, environment.Mediator, commands.MarkRead{AgentID: joined.Agent.ID, MessageID: thread.Messages[0].ID})
				Expect(err).NotTo(HaveOccurred())
			}

			return nil
		})

		_, err = mediatr.Send[commands.RemoveAgentResult](ctx, environment.Mediator,
			commands.RemoveAgent{RoomID: roomID, AgentID: joined.Agent.ID, Owner: "karo"})

		Expect(err).NotTo(HaveOccurred())
	})

	It("records that the AI left, and that it joined again", func() {
		roomID, err := environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		joined, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		_, err = mediatr.Send[commands.RemoveAgentResult](ctx, environment.Mediator,
			commands.RemoveAgent{RoomID: roomID, AgentID: joined.Agent.ID, Owner: "karo"})
		Expect(err).NotTo(HaveOccurred())
		_, err = environment.Join(ctx, roomID, "karo", "api")

		Expect(err).NotTo(HaveOccurred())
		Expect(happened(roomID)).To(Equal([]string{"karo/api joined", "karo/api left", "karo/api joined"}))
	})

	It("records one leave when the AI is removed many times at once", func() {
		roomID, err := environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		joined, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		var removals sync.WaitGroup
		for range 10 {
			removals.Go(func() {
				defer GinkgoRecover()

				_, err := mediatr.Send[commands.RemoveAgentResult](ctx, environment.Mediator,
					commands.RemoveAgent{RoomID: roomID, AgentID: joined.Agent.ID, Owner: "karo"})
				if err != nil {
					Expect(err).To(MatchError(models.ErrNoAgent))
				}
			})
		}

		removals.Wait()

		Expect(happened(roomID)).To(Equal([]string{"karo/api joined", "karo/api left"}))
	})
})
