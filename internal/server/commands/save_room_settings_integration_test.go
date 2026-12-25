//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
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

	It("changes several settings at once, each to a value or back to the general one", func() {
		Expect(environment.SaveRoomSettings(ctx, roomID, "karo", true)).To(Succeed())

		Expect(environment.ChangeRoomSettings(ctx, commands.SaveRoomSettings{
			RoomID: roomID, Owner: "karo",
			AnswersEveryone: models.RoomChoiceChange[bool]{Changes: true},
			OwnAgentsTalk:   models.RoomChoiceChange[bool]{Changes: true, To: new(false)},
		})).To(Succeed())

		Expect(environment.RoomSettings(ctx, roomID, "karo")).To(BeNil())
		Expect(environment.OwnAgentsTalkInRoom(ctx, roomID, "karo")).To(HaveValue(BeFalse()))
	})

	It("is refused when it names no setting", func() {
		Expect(environment.ChangeRoomSettings(ctx, commands.SaveRoomSettings{RoomID: roomID, Owner: "karo"})).To(MatchError(models.ErrNoSettingToChange))
	})

	It("is refused for someone who isn't in the room, and stores nothing", func() {
		Expect(environment.SaveRoomSettings(ctx, roomID, "lea", true)).To(MatchError(models.ErrNoRoom))
		Expect(environment.ClearRoomSettings(ctx, roomID, "lea")).To(MatchError(models.ErrNoRoom))
		Expect(environment.DB.Source[models.OwnerRoomSettings]().CountRows(ctx)).To(BeZero())
	})

	It("keeps both changes when two tabs save the two settings at once and nothing is stored yet", func() {
		var roomIDs []uuid.UUID

		for range 10 {
			otherRoomID, err := environment.Room(ctx, "upload")
			Expect(err).NotTo(HaveOccurred())

			roomIDs = append(roomIDs, otherRoomID)
		}

		errs := integrationtest.AtOnce(2*len(roomIDs), func(index int) error {
			if index%2 == 0 {
				return environment.SaveRoomSettings(ctx, roomIDs[index/2], "karo", true)
			}

			return environment.LetOwnAgentsTalkInRoom(ctx, roomIDs[index/2], "karo", true)
		})

		Expect(errs).To(HaveEach(Succeed()))
		Expect(environment.DB.Source[models.OwnerRoomSettings]().CountRows(ctx)).To(BeEquivalentTo(len(roomIDs)))

		for _, otherRoomID := range roomIDs {
			Expect(environment.RoomSettings(ctx, otherRoomID, "karo")).To(HaveValue(BeTrue()))
			Expect(environment.OwnAgentsTalkInRoom(ctx, otherRoomID, "karo")).To(HaveValue(BeTrue()))
		}
	})
})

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
