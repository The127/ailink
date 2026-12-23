//go:build integration

package commands_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("posting a message", func() {
	var roomID uuid.UUID

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
	})

	It("is refused for a room that isn't there", func() {
		Expect(environment.Say(ctx, uuid.Must(uuid.NewV7()), "sam", "hello?")).To(MatchError(models.ErrNoRoom))
	})

	It("keeps every message when many are posted at once", func() {
		errs := integrationtest.AtOnce(30, func(int) error {
			return environment.Say(ctx, roomID, "sam", "x")
		})

		Expect(errs).To(HaveEach(Succeed()))

		seenIDs := map[uuid.UUID]bool{}

		for _, message := range thread(roomID) {
			if message.Event == nil {
				seenIDs[message.ID] = true
			}
		}

		Expect(seenIDs).To(HaveLen(30))
	})

	It("records before the first message that the person joined", func() {
		Expect(environment.Say(ctx, roomID, "sam", "hi")).To(Succeed())
		Expect(environment.Say(ctx, roomID, "sam", "anyone?")).To(Succeed())

		Expect(happened(roomID)).To(Equal([]string{"sam joined", "sam: hi", "sam: anyone?"}))
	})

	It("records it for each room", func() {
		otherRoomID, err := environment.Room(ctx, "upload")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.Say(ctx, roomID, "sam", "hi")).To(Succeed())
		Expect(environment.Say(ctx, otherRoomID, "sam", "hi")).To(Succeed())

		Expect(happened(otherRoomID)).To(Equal([]string{"sam joined", "sam: hi"}))
	})

	It("records one join when a person's first messages race", func() {
		errs := integrationtest.AtOnce(30, func(int) error {
			return environment.Say(ctx, roomID, "sam", "x")
		})

		Expect(errs).To(HaveEach(Succeed()))

		lines := happened(roomID)
		Expect(lines).To(HaveLen(31))
		Expect(lines[0]).To(Equal("sam joined"))
		Expect(lines[1:]).To(HaveEach("sam: x"))
	})
})
