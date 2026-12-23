//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"sync"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("posting a message", func() {
	It("is refused for a room that isn't there", func() {
		Expect(environment.Say(ctx, uuid.Must(uuid.NewV7()), "sam", "hello?")).To(MatchError(models.ErrNoRoom))
	})

	It("keeps every message when many are posted at once", func() {
		roomID, err := environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())

		var posts sync.WaitGroup
		for range 30 {
			posts.Go(func() {
				defer GinkgoRecover()

				_, err := mediatr.Send[commands.PostMessageResult](ctx, environment.Mediator, commands.PostMessage{RoomID: roomID, Author: "sam", Text: "x"})
				Expect(err).NotTo(HaveOccurred())
			})
		}

		posts.Wait()

		seenIDs := map[uuid.UUID]bool{}

		for _, message := range thread(roomID) {
			if message.Event == nil {
				seenIDs[message.ID] = true
			}
		}

		Expect(seenIDs).To(HaveLen(30))
	})

	It("records before the first message that the person joined", func() {
		roomID, err := environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.Say(ctx, roomID, "sam", "hi")).To(Succeed())
		Expect(environment.Say(ctx, roomID, "sam", "anyone?")).To(Succeed())

		Expect(happened(roomID)).To(Equal([]string{"sam joined", "sam: hi", "sam: anyone?"}))
	})

	It("records it for each room", func() {
		first, err := environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		second, err := environment.Room(ctx, "upload")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.Say(ctx, first, "sam", "hi")).To(Succeed())
		Expect(environment.Say(ctx, second, "sam", "hi")).To(Succeed())

		Expect(happened(second)).To(Equal([]string{"sam joined", "sam: hi"}))
	})

	It("records one join when a person's first messages race", func() {
		roomID, err := environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())

		var posts sync.WaitGroup
		for range 30 {
			posts.Go(func() {
				defer GinkgoRecover()

				Expect(environment.Say(ctx, roomID, "sam", "x")).To(Succeed())
			})
		}

		posts.Wait()

		lines := happened(roomID)
		Expect(lines).To(HaveLen(31))
		Expect(lines[0]).To(Equal("sam joined"))
		Expect(lines[1:]).To(HaveEach("sam: x"))
	})
})
