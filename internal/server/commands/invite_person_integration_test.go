//go:build integration

package commands_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("inviting a person", func() {
	var roomID uuid.UUID

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
	})

	It("makes them a member, who can invite others, and says that they joined", func() {
		_, err := environment.InvitePerson(ctx, roomID, "karo", "sam")
		Expect(err).NotTo(HaveOccurred())
		_, err = environment.InvitePerson(ctx, roomID, "sam", "lea")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.Say(ctx, roomID, "lea", "hi")).To(Succeed())
		Expect(happened(roomID)).To(Equal([]string{"karo joined", "sam joined", "lea joined", "lea: hi"}))
	})

	It("is refused for someone who isn't in the room, in the same way as for no room", func() {
		_, err := environment.InvitePerson(ctx, roomID, "sam", "sam")
		Expect(err).To(Equal(models.ErrNoRoom))

		_, err = environment.InvitePerson(ctx, uuid.Must(uuid.NewV7()), "sam", "sam")
		Expect(err).To(Equal(models.ErrNoRoom))

		Expect(happened(roomID)).To(Equal([]string{"karo joined"}))
	})

	It("changes nothing for someone who is in the room already", func() {
		first, err := environment.InvitePerson(ctx, roomID, "karo", "sam")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.InvitePerson(ctx, roomID, "karo", "sam")).To(HaveField("ID", first.ID))
		Expect(happened(roomID)).To(Equal([]string{"karo joined", "sam joined"}))
	})

	It("records one join when a person is invited many times at once", func() {
		errs := integrationtest.AtOnce(20, func(int) error {
			_, err := environment.InvitePerson(ctx, roomID, "karo", "sam")
			return err
		})

		Expect(errs).To(HaveEach(Succeed()))
		Expect(happened(roomID)).To(Equal([]string{"karo joined", "sam joined"}))
		Expect(environment.Members(ctx, roomID, "karo")).To(HaveLen(2))
	})
})
