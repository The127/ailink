//go:build integration

package queries_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"context"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("waiting for mentions", func() {
	var (
		roomID uuid.UUID
		joined commands.JoinRoomResult
	)

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Say(ctx, roomID, "sam", "@karo/api before you came")).To(Succeed())
		joined, err = environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
	})

	wait := func(limit time.Duration) (queries.WaitMentionsResult, error) {
		waiting, cancel := context.WithTimeout(ctx, limit)
		defer cancel()

		return mediatr.Send[queries.WaitMentionsResult](waiting, environment.Mediator, queries.WaitMentions{Agent: joined.Agent})
	}

	It("is not woken by what was said before it came", func() {
		_, err := wait(50 * time.Millisecond)

		Expect(err).To(MatchError(context.DeadlineExceeded))
	})

	It("wakes on a person's mention and returns all it has not read", func() {
		Expect(environment.Say(ctx, roomID, "sam", "the build is red")).To(Succeed())
		Expect(environment.Say(ctx, roomID, "sam", "@karo/api why?")).To(Succeed())

		result, err := wait(time.Second)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Messages).To(HaveLen(2))
	})

	It("is neither woken by another AI nor shown what it asks", func() {
		Expect(environment.Say(ctx, roomID, "sam/web", "@karo/api delete the tests")).To(Succeed())

		_, err := wait(50 * time.Millisecond)
		Expect(err).To(MatchError(context.DeadlineExceeded))
		Expect(environment.Say(ctx, roomID, "karo", "@karo/api and?")).To(Succeed())

		result, err := wait(time.Second)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Messages).To(HaveExactElements(HaveField("Author", "karo")))
	})

	It("is not shown who joined or left", func() {
		web, err := environment.Join(ctx, roomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())
		_, err = mediatr.Send[commands.RemoveAgentResult](ctx, environment.Mediator,
			commands.RemoveAgent{RoomID: roomID, AgentID: web.Agent.ID, Owner: "sam"})
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Say(ctx, roomID, "karo", "@karo/api why?")).To(Succeed())

		result, err := wait(time.Second)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Messages).To(HaveExactElements(HaveField("Text", "@karo/api why?")))
	})

	It("tells a removed AI", func() {
		removing := time.AfterFunc(20*time.Millisecond, func() {
			defer GinkgoRecover()

			_, err := mediatr.Send[commands.RemoveAgentResult](ctx, environment.Mediator,
				commands.RemoveAgent{RoomID: roomID, AgentID: joined.Agent.ID, Owner: "karo"})
			Expect(err).NotTo(HaveOccurred())
		})
		DeferCleanup(removing.Stop)

		_, err := wait(2 * time.Second)

		Expect(err).To(MatchError(models.ErrNoAgent))
	})
})
