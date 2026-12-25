//go:build integration

package queries_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"context"
	"slices"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("listing the AIs of a room", func() {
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

	list := func() []queries.Presence {
		GinkgoHelper()

		result, err := mediatr.Send[queries.ListAgentsResult](ctx, environment.Mediator, queries.ListAgents{RoomID: roomID, Person: "karo"})
		Expect(err).NotTo(HaveOccurred())

		return result.Agents
	}
	// listen waits for mentions that don't come.
	listen := func(joined commands.JoinRoomResult) error {
		_, err := environment.WaitForMentions(ctx, 20*time.Millisecond, joined.Agent)
		return err
	}

	It("says which are listening", func() {
		before := list()

		Expect(listen(joined)).To(MatchError(context.DeadlineExceeded))

		after := list()

		Expect(before).To(HaveExactElements(HaveField("Connected", false)))
		Expect(after).To(HaveExactElements(HaveField("Connected", true)))
	})

	It("doesn't count a session that was replaced as listening", func() {
		_, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		Expect(listen(joined)).To(MatchError(models.ErrNoAgent))

		Expect(list()).To(HaveExactElements(HaveField("Connected", false)))
	})

	Describe("which messages they got", func() {
		// say posts a message by karo, whose messages don't have to wait for karo.
		say := func(text string) models.Message {
			GinkgoHelper()

			message, err := environment.Post(ctx, roomID, "karo", text)
			Expect(err).NotTo(HaveOccurred())

			return message
		}
		// wake waits for a mention that is there.
		wake := func(reader commands.JoinRoomResult) queries.WaitMentionsResult {
			GinkgoHelper()

			woken, err := environment.WaitForMentions(ctx, time.Second, reader.Agent)
			Expect(err).NotTo(HaveOccurred())

			return woken
		}
		// get waits for what is new and then asks for what comes after it, like ailink mcp does.
		get := func(reader commands.JoinRoomResult) {
			GinkgoHelper()

			woken := wake(reader)
			Expect(environment.MarkRead(ctx, reader.Agent, woken.Messages[len(woken.Messages)-1].ID)).To(Succeed())
		}
		answer := func(writer commands.JoinRoomResult) {
			GinkgoHelper()

			_, err := environment.SayAs(ctx, writer.Agent, "done")
			Expect(err).NotTo(HaveOccurred())
		}
		got := func(reader commands.JoinRoomResult) []uuid.UUID {
			GinkgoHelper()

			agents := list()
			index := slices.IndexFunc(agents, func(presence queries.Presence) bool { return presence.Agent.ID == reader.Agent.ID })
			Expect(index).NotTo(Equal(-1))

			return agents[index].GotMessageIDs
		}

		It("names a mention from when the session got it until the AI writes", func() {
			mention := say("@karo/api why?")

			wake(joined)
			Expect(got(joined)).To(BeEmpty(), "it hasn't asked for what comes after the mention")

			get(joined)
			Expect(got(joined)).To(Equal([]uuid.UUID{mention.ID}))

			answer(joined)
			Expect(got(joined)).To(BeEmpty())
		})

		It("names a choice that the owner clicked, until the AI writes", func() {
			question, err := environment.Ask(ctx, joined.Agent, "Which way?", "Retry", "Give up")
			Expect(err).NotTo(HaveOccurred())
			Expect(environment.Answer(ctx, question, "karo", "Retry")).To(Succeed())

			woken := wake(joined)

			get(joined)
			Expect(woken.Messages).To(HaveExactElements(HaveField("Answers", HaveValue(Equal(question.ID)))))
			Expect(got(joined)).To(Equal([]uuid.UUID{woken.Messages[0].ID}))

			answer(joined)
			Expect(got(joined)).To(BeEmpty())
		})

		It("names every mention before one answer, and nothing that didn't wake the AI", func() {
			first := say("@karo/api why?")

			get(joined)
			say("I mean the login")
			second := say("@karo/api and since when?")

			get(joined)

			Expect(got(joined)).To(Equal([]uuid.UUID{first.ID, second.ID}))

			answer(joined)
			Expect(got(joined)).To(BeEmpty())
		})

		It("names a mention that the session got after an answer to an earlier one", func() {
			say("@karo/api why?")
			get(joined)

			second := say("@karo/api and since when?")

			answer(joined)
			Expect(got(joined)).To(BeEmpty())

			get(joined)

			Expect(got(joined)).To(Equal([]uuid.UUID{second.ID}))
		})

		It("tells the AIs of one mention apart", func() {
			other, err := environment.Join(ctx, roomID, "karo", "web")
			Expect(err).NotTo(HaveOccurred())

			mention := say("@karo/api @karo/web why?")

			get(joined)
			Expect(got(joined)).To(Equal([]uuid.UUID{mention.ID}))
			Expect(got(other)).To(BeEmpty())

			get(other)
			answer(joined)
			Expect(got(joined)).To(BeEmpty())
			Expect(got(other)).To(Equal([]uuid.UUID{mention.ID}))
		})

		It("doesn't take a longer name for the AI", func() {
			_, err := environment.Join(ctx, roomID, "karo", "api-2")
			Expect(err).NotTo(HaveOccurred())

			say("@karo/api-2 why?")
			mention := say("@karo/api why?")

			get(joined)

			Expect(got(joined)).To(Equal([]uuid.UUID{mention.ID}))
		})

		It("names a question once its owner approved it and the session got that", func() {
			question, err := environment.Post(ctx, roomID, "sam", "@karo/api why?")
			Expect(err).NotTo(HaveOccurred())

			mention := say("@karo/api look at the log")

			get(joined)
			Expect(got(joined)).To(Equal([]uuid.UUID{mention.ID}), "the question still waits")

			Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed())
			Expect(got(joined)).To(Equal([]uuid.UUID{mention.ID}), "the session didn't get it yet")

			get(joined)
			Expect(got(joined)).To(Equal([]uuid.UUID{mention.ID, question.ID}))
		})

		It("names what another AI of the owner asked, but only if that went through without an approval", func() {
			web, err := environment.Join(ctx, roomID, "karo", "web")
			Expect(err).NotTo(HaveOccurred())
			waiting, err := environment.SayAs(ctx, web.Agent, "@karo/api why?")
			Expect(err).NotTo(HaveOccurred())
			Expect(environment.LetOwnAgentsTalk(ctx, "karo", true)).To(Succeed())
			letThrough, err := environment.SayAs(ctx, web.Agent, "@karo/api and since when?")
			Expect(err).NotTo(HaveOccurred())

			get(joined)
			Expect(got(joined)).To(Equal([]uuid.UUID{letThrough.ID}), "the first question still waits")

			Expect(environment.Approve(ctx, waiting, "karo", "api")).To(Succeed())
			get(joined)
			Expect(got(joined)).To(Equal([]uuid.UUID{letThrough.ID, waiting.ID}))

			answer(joined)
			Expect(got(joined)).To(BeEmpty())
		})

		It("leaves out what was deleted, also when it was approved", func() {
			mention := say("@karo/api why?")
			question, err := environment.Post(ctx, roomID, "sam", "@karo/api why?")
			Expect(err).NotTo(HaveOccurred())
			Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed())
			get(joined)
			Expect(got(joined)).To(HaveLen(2))

			Expect(environment.Delete(ctx, mention, "karo")).To(Succeed())
			Expect(environment.Delete(ctx, question, "sam")).To(Succeed())

			Expect(got(joined)).To(BeEmpty())
		})

		It("leaves out what was said before the AI joined", func() {
			say("@karo/late why?")

			late, err := environment.Join(ctx, roomID, "karo", "late")
			Expect(err).NotTo(HaveOccurred())

			mention := say("@karo/late are you there?")

			get(late)

			Expect(got(late)).To(Equal([]uuid.UUID{mention.ID}))
		})

		It("starts over with a new session", func() {
			say("@karo/api why?")
			get(joined)

			missed := say("@karo/api and since when?")

			replacement, err := environment.Join(ctx, roomID, "karo", "api")
			Expect(err).NotTo(HaveOccurred())
			wake(replacement)
			Expect(got(joined)).To(BeEmpty())

			get(replacement)
			Expect(got(joined)).To(Equal([]uuid.UUID{missed.ID}), "the old session got the first one, not this one")
		})

		It("names nothing while the session isn't connected", func() {
			mention := say("@karo/api why?")

			get(joined)

			environment.SetTime(integrationtest.Start.Add(time.Minute))
			Expect(list()).To(HaveExactElements(SatisfyAll(HaveField("Connected", false), HaveField("GotMessageIDs", BeEmpty()))))

			Expect(listen(joined)).To(MatchError(context.DeadlineExceeded))
			Expect(got(joined)).To(Equal([]uuid.UUID{mention.ID}))
		})

		It("gives up on an AI that doesn't answer, half an hour after it got the last mention", func() {
			mention := say("@karo/api why?")

			gotAt := integrationtest.Start.Add(2 * time.Hour)
			environment.SetTime(gotAt)
			get(joined)

			environment.SetTime(gotAt.Add(29 * time.Minute))
			// ailink mcp asks again and again after the same message.
			Expect(environment.MarkRead(ctx, joined.Agent, mention.ID)).To(Succeed())
			Expect(listen(joined)).To(MatchError(context.DeadlineExceeded))
			Expect(got(joined)).To(Equal([]uuid.UUID{mention.ID}))

			environment.SetTime(gotAt.Add(30 * time.Minute))
			Expect(listen(joined)).To(MatchError(context.DeadlineExceeded))
			Expect(got(joined)).To(BeEmpty())
		})
	})

	Describe("how many private messages are new", func() {
		// countsFor tells for each AI what the person sees.
		countsFor := func(person string) map[string]int {
			GinkgoHelper()

			result, err := mediatr.Send[queries.ListAgentsResult](ctx, environment.Mediator, queries.ListAgents{RoomID: roomID, Person: person})
			Expect(err).NotTo(HaveOccurred())

			counts := map[string]int{}
			for _, presence := range result.Agents {
				counts[presence.Agent.FullName()] = presence.UnreadPrivateCount
			}

			return counts
		}

		It("is told to the owner for each of their AIs, and to nobody else in the room", func() {
			web, err := environment.Join(ctx, roomID, "karo", "web")
			Expect(err).NotTo(HaveOccurred())
			samsWeb, err := environment.Join(ctx, roomID, "sam", "web")
			Expect(err).NotTo(HaveOccurred())

			for _, writing := range []models.Agent{joined.Agent, joined.Agent, web.Agent, samsWeb.Agent} {
				_, err := environment.SayPrivatelyAs(ctx, writing, "between us")
				Expect(err).NotTo(HaveOccurred())
			}

			Expect(countsFor("karo")).To(Equal(map[string]int{"karo/api": 2, "karo/web": 1, "sam/web": 0}))
			Expect(countsFor("sam")).To(Equal(map[string]int{"karo/api": 0, "karo/web": 0, "sam/web": 1}))
		})

		It("leaves out what the owner wrote, has read or deleted", func() {
			_, err := environment.SayPrivately(ctx, joined.Agent, "karo", "are you there?")
			Expect(err).NotTo(HaveOccurred())
			Expect(countsFor("karo")).To(HaveKeyWithValue("karo/api", 0))

			first, err := environment.SayPrivatelyAs(ctx, joined.Agent, "one")
			Expect(err).NotTo(HaveOccurred())
			second, err := environment.SayPrivatelyAs(ctx, joined.Agent, "two")
			Expect(err).NotTo(HaveOccurred())
			Expect(countsFor("karo")).To(HaveKeyWithValue("karo/api", 2))

			Expect(environment.MarkPrivateRead(ctx, joined.Agent, "karo", first.ID)).To(Succeed())
			Expect(countsFor("karo")).To(HaveKeyWithValue("karo/api", 1))

			Expect(environment.DeletePrivately(ctx, joined.Agent, "karo", second.ID)).To(Succeed())
			Expect(countsFor("karo")).To(HaveKeyWithValue("karo/api", 0))
		})

		It("leaves out what the same person's AI wrote in another room", func() {
			otherRoomID, err := environment.Room(ctx, "upload")
			Expect(err).NotTo(HaveOccurred())
			elsewhere, err := environment.Join(ctx, otherRoomID, "karo", "api")
			Expect(err).NotTo(HaveOccurred())
			_, err = environment.SayPrivatelyAs(ctx, elsewhere.Agent, "between us")
			Expect(err).NotTo(HaveOccurred())

			Expect(countsFor("karo")).To(Equal(map[string]int{"karo/api": 0}))
		})
	})

	It("refuses a room that isn't there", func() {
		_, err := mediatr.Send[queries.ListAgentsResult](ctx, environment.Mediator, queries.ListAgents{RoomID: uuid.Must(uuid.NewV7()), Person: "karo"})

		Expect(err).To(MatchError(models.ErrNoRoom))
	})
})
