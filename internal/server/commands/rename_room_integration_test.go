//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"context"
	"errors"
	"strconv"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("renaming a room", func() {
	var roomID uuid.UUID

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
	})

	It("gives it the new name and tells the thread who did it, without the names", func() {
		renamedRoom, err := environment.RenameRoom(ctx, roomID, "sam", "login", "disk full")

		Expect(err).NotTo(HaveOccurred())
		Expect(renamedRoom.Name).To(Equal("disk full"))
		Expect(storedRoom().Name).To(Equal("disk full"))
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"sam renamed"}))
		Expect(thread(roomID)).To(HaveEach(HaveField("Text", "")))
	})

	It("keeps the old name in none of the files", func() {
		const secret = "hunter2-in-the-name"

		_, err := environment.RenameRoom(ctx, roomID, "sam", "login", secret)
		Expect(err).NotTo(HaveOccurred())

		_, err = environment.RenameRoom(ctx, roomID, "sam", secret, "login")

		Expect(err).NotTo(HaveOccurred())
		expectInNoFile(secret)
	})

	It("renames it also when the files can't be erased", func() {
		failing := commands.NewRenameRoomHandler(environment.DB, environment.Clock, uuid.NewGen(), func(context.Context) error {
			return errors.New("another program is reading")
		})

		_, err := failing.Handle(ctx, commands.RenameRoom{RoomID: roomID, SeenName: "login", NewName: "disk full", RenamedBy: "sam"})

		Expect(err).NotTo(HaveOccurred())
		Expect(storedRoom().Name).To(Equal("disk full"))
	})

	It("changes nothing and adds no event for the same name", func() {
		renamedRoom, err := environment.RenameRoom(ctx, roomID, "sam", "login", "login")

		Expect(err).NotTo(HaveOccurred())
		Expect(renamedRoom.Name).To(Equal("login"))
		Expect(happenedSince(peopleCame, roomID)).To(BeEmpty())
	})

	It("refuses someone who saw another name", func() {
		_, err := environment.RenameRoom(ctx, roomID, "sam", "logout", "disk full")

		Expect(err).To(MatchError(models.ErrRenamedMeanwhile))
		Expect(storedRoom().Name).To(Equal("login"))
		Expect(happenedSince(peopleCame, roomID)).To(BeEmpty())
	})

	It("refuses a room that isn't there, and someone who isn't in the room in the same way", func() {
		_, err := environment.RenameRoom(ctx, uuid.Must(uuid.NewV7()), "sam", "login", "disk full")
		Expect(err).To(MatchError(models.ErrNoRoom))

		_, err = environment.RenameRoom(ctx, roomID, "lea", "logout", "disk full")
		Expect(err).To(MatchError(models.ErrNoRoom))
		Expect(storedRoom().Name).To(Equal("login"))
	})

	It("refuses someone who is removed between reading and saving", func() {
		sam, err := environment.Member(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())
		environment.Meanwhile(func() {
			Expect(environment.RemoveMember(ctx, sam, "karo")).To(Succeed())
		})

		_, err = environment.RenameRoom(ctx, roomID, "sam", "login", "disk full")

		Expect(err).To(MatchError(models.ErrNoRoom))
		Expect(storedRoom().Name).To(Equal("login"))
	})

	It("lets one of many win who rename it at the same time, and refuses the others", func() {
		newName := func(index int) string { return "problem " + strconv.Itoa(index) }

		errs := integrationtest.AtOnce(10, func(index int) error {
			_, err := environment.RenameRoom(ctx, roomID, "sam", "login", newName(index))

			return err
		})

		Expect(errs).To(integrationtest.HaveOneWinner(models.ErrRenamedMeanwhile))

		for index, err := range errs {
			if err == nil {
				Expect(storedRoom().Name).To(Equal(newName(index)))
			}
		}

		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"sam renamed"}))
	})

	It("keeps the name that someone else gives it between reading and saving", func() {
		environment.Meanwhile(func() {
			_, err := environment.RenameRoom(ctx, roomID, "karo", "login", "cookie gone")
			Expect(err).NotTo(HaveOccurred())
		})

		_, err := environment.RenameRoom(ctx, roomID, "sam", "login", "disk full")

		Expect(err).To(MatchError(models.ErrRenamedMeanwhile))
		Expect(storedRoom().Name).To(Equal("cookie gone"))
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"karo renamed"}))
	})

	It("renames it when someone else closes it between reading and saving", func() {
		environment.Meanwhile(func() {
			_, err := environment.CloseRoom(ctx, roomID, "karo")
			Expect(err).NotTo(HaveOccurred())
		})

		_, err := environment.RenameRoom(ctx, roomID, "sam", "login", "disk full")

		Expect(err).NotTo(HaveOccurred())
		Expect(storedRoom()).To(And(HaveField("Name", "disk full"), beClosedBy("karo", integrationtest.Start)))
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"sam renamed"}))
	})
})
