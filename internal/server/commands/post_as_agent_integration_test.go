//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"context"
	"sync"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("an AI posting", func() {
	var (
		roomID uuid.UUID
		joined commands.JoinRoomResult
	)

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		joined, err = environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
	})

	post := func() (commands.PostAsAgentResult, error) {
		return mediatr.Send[commands.PostAsAgentResult](ctx, environment.Mediator, commands.PostAsAgent{Agent: joined.Agent, Text: "on it"})
	}

	It("signs the message with the AI's full name", func() {
		Expect(post()).To(HaveField("Message.Author", "karo/api"))
	})

	It("is refused once the AI was removed", func() {
		_, err := mediatr.Send[commands.RemoveAgentResult](ctx, environment.Mediator,
			commands.RemoveAgent{RoomID: roomID, AgentID: joined.Agent.ID, Owner: "karo"})
		Expect(err).NotTo(HaveOccurred())

		_, err = post()

		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	// meanwhile runs once between the next save's read and its write.
	meanwhile := func(something func()) {
		done := false

		environment.DB.OnSaving(func(context.Context, *linq.SaveContext) error {
			if !done {
				done = true

				something()
			}

			return nil
		})
	}

	It("is refused when the AI is removed while it posts", func() {
		meanwhile(func() {
			_, err := mediatr.Send[commands.RemoveAgentResult](ctx, environment.Mediator,
				commands.RemoveAgent{RoomID: roomID, AgentID: joined.Agent.ID, Owner: "karo"})
			Expect(err).NotTo(HaveOccurred())
		})

		_, err := post()

		Expect(err).To(MatchError(models.ErrNoAgent))
		Expect(environment.Say(ctx, roomID, "sam", "anyone?")).To(Succeed())
		Expect(happened(roomID)).To(Equal([]string{"karo/api joined", "karo/api left", "sam joined", "sam: anyone?"}))
	})

	It("is refused when a new session takes its place while it posts", func() {
		meanwhile(func() {
			_, err := environment.Join(ctx, roomID, "karo", "api")
			Expect(err).NotTo(HaveOccurred())
		})

		_, err := post()

		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	It("keeps every message when the AI posts many at once", func() {
		var posts sync.WaitGroup
		for range 20 {
			posts.Go(func() {
				defer GinkgoRecover()

				_, err := post()
				Expect(err).NotTo(HaveOccurred())
			})
		}

		posts.Wait()

		// And the event that the AI joined.
		Expect(thread(roomID)).To(HaveLen(21))
	})
})
