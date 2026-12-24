//go:build integration

package queries_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"
)

var _ = Describe("listing the questions that wait for approval", func() {
	var (
		roomID   uuid.UUID
		api, web commands.JoinRoomResult
	)

	join := func(roomID uuid.UUID, owner, name string) commands.JoinRoomResult {
		GinkgoHelper()

		joined, err := environment.Join(ctx, roomID, owner, name)
		Expect(err).NotTo(HaveOccurred())

		return joined
	}
	ask := func(asker commands.JoinRoomResult, text string) models.Message {
		GinkgoHelper()

		question, err := environment.SayAs(ctx, asker.Agent, text)
		Expect(err).NotTo(HaveOccurred())

		return question
	}
	waitingFor := func(owner string) []models.OpenQuestion {
		GinkgoHelper()

		questions, err := environment.OpenQuestions(ctx, owner)
		Expect(err).NotTo(HaveOccurred())

		return questions
	}
	is := func(question models.Message, agentName string) types.GomegaMatcher {
		return And(HaveField("MessageID", question.ID), HaveField("AgentName", agentName))
	}

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam", "k_ro")
		Expect(err).NotTo(HaveOccurred())

		api = join(roomID, "karo", "api")
		web = join(roomID, "sam", "web")
	})

	It("shows the owner of the asked AI all of it, and nobody else", func() {
		question := ask(web, "@karo/api what does the server log?")

		Expect(waitingFor("karo")).To(HaveExactElements(models.OpenQuestion{
			Position: question.Position, RoomID: roomID, MessageID: question.ID, Author: "sam/web",
			Text: "@karo/api what does the server log?", AskedAt: question.SentAt, AgentName: "api",
		}))
		Expect(waitingFor("sam")).To(BeEmpty())
	})

	It("covers every room, the oldest question first", func() {
		other, err := environment.Room(ctx, "other", "sam")
		Expect(err).NotTo(HaveOccurred())
		join(other, "karo", "ci")
		elsewhere := join(other, "sam", "web")

		first := ask(elsewhere, "@karo/ci is it green?")
		second := ask(web, "@karo/api why?")

		Expect(waitingFor("karo")).To(HaveExactElements(is(first, "ci"), is(second, "api")))
	})

	It("has one entry for each AI that a message asks", func() {
		join(roomID, "karo", "ci")

		question := ask(web, "@karo/api @karo/ci who broke it?")

		Expect(waitingFor("karo")).To(ConsistOf(is(question, "api"), is(question, "ci")))
	})

	It("leaves out what asks none of the person's AIs", func() {
		Expect(environment.Say(ctx, roomID, "karo", "@karo/api its owner asks")).To(Succeed())
		Expect(environment.Say(ctx, roomID, "sam", "@karo/ap isn't in the room")).To(Succeed())
		ask(api, "@karo/api asks itself")
		ask(web, "@karo/api-2 is another AI")
		ask(web, "mail@karo/api is no mention")
		ask(web, "@karo/ci isn't in the room")

		Expect(waitingFor("karo")).To(BeEmpty())
	})

	It("shows a person's message like an AI's, unless the owner lets everyone through", func() {
		waiting, err := environment.Post(ctx, roomID, "sam", "@karo/api why?")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.SaveSettings(ctx, "karo", true)).To(Succeed())
		Expect(environment.Say(ctx, roomID, "sam", "@karo/api and now?")).To(Succeed())

		Expect(waitingFor("karo")).To(HaveExactElements(And(is(waiting, "api"), HaveField("Author", "sam"))))
		Expect(waitingFor("sam")).To(BeEmpty())
	})

	It("shows what was asked of an AI before it joined", func() {
		asked, err := environment.Post(ctx, roomID, "sam", "@karo/ci is it green?")
		Expect(err).NotTo(HaveOccurred())
		Expect(waitingFor("karo")).To(BeEmpty())

		join(roomID, "karo", "ci")

		Expect(waitingFor("karo")).To(HaveExactElements(is(asked, "ci")))
	})

	It("treats the characters of a username that a search could take for a wildcard as they are", func() {
		join(roomID, "k_ro", "api")

		ask(web, "@karo/api why?")

		Expect(waitingFor("k_ro")).To(BeEmpty())
	})

	It("drops a question once it is approved, but only for that AI", func() {
		join(roomID, "karo", "ci")

		question := ask(web, "@karo/api @karo/ci who broke it?")

		Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed())

		Expect(waitingFor("karo")).To(HaveExactElements(is(question, "ci")))
	})

	It("drops a question once it is ignored, but only for that AI", func() {
		join(roomID, "karo", "ci")

		question := ask(web, "@karo/api @karo/ci who broke it?")

		Expect(environment.Ignore(ctx, question, "karo", "api")).To(Succeed())

		Expect(waitingFor("karo")).To(HaveExactElements(is(question, "ci")))
	})

	It("waits only while the asked AI is in the room", func() {
		question := ask(web, "@karo/api why?")

		Expect(environment.Remove(ctx, api.Agent, "karo")).To(Succeed())
		Expect(waitingFor("karo")).To(BeEmpty())

		join(roomID, "karo", "api")
		Expect(waitingFor("karo")).To(HaveExactElements(is(question, "api")))
	})
})
