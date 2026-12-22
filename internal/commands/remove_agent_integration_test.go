//go:build integration

package commands_test

import (
	"ailink/internal/commands"
	"ailink/internal/models"
	"ailink/internal/queries"
	"context"

	"github.com/The127/golinq/linq"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("removing an AI", func() {
	It("works for its owner only", func() {
		roomID, err := env.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		joined, err := env.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		remove := func(owner string) error {
			_, err := mediatr.Send[commands.RemoveAgentResult](ctx, env.Mediator,
				commands.RemoveAgent{RoomID: roomID, AgentID: joined.Agent.ID, Owner: owner})

			return err
		}

		Expect(remove("sam")).To(MatchError(models.ErrNoAgent))
		Expect(remove("karo")).To(Succeed())
		Expect(remove("karo")).To(MatchError(models.ErrNoAgent))
	})

	It("removes an AI that reads while it is removed", func() {
		roomID, err := env.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		joined, err := env.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		Expect(env.Say(ctx, roomID, "sam", "hi")).To(Succeed())
		thread, err := mediatr.Send[queries.WaitMessagesResult](ctx, env.Mediator, queries.WaitMessages{RoomID: roomID})
		Expect(err).NotTo(HaveOccurred())

		read := false

		env.DB.OnSaving(func(context.Context, *linq.SaveContext) error {
			if !read {
				read = true

				_, err := mediatr.Send[commands.MarkReadResult](ctx, env.Mediator, commands.MarkRead{AgentID: joined.Agent.ID, MessageID: thread.Messages[0].ID})
				Expect(err).NotTo(HaveOccurred())
			}

			return nil
		})

		_, err = mediatr.Send[commands.RemoveAgentResult](ctx, env.Mediator,
			commands.RemoveAgent{RoomID: roomID, AgentID: joined.Agent.ID, Owner: "karo"})

		Expect(err).NotTo(HaveOccurred())
	})
})
