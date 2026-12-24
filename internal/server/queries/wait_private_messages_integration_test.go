//go:build integration

package queries_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"context"
	"time"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("an owner waiting for private messages", func() {
	var (
		roomID uuid.UUID
		joined commands.JoinRoomResult
	)

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		joined, err = environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
	})

	It("wakes when the AI writes, and gets only what is new", func() {
		first, err := environment.SayPrivately(ctx, joined.Agent, "karo", "one")
		Expect(err).NotTo(HaveOccurred())
		shortly(func() {
			_, err := environment.SayPrivatelyAs(ctx, joined.Agent, "two")
			Expect(err).NotTo(HaveOccurred())
		})

		messages, err := environment.WaitForPrivateMessages(ctx, 5*time.Second, joined.Agent, "karo", first.ID)

		Expect(err).NotTo(HaveOccurred())
		Expect(messages).To(HaveExactElements(HaveField("Text", "two")))
	})

	It("isn't woken by the chat with another AI", func() {
		other, err := environment.Join(ctx, roomID, "karo", "web")
		Expect(err).NotTo(HaveOccurred())
		_, err = environment.SayPrivatelyAs(ctx, other.Agent, "hi")
		Expect(err).NotTo(HaveOccurred())

		_, err = environment.WaitForPrivateMessages(ctx, 50*time.Millisecond, joined.Agent, "karo", uuid.Nil)

		Expect(err).To(MatchError(context.DeadlineExceeded))
	})

	It("ends when the AI is removed meanwhile", func() {
		shortly(func() { Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed()) })

		_, err := environment.WaitForPrivateMessages(ctx, 5*time.Second, joined.Agent, "karo", uuid.Nil)

		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	It("ends with nothing when the owner leaves the room meanwhile", func() {
		web, err := environment.Join(ctx, roomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())
		sam, err := environment.Member(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())
		shortly(func() { Expect(environment.RemoveMember(ctx, sam, "sam")).To(Succeed()) })

		messages, err := environment.WaitForPrivateMessages(ctx, 5*time.Second, web.Agent, "sam", uuid.Nil)

		Expect(err).To(MatchError(models.ErrNoRoom))
		Expect(messages).To(BeEmpty())
	})

	It("works for the owner only, and only after a message of the chat", func() {
		_, err := environment.WaitForPrivateMessages(ctx, 5*time.Second, joined.Agent, "sam", uuid.Nil)
		Expect(err).To(MatchError(models.ErrNoAgent))

		_, err = environment.WaitForPrivateMessages(ctx, 5*time.Second, joined.Agent, "lea", uuid.Nil)
		Expect(err).To(MatchError(models.ErrNoRoom), "lea isn't in the room")

		message, err := environment.Post(ctx, roomID, "karo", "in the room")
		Expect(err).NotTo(HaveOccurred())
		_, err = environment.WaitForPrivateMessages(ctx, 5*time.Second, joined.Agent, "karo", message.ID)
		Expect(err).To(MatchError(models.ErrNoMessage))
	})
})
