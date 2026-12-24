//go:build integration

package commands_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("clearing whether the own AIs talk to each other in a room", func() {
	var roomID uuid.UUID

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam", "lea", "kim", "alex")
		Expect(err).NotTo(HaveOccurred())
	})

	It("forgets only that choice of that person, also when done twice", func() {
		Expect(environment.LetOwnAgentsTalkInRoom(ctx, roomID, "karo", true)).To(Succeed())
		Expect(environment.LetOwnAgentsTalkInRoom(ctx, roomID, "sam", true)).To(Succeed())
		Expect(environment.SaveRoomSettings(ctx, roomID, "karo", true)).To(Succeed())

		Expect(environment.ClearOwnAgentsTalkInRoom(ctx, roomID, "karo")).To(Succeed())
		Expect(environment.ClearOwnAgentsTalkInRoom(ctx, roomID, "karo")).To(Succeed())

		Expect(environment.OwnAgentsTalkInRoom(ctx, roomID, "karo")).To(BeNil())
		Expect(environment.OwnAgentsTalkInRoom(ctx, roomID, "sam")).To(HaveValue(BeTrue()))
		Expect(environment.RoomSettings(ctx, roomID, "karo")).To(HaveValue(BeTrue()))
	})

	It("is refused for a room that isn't there", func() {
		Expect(environment.ClearOwnAgentsTalkInRoom(ctx, uuid.Must(uuid.NewV7()), "karo")).To(MatchError(models.ErrNoRoom))
	})

	It("loses neither when another tab saves who can ask the AIs at once", func() {
		owners := []string{"karo", "sam", "lea", "kim", "alex"}
		for _, owner := range owners {
			Expect(environment.LetOwnAgentsTalkInRoom(ctx, roomID, owner, true)).To(Succeed())
		}

		errs := integrationtest.AtOnce(2*len(owners), func(index int) error {
			owner := owners[index/2]
			if index%2 == 0 {
				return environment.ClearOwnAgentsTalkInRoom(ctx, roomID, owner)
			}

			return environment.SaveRoomSettings(ctx, roomID, owner, true)
		})

		Expect(errs).To(HaveEach(Succeed()))

		for _, owner := range owners {
			Expect(environment.OwnAgentsTalkInRoom(ctx, roomID, owner)).To(BeNil(), owner)
			Expect(environment.RoomSettings(ctx, roomID, owner)).To(HaveValue(BeTrue()), owner)
		}
	})
})
