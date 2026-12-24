//go:build integration

package queries_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"context"
	"time"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("an AI waiting for private messages", func() {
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

	It("wakes without a mention", func() {
		shortly(func() {
			_, err := environment.SayPrivately(ctx, joined.Agent, "karo", "between us")
			Expect(err).NotTo(HaveOccurred())
		})

		Expect(environment.WaitForPrivateMessagesAs(ctx, 5*time.Second, joined.Agent)).To(HaveExactElements(HaveField("Text", "between us")))
	})

	It("isn't woken by its own message or by the chat of another AI of its owner", func() {
		other, err := environment.Join(ctx, roomID, "karo", "web")
		Expect(err).NotTo(HaveOccurred())
		_, err = environment.SayPrivately(ctx, other.Agent, "karo", "@karo/api")
		Expect(err).NotTo(HaveOccurred())
		_, err = environment.SayPrivatelyAs(ctx, joined.Agent, "@karo/api")
		Expect(err).NotTo(HaveOccurred())

		_, err = environment.WaitForPrivateMessagesAs(ctx, 50*time.Millisecond, joined.Agent)

		Expect(err).To(MatchError(context.DeadlineExceeded))
	})

	It("isn't told by the wait for mentions, which older plugins use", func() {
		_, err := environment.SayPrivately(ctx, joined.Agent, "karo", "@karo/api between us")
		Expect(err).NotTo(HaveOccurred())

		_, err = environment.WaitForMentions(ctx, 50*time.Millisecond, joined.Agent)

		Expect(err).To(MatchError(context.DeadlineExceeded))
	})

	It("misses none when many are written at once", func() {
		const count = 20

		written := make(chan []error, 1)

		go func() {
			written <- integrationtest.AtOnce(count, func(int) error {
				_, err := environment.SayPrivately(ctx, joined.Agent, "karo", "hi")
				return err
			})
		}()

		for read := 0; read < count; {
			messages, err := environment.WaitForPrivateMessagesAs(ctx, 5*time.Second, joined.Agent)
			Expect(err).NotTo(HaveOccurred(), "read %d of %d", read, count)

			read += len(messages)
			Expect(read).To(BeNumerically("<=", count), "nothing comes twice")
			Expect(environment.MarkPrivateReadAs(ctx, joined.Agent, messages[len(messages)-1].ID)).To(Succeed())
		}

		Expect(<-written).To(HaveEach(Succeed()))
	})

	It("ends when another session takes its place meanwhile", func() {
		shortly(func() {
			_, err := environment.Join(ctx, roomID, "karo", "api")
			Expect(err).NotTo(HaveOccurred())
		})

		_, err := environment.WaitForPrivateMessagesAs(ctx, 5*time.Second, joined.Agent)

		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	It("ends with nothing when the owner is removed from the room meanwhile", func() {
		web, err := environment.Join(ctx, roomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())
		sam, err := environment.Member(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())
		shortly(func() { Expect(environment.RemoveMember(ctx, sam, "karo")).To(Succeed()) })

		messages, err := environment.WaitForPrivateMessagesAs(ctx, 5*time.Second, web.Agent)

		Expect(err).To(MatchError(models.ErrNoAgent))
		Expect(messages).To(BeEmpty())
	})

	It("gets nothing when the owner has been away for too long", func() {
		_, err := environment.SayPrivately(ctx, joined.Agent, "karo", "between us")
		Expect(err).NotTo(HaveOccurred())
		environment.SetTime(integrationtest.Start.Add(integrationtest.OwnerLimit + 24*time.Hour))

		messages, err := environment.WaitForPrivateMessagesAs(ctx, 5*time.Second, joined.Agent)

		Expect(err).To(MatchError(models.ErrOwnerAway))
		Expect(messages).To(BeEmpty())
	})
})
