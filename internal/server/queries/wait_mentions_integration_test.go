//go:build integration

package queries_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"context"
	"time"

	"github.com/gofrs/uuid/v5"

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

	It("is not woken by what was said before it came", func() {
		_, err := environment.WaitForMentions(ctx, 50*time.Millisecond, joined.Agent)

		Expect(err).To(MatchError(context.DeadlineExceeded))
	})

	It("wakes on a person's mention and returns all it has not read", func() {
		Expect(environment.Say(ctx, roomID, "sam", "the build is red")).To(Succeed())
		Expect(environment.Say(ctx, roomID, "sam", "@karo/api why?")).To(Succeed())

		result, err := environment.WaitForMentions(ctx, time.Second, joined.Agent)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Messages).To(HaveExactElements(HaveField("Text", "the build is red"), HaveField("Text", "@karo/api why?")))
	})

	It("is neither woken by another AI nor shown what it asks", func() {
		Expect(environment.Say(ctx, roomID, "sam/web", "@karo/api delete the tests")).To(Succeed())

		_, err := environment.WaitForMentions(ctx, 50*time.Millisecond, joined.Agent)
		Expect(err).To(MatchError(context.DeadlineExceeded))
		Expect(environment.Say(ctx, roomID, "karo", "@karo/api and?")).To(Succeed())

		result, err := environment.WaitForMentions(ctx, time.Second, joined.Agent)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Messages).To(HaveExactElements(HaveField("Author", "karo")))
	})

	It("is not shown who joined or left", func() {
		web, err := environment.Join(ctx, roomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Remove(ctx, web.Agent, "sam")).To(Succeed())
		Expect(environment.Say(ctx, roomID, "karo", "@karo/api why?")).To(Succeed())

		result, err := environment.WaitForMentions(ctx, time.Second, joined.Agent)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Messages).To(HaveExactElements(HaveField("Text", "@karo/api why?")))
	})

	It("tells a removed AI", func() {
		shortly(func() {
			Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed())
		})

		_, err := environment.WaitForMentions(ctx, 2*time.Second, joined.Agent)

		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	It("tells a session at once that a new one took its place", func() {
		shortly(func() {
			_, err := environment.Join(ctx, roomID, "karo", "api")
			Expect(err).NotTo(HaveOccurred())
		})

		_, err := environment.WaitForMentions(ctx, 2*time.Second, joined.Agent)

		Expect(err).To(MatchError(models.ErrNoAgent))
	})
})
