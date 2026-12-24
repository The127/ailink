//go:build integration

package commands_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("handing over a room", func() {
	var (
		roomID    uuid.UUID
		karo, sam models.RoomMember
	)

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		karo, err = environment.Member(ctx, roomID, "karo")
		Expect(err).NotTo(HaveOccurred())
		sam, err = environment.Member(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())
	})

	It("lets the other member remove people and the old one leave, and tells the thread", func() {
		lea, err := environment.InvitePerson(ctx, roomID, "karo", "lea")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.HandOver(ctx, sam, "karo")).To(Succeed())

		Expect(managersOf(roomID)).To(Equal([]string{"sam"}))
		Expect(environment.RemoveMember(ctx, lea, "karo")).To(MatchError(models.ErrNotYourRoom))
		Expect(environment.RemoveMember(ctx, lea, "sam")).To(Succeed())
		Expect(environment.RemoveMember(ctx, sam, "sam")).To(MatchError(models.ErrManagerStays))
		Expect(environment.RemoveMember(ctx, karo, "karo")).To(Succeed())

		Expect(environment.InvitePerson(ctx, roomID, "sam", "karo")).To(HaveField("Manages", false), "coming back doesn't give the room back")
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"lea joined", "sam manages", "lea left", "karo left", "karo joined"}))
	})

	It("still says who opened the room", func() {
		Expect(environment.HandOver(ctx, sam, "karo")).To(Succeed())

		room, err := environment.CloseRoom(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())
		Expect(room.OpenedBy).To(Equal("karo"))
	})

	It("is refused for everyone else, and for someone outside the room like for no room", func() {
		noRoom := sam
		noRoom.RoomID = uuid.Must(uuid.NewV7())

		Expect(environment.HandOver(ctx, sam, "sam")).To(MatchError(models.ErrNotYourRoom))
		Expect(environment.HandOver(ctx, sam, "lea")).To(Equal(models.ErrNoRoom))
		Expect(environment.HandOver(ctx, noRoom, "lea")).To(Equal(models.ErrNoRoom))
		Expect(managersOf(roomID)).To(Equal([]string{"karo"}))
	})

	It("leaves the room with its manager if the other one isn't in it", func() {
		otherRoomID, err := environment.Room(ctx, "other", "lea")
		Expect(err).NotTo(HaveOccurred())
		elsewhere, err := environment.Member(ctx, otherRoomID, "lea")
		Expect(err).NotTo(HaveOccurred())

		elsewhere.RoomID = roomID

		Expect(environment.HandOver(ctx, elsewhere, "karo")).To(MatchError(models.ErrNoMember))
		Expect(managersOf(roomID)).To(Equal([]string{"karo"}))
		Expect(managersOf(otherRoomID)).To(Equal([]string{"karo"}))
	})

	It("changes nothing when the manager hands the room to themselves", func() {
		Expect(environment.HandOver(ctx, karo, "karo")).To(Succeed())

		Expect(managersOf(roomID)).To(Equal([]string{"karo"}))
		Expect(happenedSince(peopleCame, roomID)).To(BeEmpty())
	})

	It("has one winner when the room is handed to many at once", func() {
		var others []models.RoomMember

		for _, person := range []string{"lea", "max", "pia", "tom"} {
			other, err := environment.InvitePerson(ctx, roomID, "karo", person)
			Expect(err).NotTo(HaveOccurred())

			others = append(others, other)
		}

		errs := integrationtest.AtOnce(len(others), func(index int) error { return environment.HandOver(ctx, others[index], "karo") })

		Expect(errs).To(integrationtest.HaveOneWinner(models.ErrNotYourRoom))
		Expect(managersOf(roomID)).To(HaveLen(1))
	})

	It("leaves exactly one manager when the other one leaves at the same moment", func() {
		for range 20 {
			roomID, err := environment.Room(ctx, "login", "sam")
			Expect(err).NotTo(HaveOccurred())
			sam, err := environment.Member(ctx, roomID, "sam")
			Expect(err).NotTo(HaveOccurred())

			errs := integrationtest.AtOnce(2, func(index int) error {
				if index == 0 {
					return environment.HandOver(ctx, sam, "karo")
				}

				return environment.RemoveMember(ctx, sam, "sam")
			})

			if errs[0] == nil {
				Expect(errs[1]).To(MatchError(models.ErrManagerStays))
				Expect(managersOf(roomID)).To(Equal([]string{"sam"}))
			} else {
				Expect(errs[0]).To(MatchError(models.ErrNoMember))
				Expect(errs[1]).NotTo(HaveOccurred())
				Expect(managersOf(roomID)).To(Equal([]string{"karo"}))
			}
		}
	})

	It("can't give a room a second manager, because the database refuses one", func() {
		session := environment.DB.NewSession()
		Expect(session.Add(&models.RoomMember{ID: uuid.Must(uuid.NewV7()), RoomID: roomID, Person: "lea", Manages: true})).To(Succeed())

		Expect(session.SaveChanges(ctx)).To(MatchError(linq.ErrUniqueViolation))
	})
})
