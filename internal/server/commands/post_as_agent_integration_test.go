//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"slices"
	"time"

	"github.com/gofrs/uuid/v5"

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

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		joined, err = environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
	})

	post := func() (models.Message, error) {
		return environment.SayAs(ctx, joined.Agent, "on it")
	}

	It("signs the message with the AI's full name", func() {
		Expect(post()).To(HaveField("Author", "karo/api"))
	})

	It("keeps what its session reads while it posts", func() {
		first, err := environment.Post(ctx, roomID, "karo", "@karo/api why?")
		Expect(err).NotTo(HaveOccurred())
		second, err := environment.Post(ctx, roomID, "karo", "@karo/api and since when?")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.MarkRead(ctx, joined.Agent, first.ID)).To(Succeed())

		errs := integrationtest.AtOnce(20, func(index int) error {
			if index == 10 {
				return environment.MarkRead(ctx, joined.Agent, second.ID)
			}

			_, err := post()

			return err
		})

		Expect(errs).To(HaveEach(Succeed()))
		Expect(environment.FindAgent(ctx, joined.Token)).To(HaveField("Session.Row", SatisfyAll(
			HaveField("LastReadPosition", second.Position),
			// Which one it is depends on whether a post came after the reading.
			HaveField("AnsweredPosition", BeElementOf(first.Position, second.Position)),
		)))

		Expect(post()).Error().NotTo(HaveOccurred())
		Expect(environment.FindAgent(ctx, joined.Token)).To(HaveField("Session.Row.AnsweredPosition", second.Position))
	})

	It("is refused once the AI was removed", func() {
		Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed())

		_, err := post()

		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	It("is refused when its owner is away, also if its token was checked before", func() {
		environment.SetTime(integrationtest.Start.Add(integrationtest.OwnerLimit + 24*time.Hour))

		_, err := post()

		Expect(err).To(MatchError(models.ErrOwnerAway))
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"karo/api joined"}))
	})

	It("says nothing anymore after it was removed, also when both happen at once", func() {
		errs := integrationtest.AtOnce(20, func(index int) error {
			if index == 10 {
				return environment.Remove(ctx, joined.Agent, "karo")
			}

			_, err := post()

			return err
		})

		Expect(errs[10]).To(Succeed())
		Expect(errs).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrNoAgent))))

		lines := happenedSince(peopleCame, roomID)
		Expect(lines[len(lines)-1]).To(Equal("karo/api left"))
		// Besides the removal, each success is one message.
		Expect(lines).To(HaveLen(succeeded(errs) + 1))
	})

	It("is refused once a new session took its place, also when both happen at once", func() {
		errs := integrationtest.AtOnce(20, func(index int) error {
			if index == 10 {
				_, err := environment.Join(ctx, roomID, "karo", "api")
				return err
			}

			_, err := post()

			return err
		})
		_, late := post()

		Expect(errs[10]).To(Succeed())
		Expect(errs).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrNoAgent))))
		Expect(late).To(MatchError(models.ErrNoAgent))
		Expect(happenedSince(peopleCame, roomID)).To(HaveLen(succeeded(errs)))
	})

	It("keeps every message when the AI posts many at once", func() {
		errs := integrationtest.AtOnce(20, func(int) error {
			_, err := post()
			return err
		})

		Expect(errs).To(HaveEach(Succeed()))

		lines := happenedSince(peopleCame, roomID)
		Expect(lines).To(HaveLen(21))
		Expect(lines[0]).To(Equal("karo/api joined"))
		Expect(lines[1:]).To(HaveEach("karo/api: on it"))
	})

	Describe("a reply", func() {
		ask := func(author, text string) models.Message {
			GinkgoHelper()

			question, err := environment.Post(ctx, roomID, author, text)
			Expect(err).NotTo(HaveOccurred())

			return question
		}
		reply := func(answeredID uuid.UUID) error {
			_, err := environment.ReplyAs(ctx, joined.Agent, "on it", answeredID)
			return err
		}

		It("names the message that it answers", func() {
			question := ask("karo", "@karo/api why?")

			Expect(environment.ReplyAs(ctx, joined.Agent, "on it", question.ID)).To(HaveField("RepliesTo", HaveValue(Equal(question.ID))))
		})

		It("can answer what waited for the owner only after the approval", func() {
			question := ask("sam", "@karo/api why?")
			Expect(reply(question.ID)).To(Equal(models.ErrNoMessage))

			Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed())

			Expect(reply(question.ID)).To(Succeed())
		})

		It("is refused in the same way for everything else that the AI can't see", func() {
			otherRoomID, err := environment.Room(ctx, "other", "sam")
			Expect(err).NotTo(HaveOccurred())
			elsewhere, err := environment.Post(ctx, otherRoomID, "sam", "why?")
			Expect(err).NotTo(HaveOccurred())

			deleted := ask("sam", "why?")
			Expect(environment.Delete(ctx, deleted, "sam")).To(Succeed())

			for _, answeredID := range []uuid.UUID{elsewhere.ID, deleted.ID, uuid.Must(uuid.NewV7()), thread(roomID)[0].ID} {
				Expect(reply(answeredID)).To(Equal(models.ErrNoMessage))
			}
		})

		It("is either refused or kept without the text when the message is deleted at that moment", func() {
			question := ask("sam", "why?")

			errs := integrationtest.AtOnce(20, func(index int) error {
				if index == 10 {
					return environment.Delete(ctx, question, "sam")
				}

				return reply(question.ID)
			})

			Expect(errs[10]).NotTo(HaveOccurred())
			Expect(errs).To(HaveEach(Or(BeNil(), Equal(models.ErrNoMessage))))

			history, err := environment.ReadHistory(ctx, roomID, uuid.Nil)
			Expect(err).NotTo(HaveOccurred())

			replies := slices.DeleteFunc(history.Messages, func(message models.Message) bool { return message.RepliesTo == nil })
			Expect(replies).To(HaveLen(succeeded(errs) - 1))

			if len(replies) > 0 {
				Expect(history.Answered).To(HaveKeyWithValue(question.ID, HaveField("Text", "")))
			}
		})

		It("can answer the owner's choice, and loses its text with the question", func() {
			question, err := environment.Ask(ctx, joined.Agent, "Which way?", "Retry", "Give up")
			Expect(err).NotTo(HaveOccurred())
			Expect(environment.Answer(ctx, question, "karo", "Retry")).To(Succeed())

			history, err := environment.ReadHistory(ctx, roomID, uuid.Nil)
			Expect(err).NotTo(HaveOccurred())

			answer := history.Messages[len(history.Messages)-1]
			Expect(reply(answer.ID)).To(Succeed())
			Expect(environment.Delete(ctx, question, "karo")).To(Succeed())

			Expect(environment.ReadHistory(ctx, roomID, uuid.Nil)).To(
				HaveField("Answered", HaveKeyWithValue(answer.ID, HaveField("Text", ""))))
		})
	})
})

func succeeded(errs []error) int {
	count := 0

	for _, err := range errs {
		if err == nil {
			count++
		}
	}

	return count
}
