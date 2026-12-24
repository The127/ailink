//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"time"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("marking as read", func() {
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

	It("only moves forward, also when many mark at once", func() {
		for range 20 {
			Expect(environment.Say(ctx, roomID, "sam", "hi")).To(Succeed())
		}

		messages := thread(roomID)
		oldest, newest := messages[0], messages[len(messages)-1]

		errs := integrationtest.AtOnce(len(messages), func(index int) error {
			return environment.MarkRead(ctx, joined.Agent, messages[index].ID)
		})
		Expect(errs).To(HaveEach(Succeed()))
		// The newest may have been the last by chance, so this one comes after it for sure.
		Expect(environment.MarkRead(ctx, joined.Agent, oldest.ID)).To(Succeed())

		Expect(environment.FindAgent(ctx, joined.Token)).To(HaveField("Session.Row.LastReadPosition", newest.Position))
	})

	It("keeps that the AI answered while it marks", func() {
		first, err := environment.Post(ctx, roomID, "karo", "@karo/api why?")
		Expect(err).NotTo(HaveOccurred())
		second, err := environment.Post(ctx, roomID, "karo", "@karo/api and since when?")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.MarkRead(ctx, joined.Agent, first.ID)).To(Succeed())
		environment.Meanwhile(func() {
			_, err := environment.SayAs(ctx, joined.Agent, "on it")
			Expect(err).NotTo(HaveOccurred())
		})

		Expect(environment.MarkRead(ctx, joined.Agent, second.ID)).To(Succeed())

		Expect(environment.FindAgent(ctx, joined.Token)).To(HaveField("Session.Row", SatisfyAll(
			HaveField("LastReadPosition", second.Position),
			HaveField("AnsweredPosition", first.Position),
		)))
	})

	When("a new session takes the AI's place", func() {
		var questionID uuid.UUID

		BeforeEach(func() {
			Expect(environment.Say(ctx, roomID, "karo", "@karo/api why?")).To(Succeed())

			messages := thread(roomID)
			questionID = messages[len(messages)-1].ID
		})

		replaceSession := func() commands.JoinRoomResult {
			GinkgoHelper()

			replacement, err := environment.Join(ctx, roomID, "karo", "api")
			Expect(err).NotTo(HaveOccurred())

			return replacement
		}

		It("ignores the old session", func() {
			replacement := replaceSession()

			Expect(environment.MarkRead(ctx, joined.Agent, questionID)).To(Succeed())

			Expect(environment.FindAgent(ctx, replacement.Token)).To(HaveField("Session.Row.LastReadPosition", joined.Agent.Session.Row.LastReadPosition))
		})

		It("ignores the old session also when it is replaced while it marks", func() {
			var replacement commands.JoinRoomResult

			environment.Meanwhile(func() { replacement = replaceSession() })

			Expect(environment.MarkRead(ctx, joined.Agent, questionID)).To(Succeed())

			Expect(environment.FindAgent(ctx, replacement.Token)).To(HaveField("Session.Row.LastReadPosition", joined.Agent.Session.Row.LastReadPosition))
		})

		It("still delivers the question that the old session marked", func() {
			replacement := replaceSession()

			Expect(environment.MarkRead(ctx, joined.Agent, questionID)).To(Succeed())

			woken, err := environment.WaitForMentions(ctx, time.Second, replacement.Agent)
			Expect(err).NotTo(HaveOccurred())
			Expect(woken.Messages).To(HaveExactElements(HaveField("ID", questionID)))
		})
	})
})
