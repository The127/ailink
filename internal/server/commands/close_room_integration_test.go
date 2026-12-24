//go:build integration

package commands_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"strconv"
	"time"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"
)

var _ = Describe("closing a room", func() {
	var roomID uuid.UUID

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
	})

	It("keeps who closed it and when", func() {
		closedRoom, err := environment.CloseRoom(ctx, roomID, "sam")

		Expect(err).NotTo(HaveOccurred())
		Expect(closedRoom).To(beClosedBy("sam", integrationtest.Start))
		Expect(storedRoom()).To(beClosedBy("sam", integrationtest.Start))
	})

	It("keeps who closed it first when it is closed again", func() {
		_, err := environment.CloseRoom(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())
		environment.SetTime(integrationtest.Start.Add(time.Hour))

		closedRoom, err := environment.CloseRoom(ctx, roomID, "karo")

		Expect(err).NotTo(HaveOccurred())
		Expect(closedRoom).To(beClosedBy("sam", integrationtest.Start))
		Expect(storedRoom()).To(beClosedBy("sam", integrationtest.Start))
	})

	It("refuses a room that isn't there", func() {
		_, err := environment.CloseRoom(ctx, uuid.Must(uuid.NewV7()), "sam")

		Expect(err).To(MatchError(models.ErrNoRoom))
	})

	It("refuses someone who isn't in the room", func() {
		_, err := environment.CloseRoom(ctx, roomID, "lea")

		Expect(err).To(MatchError(models.ErrNoRoom))
		Expect(storedRoom()).To(beOpen())
	})

	It("refuses someone who is removed between reading and saving", func() {
		sam, err := environment.Member(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())
		environment.Meanwhile(func() {
			Expect(environment.RemoveMember(ctx, sam, "karo")).To(Succeed())
		})

		_, err = environment.CloseRoom(ctx, roomID, "sam")

		Expect(err).To(MatchError(models.ErrNoRoom))
		Expect(storedRoom()).To(beOpen())
	})

	It("still lets people write, which doesn't open it, and adds no event", func() {
		_, err := environment.CloseRoom(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.Say(ctx, roomID, "karo", "thanks")).To(Succeed())

		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"karo: thanks"}))
		Expect(storedRoom()).To(beClosedBy("sam", integrationtest.Start))
	})

	It("keeps its AIs and lets a new one join with an unused code", func() {
		joined, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		_, err = environment.CloseRoom(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())

		_, err = environment.FindAgent(ctx, joined.Token)
		Expect(err).NotTo(HaveOccurred())
		_, err = environment.Join(ctx, roomID, "karo", "web")
		Expect(err).NotTo(HaveOccurred())
	})

	It("tells everyone who closes it at the same time that the same person did", func() {
		var closedRooms [10]models.Room

		closer := func(index int) string { return "person-" + strconv.Itoa(index) }
		for index := range closedRooms {
			_, err := environment.InvitePerson(ctx, roomID, "karo", closer(index))
			Expect(err).NotTo(HaveOccurred())
		}

		errs := integrationtest.AtOnce(len(closedRooms), func(index int) error {
			var err error

			closedRooms[index], err = environment.CloseRoom(ctx, roomID, closer(index))

			return err
		})

		Expect(errs).To(HaveEach(Succeed()))
		Expect(closedRooms).To(HaveEach(HaveField("ClosedBy", Equal(storedRoom().ClosedBy))))
	})

	It("keeps who was first when someone else closes it between reading and saving", func() {
		environment.Meanwhile(func() {
			_, err := environment.CloseRoom(ctx, roomID, "karo")
			Expect(err).NotTo(HaveOccurred())
		})

		closedRoom, err := environment.CloseRoom(ctx, roomID, "sam")

		Expect(err).NotTo(HaveOccurred())
		Expect(closedRoom).To(beClosedBy("karo", integrationtest.Start))
		Expect(storedRoom()).To(beClosedBy("karo", integrationtest.Start))
	})

	It("closes it when someone else closes and opens it between reading and saving", func() {
		environment.Meanwhile(func() {
			_, err := environment.CloseRoom(ctx, roomID, "karo")
			Expect(err).NotTo(HaveOccurred())
			_, err = environment.ReopenRoom(ctx, roomID, "karo")
			Expect(err).NotTo(HaveOccurred())
		})

		_, err := environment.CloseRoom(ctx, roomID, "sam")

		Expect(err).NotTo(HaveOccurred())
		Expect(storedRoom()).To(beClosedBy("sam", integrationtest.Start))
	})
})

// storedRoom is the only room of the spec, as the database has it.
func storedRoom() models.Room {
	GinkgoHelper()

	rooms, err := environment.DB.NewSession().Source[models.Room]().AsNoTracking().ToList(ctx)
	Expect(err).NotTo(HaveOccurred())
	Expect(rooms).To(HaveLen(1))

	return rooms[0]
}

func beClosedBy(person string, closedAt time.Time) types.GomegaMatcher {
	return SatisfyAll(
		HaveField("ClosedBy", HaveValue(Equal(person))),
		HaveField("ClosedAt", HaveValue(BeTemporally("==", closedAt))),
	)
}

func beOpen() types.GomegaMatcher {
	return SatisfyAll(HaveField("ClosedBy", BeNil()), HaveField("ClosedAt", BeNil()))
}
