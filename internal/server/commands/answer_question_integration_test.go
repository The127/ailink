//go:build integration

package commands_test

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

var _ = Describe("answering a question with a choice", func() {
	var (
		roomID   uuid.UUID
		api      commands.JoinRoomResult
		question models.Message
	)

	ask := func(agent models.Agent, text string) models.Message {
		GinkgoHelper()

		asked, err := environment.Ask(ctx, agent, text, "Retry the login", "Raise the limit")
		Expect(err).NotTo(HaveOccurred())

		return asked
	}
	answers := func() []models.Message {
		GinkgoHelper()

		var found []models.Message

		for _, message := range thread(roomID) {
			if message.Answers != nil {
				found = append(found, message)
			}
		}

		return found
	}
	expectNotWoken := func(agent models.Agent) {
		GinkgoHelper()

		_, err := environment.WaitForMentions(ctx, 50*time.Millisecond, agent)
		Expect(err).To(MatchError(context.DeadlineExceeded))
	}

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		api, err = environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		question = ask(api.Agent, "Which way?")
	})

	It("wakes the AI with its question and the choice", func() {
		Expect(environment.Answer(ctx, question, "karo", "Raise the limit")).To(Succeed())

		woken, err := environment.WaitForMentions(ctx, time.Second, api.Agent)

		Expect(err).NotTo(HaveOccurred())
		Expect(woken.Messages).To(HaveExactElements(And(
			HaveField("Author", "karo"), HaveField("Text", "@karo/api Raise the limit"),
			HaveField("Answers", HaveValue(Equal(question.ID))), HaveField("Choice", "Raise the limit"),
		)))
		Expect(woken.Questions).To(HaveKeyWithValue(question.ID, HaveField("Text", "Which way?")))
	})

	It("reaches a session that takes over after the answer", func() {
		Expect(environment.Answer(ctx, question, "karo", "Retry the login")).To(Succeed())

		again, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		woken, err := environment.WaitForMentions(ctx, time.Second, again.Agent)

		Expect(err).NotTo(HaveOccurred())
		Expect(again.Questions).To(HaveKey(question.ID))
		Expect(woken.Messages).To(HaveExactElements(HaveField("Choice", "Retry the login")))
		Expect(woken.Questions).To(HaveKeyWithValue(question.ID, HaveField("Text", "Which way?")))
	})

	It("reaches a session that took over before the answer", func() {
		again, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.Answer(ctx, question, "karo", "Retry the login")).To(Succeed())

		Expect(environment.WaitForMentions(ctx, time.Second, again.Agent)).To(HaveField("Questions", HaveKey(question.ID)))
	})

	It("doesn't show another AI a question that waits for its owner", func() {
		web, err := environment.Join(ctx, roomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Answer(ctx, ask(api.Agent, "@sam/web which way?"), "karo", "Retry the login")).To(Succeed())
		Expect(environment.Say(ctx, roomID, "sam", "@sam/web hi")).To(Succeed())

		woken, err := environment.WaitForMentions(ctx, time.Second, web.Agent)

		Expect(err).NotTo(HaveOccurred())
		Expect(woken.Messages).To(ContainElement(HaveField("Text", "@karo/api Retry the login")))
		Expect(woken.Messages).NotTo(ContainElement(HaveField("Text", "@sam/web which way?")))
		Expect(woken.Questions).To(BeEmpty())
	})

	DescribeTable("is refused",
		func(owner, choice string, refusal error) {
			_, err := environment.InvitePerson(ctx, roomID, "karo", owner)
			Expect(err).NotTo(HaveOccurred())

			Expect(environment.Answer(ctx, question, owner, choice)).To(MatchError(refusal))

			Expect(answers()).To(BeEmpty())
			expectNotWoken(api.Agent)
		},
		Entry("for another person", "sam", "Retry the login", models.ErrNotYourAI),
		Entry("for a name that starts the same", "kar", "Retry the login", models.ErrNotYourAI),
		Entry("for the AI itself", "karo/api", "Retry the login", models.ErrNotYourAI),
		Entry("for nobody", "", "Retry the login", models.ErrNotYourAI),
		Entry("for a choice that wasn't offered", "karo", "Delete everything", models.ErrNotOffered),
		Entry("for no choice", "karo", "", models.ErrNotOffered),
		Entry("for all choices in one", "karo", "Retry the login\nRaise the limit", models.ErrNotOffered),
	)

	It("is refused for a question in another room", func() {
		otherRoomID, err := environment.Room(ctx, "other", "sam")
		Expect(err).NotTo(HaveOccurred())

		elsewhere := question
		elsewhere.RoomID = otherRoomID

		Expect(environment.Answer(ctx, elsewhere, "karo", "Retry the login")).To(MatchError(models.ErrNoMessage))
	})

	It("is refused for messages without choices, also for an answer", func() {
		said, err := environment.SayAs(ctx, api.Agent, "Retry the login")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Answer(ctx, question, "karo", "Retry the login")).To(Succeed())

		for _, message := range append(answers(), said) {
			Expect(environment.Answer(ctx, message, "karo", "Retry the login")).To(MatchError(models.ErrNoChoices))
		}
	})

	It("is refused once the AI left, and works again when it is back", func() {
		Expect(environment.Remove(ctx, api.Agent, "karo")).To(Succeed())
		Expect(environment.Answer(ctx, question, "karo", "Retry the login")).To(MatchError(models.ErrNoAgent))

		_, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.Answer(ctx, question, "karo", "Retry the login")).To(Succeed())
	})

	It("can't be deleted alone, because the question would still show it", func() {
		Expect(environment.Answer(ctx, question, "karo", "Retry the login")).To(Succeed())

		Expect(environment.Delete(ctx, answers()[0], "karo")).To(MatchError(models.ErrNothingWritten))
	})

	It("stores nothing when the AI offers choices that could mislead", func() {
		before := thread(roomID)

		_, err := environment.Ask(ctx, api.Agent, "Which way?", "yes", "yes\u200b")

		Expect(err).To(MatchError(models.ErrBadChoices))
		Expect(thread(roomID)).To(Equal(before))
	})

	When("the question is deleted", func() {
		It("is refused", func() {
			Expect(environment.Delete(ctx, question, "karo")).To(Succeed())

			Expect(environment.Answer(ctx, question, "karo", "Retry the login")).To(MatchError(models.ErrNoChoices))
		})

		It("goes with it, before the AI has read it", func() {
			Expect(environment.Answer(ctx, question, "karo", "Retry the login")).To(Succeed())

			Expect(environment.Delete(ctx, question, "karo")).To(Succeed())

			Expect(answers()).To(HaveExactElements(And(HaveField("Deleted", true), HaveField("Text", ""), HaveField("Choice", ""))))
			expectNotWoken(api.Agent)
		})
	})

	Describe("at the same time", func() {
		It("happens once, also with different choices", func() {
			errs := integrationtest.AtOnce(10, func(index int) error {
				return environment.Answer(ctx, question, "karo", question.OfferedChoices()[index%2])
			})

			Expect(errs).To(integrationtest.HaveOneWinner(models.ErrAnswered))
			Expect(answers()).To(HaveLen(1))
		})

		It("leaves no choice behind when it gets in between a deletion", func() {
			environment.Meanwhile(func() {
				Expect(environment.Answer(ctx, question, "karo", "Retry the login")).To(Succeed())
			})

			Expect(environment.Delete(ctx, question, "karo")).To(Succeed())

			Expect(answers()).To(HaveExactElements(And(HaveField("Text", ""), HaveField("Choice", ""))))
			expectNotWoken(api.Agent)
		})

		It("leaves no choice behind, whoever is first", func() {
			for range 20 {
				asked := ask(api.Agent, "And now?")

				errs := integrationtest.AtOnce(6, func(index int) error {
					if index == 0 {
						return environment.Delete(ctx, asked, "karo")
					}

					return environment.Answer(ctx, asked, "karo", "Retry the login")
				})

				Expect(errs[0]).To(Succeed())
				Expect(errs[1:]).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrAnswered), MatchError(models.ErrNoChoices))))
			}

			Expect(answers()).To(HaveEach(And(HaveField("Text", ""), HaveField("Choice", ""))))
			expectNotWoken(api.Agent)
		})

		It("never comes after the AI was removed", func() {
			errs := integrationtest.AtOnce(6, func(index int) error {
				if index == 0 {
					return environment.Remove(ctx, api.Agent, "karo")
				}

				return environment.Answer(ctx, question, "karo", "Retry the login")
			})

			Expect(errs[0]).To(Succeed())
			Expect(errs[1:]).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrAnswered), MatchError(models.ErrNoAgent))))

			var answeredAt, leftAt int

			for _, message := range thread(roomID) {
				switch {
				case message.Answers != nil:
					answeredAt = message.Position
				case message.Event != nil && *message.Event == models.Left:
					leftAt = message.Position
				}
			}

			Expect(answeredAt).To(BeNumerically("<", leftAt))
		})
	})
})
