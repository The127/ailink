//go:build integration

package queries_test

import (
	"ailink/internal/server/models"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("reading the settings for a room", func() {
	It("tells apart that the person chose to be asked and that they chose nothing", func() {
		roomID, err := environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.SaveSettings(ctx, "karo", true)).To(Succeed())
		Expect(environment.RoomSettings(ctx, roomID, "karo")).To(BeNil())

		Expect(environment.SaveRoomSettings(ctx, roomID, "karo", false)).To(Succeed())

		Expect(environment.RoomSettings(ctx, roomID, "karo")).To(HaveValue(BeFalse()))
	})

	It("is refused for a room that isn't there", func() {
		_, err := environment.RoomSettings(ctx, uuid.Must(uuid.NewV7()), "karo")

		Expect(err).To(MatchError(models.ErrNoRoom))
	})
})
