//go:build integration

package commands_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("letting the own AIs talk to each other in a room", func() {
	var roomID uuid.UUID

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam", "lea", "kim", "alex")
		Expect(err).NotTo(HaveOccurred())
	})

	It("keeps the last choice, for that person and room only", func() {
		otherRoomID, err := environment.Room(ctx, "upload", "sam")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.LetOwnAgentsTalkInRoom(ctx, roomID, "karo", true)).To(Succeed())
		Expect(environment.LetOwnAgentsTalkInRoom(ctx, roomID, "karo", false)).To(Succeed())

		Expect(environment.OwnAgentsTalkInRoom(ctx, roomID, "karo")).To(HaveValue(BeFalse()))
		Expect(environment.OwnAgentsTalkInRoom(ctx, roomID, "sam")).To(BeNil())
		Expect(environment.OwnAgentsTalkInRoom(ctx, otherRoomID, "karo")).To(BeNil())
		Expect(environment.OwnAgentsTalk(ctx, "karo")).To(BeFalse())
	})

	It("is refused for a room that isn't there", func() {
		Expect(environment.LetOwnAgentsTalkInRoom(ctx, uuid.Must(uuid.NewV7()), "karo", true)).To(MatchError(models.ErrNoRoom))
	})

	It("leaves alone who can ask the AIs in the room, and the other way round", func() {
		Expect(environment.SaveRoomSettings(ctx, roomID, "karo", true)).To(Succeed())
		Expect(environment.OwnAgentsTalkInRoom(ctx, roomID, "karo")).To(BeNil())
		Expect(environment.LetOwnAgentsTalkInRoom(ctx, roomID, "karo", false)).To(Succeed())
		Expect(environment.RoomSettings(ctx, roomID, "karo")).To(HaveValue(BeTrue()))

		Expect(environment.ClearRoomSettings(ctx, roomID, "karo")).To(Succeed())
		Expect(environment.OwnAgentsTalkInRoom(ctx, roomID, "karo")).To(HaveValue(BeFalse()))
	})

	It("loses neither choice when two tabs save the one and clear the other at once", func() {
		owners := []string{"karo", "sam", "lea", "kim", "alex"}
		for _, owner := range owners {
			Expect(environment.SaveRoomSettings(ctx, roomID, owner, true)).To(Succeed())
		}

		errs := integrationtest.AtOnce(2*len(owners), func(index int) error {
			owner := owners[index/2]
			if index%2 == 0 {
				return environment.ClearRoomSettings(ctx, roomID, owner)
			}

			return environment.LetOwnAgentsTalkInRoom(ctx, roomID, owner, true)
		})

		Expect(errs).To(HaveEach(Succeed()))

		for _, owner := range owners {
			Expect(environment.RoomSettings(ctx, roomID, owner)).To(BeNil(), owner)
			Expect(environment.OwnAgentsTalkInRoom(ctx, roomID, owner)).To(HaveValue(BeTrue()), owner)
		}
	})
})
