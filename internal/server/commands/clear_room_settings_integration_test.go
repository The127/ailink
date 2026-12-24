//go:build integration

package commands_test

import (
	"ailink/internal/server/models"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("clearing the settings for a room", func() {
	It("forgets the choice of that person in that room only, also when done twice", func() {
		roomID, err := environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		otherRoomID, err := environment.Room(ctx, "upload", "sam")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.SaveRoomSettings(ctx, roomID, "karo", true)).To(Succeed())
		Expect(environment.SaveRoomSettings(ctx, roomID, "sam", true)).To(Succeed())
		Expect(environment.SaveRoomSettings(ctx, otherRoomID, "karo", true)).To(Succeed())

		Expect(environment.ClearRoomSettings(ctx, roomID, "karo")).To(Succeed())
		Expect(environment.ClearRoomSettings(ctx, roomID, "karo")).To(Succeed())

		Expect(environment.RoomSettings(ctx, roomID, "karo")).To(BeNil())
		Expect(environment.RoomSettings(ctx, roomID, "sam")).To(HaveValue(BeTrue()))
		Expect(environment.RoomSettings(ctx, otherRoomID, "karo")).To(HaveValue(BeTrue()))
	})

	It("is refused for a room that isn't there", func() {
		Expect(environment.ClearRoomSettings(ctx, uuid.Must(uuid.NewV7()), "karo")).To(MatchError(models.ErrNoRoom))
	})
})
