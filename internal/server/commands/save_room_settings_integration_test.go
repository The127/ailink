//go:build integration

package commands_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("saving the settings for a room", func() {
	var roomID uuid.UUID

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
	})

	It("keeps the last choice, for that person and room only", func() {
		otherRoomID, err := environment.Room(ctx, "upload", "sam")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.SaveRoomSettings(ctx, roomID, "karo", false)).To(Succeed())
		Expect(environment.SaveRoomSettings(ctx, roomID, "karo", true)).To(Succeed())

		Expect(environment.RoomSettings(ctx, roomID, "karo")).To(HaveValue(BeTrue()))
		Expect(environment.RoomSettings(ctx, roomID, "sam")).To(BeNil())
		Expect(environment.RoomSettings(ctx, otherRoomID, "karo")).To(BeNil())
		Expect(environment.Settings(ctx, "karo")).To(BeFalse())
	})

	It("is refused for a room that isn't there", func() {
		Expect(environment.SaveRoomSettings(ctx, uuid.Must(uuid.NewV7()), "karo", true)).To(MatchError(models.ErrNoRoom))
	})

	It("keeps one choice for each person when many save at once", func() {
		owners := []string{"karo", "sam"}

		errs := integrationtest.AtOnce(20, func(index int) error {
			// karo always chooses the one and sam the other, so a mix-up shows.
			return environment.SaveRoomSettings(ctx, roomID, owners[index%2], index%2 == 0)
		})

		Expect(errs).To(HaveEach(Succeed()))
		Expect(environment.DB.Source[models.OwnerRoomSettings]().CountRows(ctx)).To(BeEquivalentTo(2))
		Expect(environment.RoomSettings(ctx, roomID, "karo")).To(HaveValue(BeTrue()))
		Expect(environment.RoomSettings(ctx, roomID, "sam")).To(HaveValue(BeFalse()))
	})
})
