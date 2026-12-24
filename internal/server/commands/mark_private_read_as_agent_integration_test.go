//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"context"
	"time"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// These are for a wait that has something to find, and for one that hasn't.
const (
	longEnough = 5 * time.Second
	shortWait  = 50 * time.Millisecond
)

var _ = Describe("an AI reading its private chat", func() {
	var (
		roomID uuid.UUID
		joined commands.JoinRoomResult
	)

	say := func(text string) models.PrivateMessage {
		GinkgoHelper()

		message, err := environment.SayPrivately(ctx, joined.Agent, "karo", text)
		Expect(err).NotTo(HaveOccurred())

		return message
	}

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		joined, err = environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
	})

	It("gets each message until it says that it has read it", func() {
		first := say("one")

		Expect(environment.WaitForPrivateMessagesAs(ctx, longEnough, joined.Agent)).To(HaveExactElements(HaveField("Text", "one")))
		say("two")
		Expect(environment.WaitForPrivateMessagesAs(ctx, longEnough, joined.Agent)).To(HaveLen(2))

		Expect(environment.MarkPrivateReadAs(ctx, joined.Agent, first.ID)).To(Succeed())

		Expect(environment.WaitForPrivateMessagesAs(ctx, longEnough, joined.Agent)).To(HaveExactElements(HaveField("Text", "two")))
	})

	It("can't mark anything in the chat of another AI", func() {
		other, err := environment.Join(ctx, roomID, "karo", "web")
		Expect(err).NotTo(HaveOccurred())

		message := say("one")

		Expect(environment.MarkPrivateReadAs(ctx, other.Agent, message.ID)).To(Succeed())

		Expect(environment.WaitForPrivateMessagesAs(ctx, longEnough, joined.Agent)).To(HaveLen(1))
	})

	It("goes on in a new session where the old one stopped", func() {
		read := say("one")
		Expect(environment.MarkPrivateReadAs(ctx, joined.Agent, read.ID)).To(Succeed())
		_, err := environment.SayPrivatelyAs(ctx, joined.Agent, "done")
		Expect(err).NotTo(HaveOccurred())
		say("two")

		again, err := environment.Join(ctx, roomID, "karo", "api")

		Expect(err).NotTo(HaveOccurred())
		Expect(again.PrivateRecent).To(HaveExactElements(HaveField("Text", "one"), HaveField("Text", "done")))
		Expect(environment.WaitForPrivateMessagesAs(ctx, longEnough, again.Agent)).To(HaveExactElements(HaveField("Text", "two")))
	})

	It("loses nothing when the old session reads at the moment a new one takes over", func() {
		message := say("one")
		code, err := environment.Invite(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		environment.Meanwhile(func() {
			Expect(environment.MarkPrivateReadAs(ctx, joined.Agent, message.ID)).To(Succeed())
		})

		again, err := environment.JoinWith(ctx, code)

		Expect(err).NotTo(HaveOccurred())
		Expect(again.PrivateRecent).To(HaveExactElements(HaveField("Text", "one")))
		_, err = environment.WaitForPrivateMessagesAs(ctx, shortWait, again.Agent)
		Expect(err).To(MatchError(context.DeadlineExceeded))
	})

	It("leaves a message to the new session if that took over before the old one could mark it", func() {
		message := say("one")
		code, err := environment.Invite(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		var again commands.JoinRoomResult

		environment.Meanwhile(func() {
			var err error

			again, err = environment.JoinWith(ctx, code)
			Expect(err).NotTo(HaveOccurred())
		})

		Expect(environment.MarkPrivateReadAs(ctx, joined.Agent, message.ID)).To(Succeed())

		Expect(again.PrivateRecent).To(BeEmpty())
		Expect(environment.WaitForPrivateMessagesAs(ctx, longEnough, again.Agent)).To(HaveExactElements(HaveField("Text", "one")))
	})
})
