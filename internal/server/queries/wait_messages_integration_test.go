//go:build integration

package queries_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"fmt"
	"strconv"
	"time"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"
)

var _ = Describe("waiting for messages", func() {
	var roomID uuid.UUID

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
	})

	joined := func(person string) types.GomegaMatcher {
		return And(HaveField("Author", person), HaveField("Event", HaveValue(Equal(models.Joined))))
	}

	It("returns only the messages of that room", func() {
		otherRoomID, err := environment.Room(ctx, "upload", "sam")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Say(ctx, otherRoomID, "sam", "elsewhere")).To(Succeed())
		Expect(environment.Say(ctx, roomID, "sam", "here")).To(Succeed())

		messages, err := environment.WaitForMessages(ctx, time.Second, roomID, uuid.Nil)

		Expect(err).NotTo(HaveOccurred())
		Expect(messages).To(HaveExactElements(joined("karo"), joined("sam"), HaveField("Text", "here")))
	})

	It("wakes on a post", func() {
		before, err := environment.WaitForMessages(ctx, time.Second, roomID, uuid.Nil)
		Expect(err).NotTo(HaveOccurred())

		shortly(func() {
			Expect(environment.Say(ctx, roomID, "sam", "hi")).To(Succeed())
		})

		messages, err := environment.WaitForMessages(ctx, 2*time.Second, roomID, before[len(before)-1].ID)

		Expect(err).NotTo(HaveOccurred())
		Expect(messages).To(HaveExactElements(HaveField("Text", "hi")))
	})

	It("tells someone who is removed while they wait nothing of what is said afterwards", func() {
		sam, err := environment.Member(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())
		before, err := environment.WaitForMessages(ctx, time.Second, roomID, uuid.Nil)
		Expect(err).NotTo(HaveOccurred())

		shortly(func() {
			Expect(environment.RemoveMember(ctx, sam, "karo")).To(Succeed())
			Expect(environment.Say(ctx, roomID, "karo", "now that sam is gone")).To(Succeed())
		})

		messages, err := environment.WaitForMessagesAs(ctx, 5*time.Second, "sam", roomID, before[len(before)-1].ID)

		Expect(err).To(MatchError(models.ErrNoRoom))
		Expect(messages).To(BeEmpty())
	})

	It("lets a reader miss nothing when many post at once", func() {
		posted := make(chan []error, 1)

		go func() {
			posted <- integrationtest.AtOnce(50, func(int) error {
				return environment.Say(ctx, roomID, "sam", "hi")
			})
		}()

		var readIDs []uuid.UUID

		seenIDs := map[uuid.UUID]bool{}
		lastID := uuid.Nil

		// 50 messages, and the events that karo and sam joined.
		for len(seenIDs) < 52 {
			messages, err := environment.WaitForMessages(ctx, 2*time.Second, roomID, lastID)
			Expect(err).NotTo(HaveOccurred(), "read %d of 52", len(seenIDs))

			for _, message := range messages {
				readIDs = append(readIDs, message.ID)
				seenIDs[message.ID] = true
				lastID = message.ID
			}
		}

		Expect(<-posted).To(HaveEach(Succeed()))
		Expect(readIDs).To(HaveLen(52), "it read a message twice")
	})

	It("is not woken by a post in another room", func() {
		otherRoomID, err := environment.Room(ctx, "upload", "sam")
		Expect(err).NotTo(HaveOccurred())

		changed, stopListening := environment.Hub.Listen(roomID)
		defer stopListening()

		Expect(environment.Say(ctx, otherRoomID, "sam", "elsewhere")).To(Succeed())
		Expect(changed).NotTo(Receive())

		Expect(environment.Say(ctx, roomID, "sam", "here")).To(Succeed())
		Expect(changed).To(Receive())
	})

	It("lets the readers of every room miss nothing when many post in all of them at once", func() {
		const (
			roomCount       = 5
			messagesPerRoom = 10
		)

		var roomIDs []uuid.UUID

		for index := range roomCount {
			newRoomID, err := environment.Room(ctx, strconv.Itoa(index), "sam")
			Expect(err).NotTo(HaveOccurred())

			roomIDs = append(roomIDs, newRoomID)
		}

		posted := make(chan []error, 1)

		go func() {
			posted <- integrationtest.AtOnce(roomCount*messagesPerRoom, func(index int) error {
				return environment.Say(ctx, roomIDs[index%roomCount], "sam", "hi")
			})
		}()

		readErrs := integrationtest.AtOnce(roomCount, func(index int) error {
			lastID := uuid.Nil

			// The messages, and the events that karo and sam joined.
			for readCount := 0; readCount < messagesPerRoom+2; {
				messages, err := environment.WaitForMessages(ctx, 2*time.Second, roomIDs[index], lastID)
				if err != nil {
					return fmt.Errorf("after %d messages: %w", readCount, err)
				}

				readCount += len(messages)
				lastID = messages[len(messages)-1].ID
			}

			return nil
		})

		Expect(<-posted).To(HaveEach(Succeed()))
		Expect(readErrs).To(HaveEach(Succeed()))
	})

	It("refuses to read on from a message of another room", func() {
		otherRoomID, err := environment.Room(ctx, "upload", "sam")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Say(ctx, otherRoomID, "sam", "elsewhere")).To(Succeed())
		elsewhere, err := environment.WaitForMessages(ctx, time.Second, otherRoomID, uuid.Nil)
		Expect(err).NotTo(HaveOccurred())

		_, err = environment.WaitForMessages(ctx, time.Second, roomID, elsewhere[0].ID)

		Expect(err).To(MatchError(models.ErrNoMessage))
	})

	It("refuses a room that isn't there", func() {
		_, err := environment.WaitForMessages(ctx, time.Second, uuid.Must(uuid.NewV7()), uuid.Nil)

		Expect(err).To(MatchError(models.ErrNoRoom))
	})
})
