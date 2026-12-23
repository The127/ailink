//go:build integration

package commands_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("opening a closed room again", func() {
	var roomID uuid.UUID

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		_, err = environment.CloseRoom(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())
	})

	It("forgets who closed it", func() {
		openRoom, err := environment.ReopenRoom(ctx, roomID)

		Expect(err).NotTo(HaveOccurred())
		Expect(openRoom).To(beOpen())
		Expect(storedRoom()).To(beOpen())
	})

	It("changes nothing when it is open", func() {
		_, err := environment.ReopenRoom(ctx, roomID)
		Expect(err).NotTo(HaveOccurred())

		before := storedRoom()

		_, err = environment.ReopenRoom(ctx, roomID)

		Expect(err).NotTo(HaveOccurred())
		Expect(storedRoom()).To(Equal(before))
	})

	It("refuses a room that isn't there", func() {
		_, err := environment.ReopenRoom(ctx, uuid.Must(uuid.NewV7()))

		Expect(err).To(MatchError(models.ErrNoRoom))
	})

	It("works for everyone who does it at the same time", func() {
		errs := integrationtest.AtOnce(10, func(int) error {
			_, err := environment.ReopenRoom(ctx, roomID)
			return err
		})

		Expect(errs).To(HaveEach(Succeed()))
		Expect(storedRoom()).To(beOpen())
	})

	It("opens it when someone else opens and closes it between reading and saving", func() {
		environment.Meanwhile(func() {
			_, err := environment.ReopenRoom(ctx, roomID)
			Expect(err).NotTo(HaveOccurred())
			_, err = environment.CloseRoom(ctx, roomID, "karo")
			Expect(err).NotTo(HaveOccurred())
		})

		_, err := environment.ReopenRoom(ctx, roomID)

		Expect(err).NotTo(HaveOccurred())
		Expect(storedRoom()).To(beOpen())
	})

	It("leaves the room either open or closed when others close it at the same time", func() {
		errs := integrationtest.AtOnce(20, func(index int) error {
			if index%2 == 0 {
				_, err := environment.CloseRoom(ctx, roomID, "karo")
				return err
			}

			_, err := environment.ReopenRoom(ctx, roomID)

			return err
		})

		Expect(errs).To(HaveEach(Succeed()))
		Expect(storedRoom()).To(SatisfyAny(
			beOpen(), beClosedBy("karo", integrationtest.Start), beClosedBy("sam", integrationtest.Start)))
	})
})
