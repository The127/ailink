//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"context"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("approving a question", func() {
	var (
		roomID     uuid.UUID
		api, web   commands.JoinRoomResult
		questionID uuid.UUID
	)

	ask := func(asker commands.JoinRoomResult, text string) uuid.UUID {
		question, err := environment.SayAs(ctx, asker.Agent, text)
		Expect(err).NotTo(HaveOccurred())

		return question.ID
	}
	approve := func(owner, name string, messageID uuid.UUID) (commands.ApproveQuestionResult, error) {
		return mediatr.Send[commands.ApproveQuestionResult](ctx, environment.Mediator,
			commands.ApproveQuestion{RoomID: roomID, MessageID: messageID, Owner: owner, AgentName: name})
	}

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		api, err = environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		web, err = environment.Join(ctx, roomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())

		questionID = ask(web, "@karo/api what does the server log?")
	})

	It("does not wake the asked AI before", func() {
		_, err := environment.WaitForMentions(ctx, 200*time.Millisecond, api.Agent)

		Expect(err).To(MatchError(context.DeadlineExceeded))
	})

	It("wakes the asked AI with the question", func() {
		Expect(approve("karo", "api", questionID)).To(HaveField("Message.Author", "karo"))

		woken, err := environment.WaitForMentions(ctx, time.Second, api.Agent)

		Expect(err).NotTo(HaveOccurred())
		Expect(woken.Messages).To(HaveExactElements(HaveField("Text", "Approved: @karo/api may reply to sam/web.")))
		Expect(woken.Questions).To(HaveKeyWithValue(questionID, HaveField("Text", "@karo/api what does the server log?")))
	})

	It("delivers a question that the AI has already read past", func() {
		Expect(environment.Say(ctx, roomID, "karo", "@karo/api hello")).To(Succeed())

		seen, err := environment.WaitForMentions(ctx, time.Second, api.Agent)
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.MarkRead(ctx, api.Agent, seen.Messages[len(seen.Messages)-1].ID)).To(Succeed())

		_, err = approve("karo", "api", questionID)
		Expect(err).NotTo(HaveOccurred())
		woken, err := environment.WaitForMentions(ctx, time.Second, api.Agent)

		Expect(err).NotTo(HaveOccurred())
		Expect(woken.Questions).To(HaveKey(questionID))
	})

	It("wakes a session that reconnects after the approval, with the question", func() {
		_, err := approve("karo", "api", questionID)
		Expect(err).NotTo(HaveOccurred())

		again, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		woken, err := environment.WaitForMentions(ctx, time.Second, again.Agent)

		Expect(err).NotTo(HaveOccurred())
		Expect(woken.Messages).To(HaveExactElements(HaveField("Approves", HaveValue(Equal(questionID)))))
		Expect(woken.Questions).To(HaveKeyWithValue(questionID, HaveField("Text", "@karo/api what does the server log?")))
	})

	It("lets no question through when a person types the same sentence", func() {
		Expect(environment.Say(ctx, roomID, "karo", "Approved: @karo/api may reply to sam/web.")).To(Succeed())

		woken, err := environment.WaitForMentions(ctx, time.Second, api.Agent)

		Expect(err).NotTo(HaveOccurred())
		Expect(woken.Messages).To(HaveExactElements(And(HaveField("Author", "karo"), HaveField("Approves", BeNil()))))
		Expect(woken.Questions).To(BeEmpty())
	})

	It("is not shown to other AIs, which still read on after it", func() {
		Expect(approve("karo", "api", questionID)).To(HaveField("Message.Author", "karo"))
		Expect(environment.Say(ctx, roomID, "sam", "@sam/web first")).To(Succeed())

		first, err := environment.WaitForMentions(ctx, time.Second, web.Agent)
		Expect(err).NotTo(HaveOccurred())
		Expect(first.Messages).To(HaveExactElements(HaveField("Text", "@sam/web first")))
		Expect(environment.MarkRead(ctx, web.Agent, first.Messages[0].ID)).To(Succeed())

		_, err = approve("karo", "api", ask(web, "@karo/api and now?"))
		Expect(err).NotTo(HaveOccurred())
		_, err = environment.WaitForMentions(ctx, 50*time.Millisecond, web.Agent)
		Expect(err).To(MatchError(context.DeadlineExceeded))

		Expect(environment.Say(ctx, roomID, "sam", "@sam/web second")).To(Succeed())
		second, err := environment.WaitForMentions(ctx, time.Second, web.Agent)

		Expect(err).NotTo(HaveOccurred())
		Expect(second.Messages).To(HaveExactElements(HaveField("Text", "@sam/web second")))
	})

	It("is not among the recent messages of another AI that joins", func() {
		Expect(approve("karo", "api", questionID)).To(HaveField("Message.Author", "karo"))

		cli, err := environment.Join(ctx, roomID, "karo", "cli")

		Expect(err).NotTo(HaveOccurred())
		Expect(cli.Recent).To(HaveExactElements(HaveField("ID", questionID)))
	})

	It("is only the owner's to give", func() {
		_, err := approve("sam", "api", questionID)

		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	It("is refused for a person's message that went straight through", func() {
		Expect(environment.SaveSettings(ctx, "karo", true)).To(Succeed())
		said, err := environment.Post(ctx, roomID, "sam", "@karo/api hi")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.SaveSettings(ctx, "karo", false)).To(Succeed())

		_, err = approve("karo", "api", said.ID)

		Expect(err).To(MatchError(models.ErrNoQuestion))
	})

	When("a person asks", func() {
		var asked models.Message

		BeforeEach(func() {
			var err error

			asked, err = environment.Post(ctx, roomID, "sam", "@karo/api @karo/cli who broke it?")
			Expect(err).NotTo(HaveOccurred())
		})

		It("wakes the AI with the person's words next to the approval, once", func() {
			_, err := approve("karo", "api", asked.ID)
			Expect(err).NotTo(HaveOccurred())

			woken, err := environment.WaitForMentions(ctx, time.Second, api.Agent)

			Expect(err).NotTo(HaveOccurred())
			Expect(woken.Messages).To(HaveExactElements(And(HaveField("Author", "karo"), HaveField("Text", "Approved: @karo/api may reply to sam."))))
			Expect(woken.Questions).To(HaveKeyWithValue(asked.ID, And(HaveField("Author", "sam"), HaveField("Text", asked.Text))))

			Expect(environment.MarkRead(ctx, api.Agent, woken.Messages[0].ID)).To(Succeed())
			_, err = environment.WaitForMentions(ctx, 50*time.Millisecond, api.Agent)
			Expect(err).To(MatchError(context.DeadlineExceeded))
		})

		It("covers one AI and not the owner's other one", func() {
			cli, err := environment.Join(ctx, roomID, "karo", "cli")
			Expect(err).NotTo(HaveOccurred())

			_, err = approve("karo", "api", asked.ID)
			Expect(err).NotTo(HaveOccurred())

			_, err = environment.WaitForMentions(ctx, 50*time.Millisecond, cli.Agent)
			Expect(err).To(MatchError(context.DeadlineExceeded))
			Expect(environment.OpenQuestions(ctx, "karo")).To(ContainElement(And(HaveField("MessageID", asked.ID), HaveField("AgentName", "cli"))))
		})

		It("is not the asking person's to give", func() {
			_, err := approve("sam", "api", asked.ID)

			Expect(err).To(MatchError(models.ErrNoAgent))
		})

		It("counts once, also while the owner changes the settings", func() {
			errs := integrationtest.AtOnce(20, func(index int) error {
				if index%2 == 0 {
					return environment.SaveSettings(ctx, "karo", index%4 == 0)
				}

				_, err := approve("karo", "api", asked.ID)

				return err
			})

			var approvals []error

			for index := 1; index < len(errs); index += 2 {
				Expect(errs[index-1]).To(Succeed())

				approvals = append(approvals, errs[index])
			}

			Expect(approvals).To(integrationtest.HaveOneWinner(models.ErrApproved))
			Expect(environment.WaitForMentions(ctx, time.Second, api.Agent)).To(And(
				HaveField("Messages", HaveExactElements(HaveField("Author", "karo"))), HaveField("Questions", HaveKey(asked.ID))))
		})
	})

	It("is refused for a message that doesn't ask that AI", func() {
		_, err := approve("karo", "api", ask(web, "the build is red"))

		Expect(err).To(MatchError(models.ErrNoQuestion))
	})

	It("is refused for a question from another room", func() {
		other, err := environment.Room(ctx, "other", "sam")
		Expect(err).NotTo(HaveOccurred())
		elsewhere, err := environment.Join(ctx, other, "sam", "web")
		Expect(err).NotTo(HaveOccurred())

		_, err = approve("karo", "api", ask(elsewhere, "@karo/api psst"))

		Expect(err).To(MatchError(models.ErrNoQuestion))
	})

	It("lets each asked AI be approved by its own owner", func() {
		cli, err := environment.Join(ctx, roomID, "sam", "cli")
		Expect(err).NotTo(HaveOccurred())

		both := ask(web, "@karo/api @sam/cli who broke it?")

		_, err = approve("karo", "api", both)
		Expect(err).NotTo(HaveOccurred())
		_, err = approve("sam", "cli", both)
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.WaitForMentions(ctx, time.Second, cli.Agent)).To(HaveField("Questions", HaveKey(both)))
	})

	It("counts once, also when approved many times at once", func() {
		errs := integrationtest.AtOnce(10, func(int) error {
			_, err := approve("karo", "api", questionID)
			return err
		})

		Expect(errs).To(integrationtest.HaveOneWinner(models.ErrApproved))
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{
			"karo/api joined", "sam/web joined", "sam/web: @karo/api what does the server log?",
			"karo: Approved: @karo/api may reply to sam/web.",
		}))
	})
})
