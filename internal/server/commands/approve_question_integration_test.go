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

var _ = Describe("approving an AI's question", func() {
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

		roomID, err = environment.Room(ctx, "login")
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
		Expect(environment.Say(ctx, roomID, "sam", "@karo/api hello")).To(Succeed())

		seen, err := environment.WaitForMentions(ctx, time.Second, api.Agent)
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.MarkRead(ctx, api.Agent, seen.Messages[len(seen.Messages)-1].ID)).To(Succeed())

		_, err = approve("karo", "api", questionID)
		Expect(err).NotTo(HaveOccurred())
		woken, err := environment.WaitForMentions(ctx, time.Second, api.Agent)

		Expect(err).NotTo(HaveOccurred())
		Expect(woken.Questions).To(HaveKey(questionID))
	})

	It("is only the owner's to give", func() {
		_, err := approve("sam", "api", questionID)

		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	It("is refused for a person's message", func() {
		said, err := mediatr.Send[commands.PostMessageResult](ctx, environment.Mediator,
			commands.PostMessage{RoomID: roomID, Author: "sam", Text: "@karo/api hi"})
		Expect(err).NotTo(HaveOccurred())

		_, err = approve("karo", "api", said.Message.ID)

		Expect(err).To(MatchError(models.ErrNoQuestion))
	})

	It("is refused for a message that doesn't ask that AI", func() {
		_, err := approve("karo", "api", ask(web, "the build is red"))

		Expect(err).To(MatchError(models.ErrNoQuestion))
	})

	It("is refused for a question from another room", func() {
		other, err := environment.Room(ctx, "other")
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
		Expect(happened(roomID)).To(Equal([]string{
			"karo/api joined", "sam/web joined", "sam/web: @karo/api what does the server log?",
			"karo joined", "karo: Approved: @karo/api may reply to sam/web.",
		}))
	})
})
