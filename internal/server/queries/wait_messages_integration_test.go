//go:build integration

package queries_test

import (
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"context"
	"sync"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("waiting for messages", func() {
	wait := func(limit time.Duration, roomID, afterID uuid.UUID) (queries.WaitMessagesResult, error) {
		waiting, cancel := context.WithTimeout(ctx, limit)
		defer cancel()

		return mediatr.Send[queries.WaitMessagesResult](waiting, environment.Mediator, queries.WaitMessages{RoomID: roomID, After: afterID})
	}

	It("returns only the messages of that room", func() {
		login, err := environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		upload, err := environment.Room(ctx, "upload")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Say(ctx, upload, "sam", "elsewhere")).To(Succeed())
		Expect(environment.Say(ctx, login, "sam", "here")).To(Succeed())

		result, err := wait(time.Second, login, uuid.Nil)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Messages).To(HaveExactElements(HaveField("Event", HaveValue(Equal(models.Joined))), HaveField("Text", "here")))
	})

	It("wakes on a post", func() {
		roomID, err := environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())

		posting := time.AfterFunc(20*time.Millisecond, func() {
			defer GinkgoRecover()

			Expect(environment.Say(ctx, roomID, "sam", "hi")).To(Succeed())
		})
		DeferCleanup(posting.Stop)

		result, err := wait(2*time.Second, roomID, uuid.Nil)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Messages).To(HaveLen(2))
	})

	It("lets a reader miss nothing when many post at once", func() {
		roomID, err := environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())

		var posts sync.WaitGroup
		for range 50 {
			posts.Go(func() {
				defer GinkgoRecover()

				Expect(environment.Say(ctx, roomID, "sam", "hi")).To(Succeed())
			})
		}

		seen := map[uuid.UUID]bool{}
		last := uuid.Nil

		// 50 messages, and the event that sam joined.
		for len(seen) < 51 {
			result, err := wait(2*time.Second, roomID, last)
			Expect(err).NotTo(HaveOccurred(), "read %d of 51", len(seen))

			for _, message := range result.Messages {
				seen[message.ID] = true
				last = message.ID
			}
		}

		posts.Wait()
	})

	It("refuses to read on from a message of another room", func() {
		login, err := environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		upload, err := environment.Room(ctx, "upload")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Say(ctx, upload, "sam", "elsewhere")).To(Succeed())
		elsewhere, err := wait(time.Second, upload, uuid.Nil)
		Expect(err).NotTo(HaveOccurred())

		_, err = wait(time.Second, login, elsewhere.Messages[0].ID)

		Expect(err).To(MatchError(models.ErrNoMessage))
	})

	It("refuses a room that isn't there", func() {
		_, err := wait(time.Second, uuid.Must(uuid.NewV7()), uuid.Nil)

		Expect(err).To(MatchError(models.ErrNoRoom))
	})
})
