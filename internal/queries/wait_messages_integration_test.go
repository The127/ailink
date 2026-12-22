//go:build integration

package queries_test

import (
	"ailink/internal/models"
	"ailink/internal/queries"
	"context"
	"time"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("waiting for messages", func() {
	wait := func(limit time.Duration, roomID, afterID int) (queries.WaitMessagesResult, error) {
		waiting, cancel := context.WithTimeout(ctx, limit)
		defer cancel()

		return mediatr.Send[queries.WaitMessagesResult](waiting, env.Mediator, queries.WaitMessages{RoomID: roomID, AfterID: afterID})
	}

	It("returns only the messages of that room", func() {
		login, err := env.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		upload, err := env.Room(ctx, "upload")
		Expect(err).NotTo(HaveOccurred())
		Expect(env.Say(ctx, upload, "sam", "elsewhere")).To(Succeed())
		Expect(env.Say(ctx, login, "sam", "here")).To(Succeed())

		result, err := wait(time.Second, login, 0)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Messages).To(HaveExactElements(HaveField("Text", "here")))
	})

	It("wakes on a post", func() {
		roomID, err := env.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())

		posting := time.AfterFunc(20*time.Millisecond, func() {
			defer GinkgoRecover()

			Expect(env.Say(ctx, roomID, "sam", "hi")).To(Succeed())
		})
		DeferCleanup(posting.Stop)

		result, err := wait(2*time.Second, roomID, 0)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Messages).To(HaveLen(1))
	})

	It("refuses a room that isn't there", func() {
		_, err := wait(time.Second, 42, 0)

		Expect(err).To(MatchError(models.ErrNoRoom))
	})
})
