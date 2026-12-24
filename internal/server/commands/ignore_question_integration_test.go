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

var _ = Describe("ignoring a question", func() {
	var (
		roomID   uuid.UUID
		api, web commands.JoinRoomResult
		question models.Message
	)

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		api, err = environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		web, err = environment.Join(ctx, roomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())
		question, err = environment.SayAs(ctx, web.Agent, "@karo/api what does the server log?")
		Expect(err).NotTo(HaveOccurred())
	})

	It("tells neither the room nor the AI", func() {
		before := happened(roomID)

		Expect(environment.Ignore(ctx, question, "karo", "api")).To(Succeed())

		Expect(happened(roomID)).To(Equal(before))

		_, err := environment.WaitForMentions(ctx, 200*time.Millisecond, api.Agent)
		Expect(err).To(MatchError(context.DeadlineExceeded))
	})

	It("is only the owner's to do", func() {
		Expect(environment.Ignore(ctx, question, "sam", "api")).To(MatchError(models.ErrNoAgent))
		Expect(environment.OpenQuestions(ctx, "karo")).To(HaveLen(1))
	})

	It("is refused for a message that doesn't ask that AI", func() {
		statement, err := environment.SayAs(ctx, web.Agent, "the build is red")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.Ignore(ctx, statement, "karo", "api")).To(MatchError(models.ErrNoQuestion))
	})

	It("keeps a person's message from the AI and tells nobody", func() {
		asked, err := environment.Post(ctx, roomID, "sam", "@karo/api why?")
		Expect(err).NotTo(HaveOccurred())

		before := happened(roomID)

		Expect(environment.Ignore(ctx, asked, "karo", "api")).To(Succeed())

		Expect(happened(roomID)).To(Equal(before))
		Expect(environment.OpenQuestions(ctx, "karo")).To(HaveExactElements(HaveField("MessageID", question.ID)))
		Expect(environment.Say(ctx, roomID, "karo", "@karo/api hi")).To(Succeed())
		Expect(environment.WaitForMentions(ctx, time.Second, api.Agent)).To(HaveField("Messages", HaveExactElements(HaveField("Text", "@karo/api hi"))))
	})

	It("can be followed by an approval", func() {
		Expect(environment.Ignore(ctx, question, "karo", "api")).To(Succeed())
		Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed())

		Expect(environment.WaitForMentions(ctx, time.Second, api.Agent)).To(HaveField("Questions", HaveKey(question.ID)))
	})

	It("works when it is done many times at once", func() {
		errs := integrationtest.AtOnce(10, func(int) error { return environment.Ignore(ctx, question, "karo", "api") })

		Expect(errs).To(HaveEach(Succeed()))
		Expect(environment.DB.Source[models.IgnoredQuestion]().CountRows(ctx)).To(BeEquivalentTo(1))
	})
})
