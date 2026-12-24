//go:build integration

package queries_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"fmt"
	"time"

	"github.com/The127/mediatr"
	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("what an AI reads of the message that a reply answers", func() {
	const secret = "hunter2-is-my-password"

	var (
		roomID   uuid.UUID
		api, web commands.JoinRoomResult
	)

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam", "lea")
		Expect(err).NotTo(HaveOccurred())
		api, err = environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		web, err = environment.Join(ctx, roomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())
	})

	post := func(author, text string) models.Message {
		GinkgoHelper()

		message, err := environment.Post(ctx, roomID, author, text)
		Expect(err).NotTo(HaveOccurred())

		return message
	}
	postAsWeb := func(text string) models.Message {
		GinkgoHelper()

		message, err := environment.SayAs(ctx, web.Agent, text)
		Expect(err).NotTo(HaveOccurred())

		return message
	}
	reply := func(author, text string, answeredID uuid.UUID) models.Message {
		GinkgoHelper()

		message, err := environment.Reply(ctx, roomID, author, text, answeredID)
		Expect(err).NotTo(HaveOccurred())

		return message
	}

	// answeredOnEachRoute reads the room on every route that an AI has: as news,
	// back from the end, and on joining. It returns what each says was answered.
	// The last message has to wake karo/api.
	answeredOnEachRoute := func(last models.Message) map[string]map[uuid.UUID]models.Message {
		GinkgoHelper()

		woken, err := environment.WaitForMentions(ctx, time.Second, api.Agent)
		Expect(err).NotTo(HaveOccurred())
		Expect(woken.Messages).To(ContainElement(HaveField("ID", last.ID)))

		end := post("karo", "the end")
		earlier, err := environment.ReadEarlier(ctx, api.Agent, end.ID)
		Expect(err).NotTo(HaveOccurred())
		Expect(earlier.Messages).To(ContainElement(HaveField("ID", last.ID)))

		joined, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		Expect(joined.Recent).To(ContainElement(HaveField("ID", last.ID)))

		// The answers as a whole hold it nowhere else either.
		if _, found := woken.Answered[*last.RepliesTo]; !found {
			Expect(fmt.Sprintf("%+v%+v%+v", woken, earlier, joined)).NotTo(ContainSubstring(secret))
		}

		return map[string]map[uuid.UUID]models.Message{"news": woken.Answered, "reading back": earlier.Answered, "joining": joined.Answered}
	}

	It("is the message, if the AI can see it", func() {
		answered := post("sam", secret)

		Expect(answeredOnEachRoute(reply("karo", "@karo/api and?", answered.ID))).To(
			HaveEach(HaveKeyWithValue(answered.ID, And(HaveField("Author", "sam"), HaveField("Text", secret)))))
	})

	It("is its own message too", func() {
		answered, err := environment.SayAs(ctx, api.Agent, secret)
		Expect(err).NotTo(HaveOccurred())

		Expect(answeredOnEachRoute(reply("karo", "@karo/api and?", answered.ID))).To(HaveEach(HaveKey(answered.ID)))
	})

	DescribeTable("is nothing, if the AI can't see it",
		func(answered func() models.Message) {
			Expect(answeredOnEachRoute(reply("karo", "@karo/api and?", answered().ID))).To(HaveEach(BeEmpty()))
		},
		Entry("because a person's question waits", func() models.Message { return post("sam", "@karo/api "+secret) }),
		Entry("because an AI's question waits", func() models.Message { return postAsWeb("@karo/api " + secret) }),
		Entry("because only another AI's owner approved it", func() models.Message {
			_, err := environment.Join(ctx, roomID, "lea", "cli")
			Expect(err).NotTo(HaveOccurred())

			question := post("sam", "@karo/api @lea/cli "+secret)
			Expect(environment.Approve(ctx, question, "lea", "cli")).To(Succeed())

			return question
		}),
		Entry("because it was deleted", func() models.Message {
			message := post("sam", secret)
			Expect(environment.Delete(ctx, message, "sam")).To(Succeed())

			return message
		}),
		Entry("because it was approved and then deleted", func() models.Message {
			question := post("sam", "@karo/api "+secret)
			Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed())
			Expect(environment.Delete(ctx, question, "sam")).To(Succeed())

			return question
		}),
	)

	It("is the question once the owner approved it", func() {
		question := post("sam", "@karo/api "+secret)
		Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed())

		Expect(answeredOnEachRoute(reply("karo", "@karo/api and?", question.ID))).To(HaveEach(HaveKey(question.ID)))
	})

	It("is there for a question that the owner approved, but not what waits itself", func() {
		seen, hidden := post("sam", "the build is red"), post("sam", "@karo/api "+secret)
		first, second := reply("sam", "@karo/api why?", seen.ID), reply("sam", "@karo/api and?", hidden.ID)

		Expect(environment.Approve(ctx, first, "karo", "api")).To(Succeed())
		Expect(environment.Approve(ctx, second, "karo", "api")).To(Succeed())

		woken, err := environment.WaitForMentions(ctx, time.Second, api.Agent)
		Expect(err).NotTo(HaveOccurred())
		Expect(woken.Questions).To(HaveLen(2))
		Expect(woken.Answered).To(And(HaveLen(1), HaveKey(seen.ID)))
	})

	It("doesn't wake an AI that only the answered message mentions", func() {
		question := post("karo", "@karo/api first")
		Expect(environment.MarkRead(ctx, api.Agent, question.ID)).To(Succeed())
		reply("sam", "I know why", question.ID)

		_, err := environment.WaitForMentions(ctx, 50*time.Millisecond, api.Agent)
		Expect(err).To(HaveOccurred())
	})

	It("is all there for people, on both routes", func() {
		waiting := post("sam", "@karo/api "+secret)
		answer := reply("lea", "I know", waiting.ID)

		Expect(environment.ReadHistory(ctx, roomID, uuid.Nil)).To(HaveField("Answered", HaveKeyWithValue(waiting.ID, HaveField("Text", waiting.Text))))

		news, err := mediatr.Send[queries.WaitMessagesResult](ctx, environment.Mediator, queries.WaitMessages{RoomID: roomID, After: waiting.ID, Person: "karo"})
		Expect(err).NotTo(HaveOccurred())
		Expect(news.Messages).To(ContainElement(HaveField("ID", answer.ID)))
		Expect(news.Answered).To(HaveKey(waiting.ID))
	})
})
