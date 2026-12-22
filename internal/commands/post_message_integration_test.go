//go:build integration

package commands_test

import (
	"ailink/internal/commands"
	"ailink/internal/models"
	"ailink/internal/queries"
	"sync"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("posting a message", func() {
	thread := func(roomID int) []models.Message {
		result, err := mediatr.Send[queries.WaitMessagesResult](ctx, env.Mediator, queries.WaitMessages{RoomID: roomID})
		Expect(err).NotTo(HaveOccurred())

		return result.Messages
	}

	It("is refused for a room that isn't there", func() {
		Expect(env.Say(ctx, 42, "sam", "hello?")).To(MatchError(models.ErrNoRoom))
	})

	It("keeps every message when many are posted at once", func() {
		roomID, err := env.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())

		var posts sync.WaitGroup
		for range 30 {
			posts.Go(func() {
				defer GinkgoRecover()

				_, err := mediatr.Send[commands.PostMessageResult](ctx, env.Mediator, commands.PostMessage{RoomID: roomID, Author: "sam", Text: "x"})
				Expect(err).NotTo(HaveOccurred())
			})
		}

		posts.Wait()

		ids := map[int]bool{}
		for _, message := range thread(roomID) {
			ids[message.ID] = true
		}

		Expect(ids).To(HaveLen(30))
	})
})
