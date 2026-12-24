//go:build integration

package queries_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"time"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("listing the members of a room", func() {
	It("names who opened the room first, and then who was invited", func() {
		roomID, err := environment.Room(ctx, "login", "sam", "lea")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.Members(ctx, roomID, "sam")).To(HaveExactElements(
			HaveField("Person", "karo"), HaveField("Person", "sam"), HaveField("Person", "lea"),
		))
	})

	It("says who manages the room, and once they are away for too long", func() {
		roomID, err := environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.UseBrowser(ctx, "karo")).To(Succeed())

		list := func() queries.ListMembersResult {
			GinkgoHelper()

			result, err := mediatr.Send[queries.ListMembersResult](ctx, environment.Mediator, queries.ListMembers{RoomID: roomID, Person: "sam"})
			Expect(err).NotTo(HaveOccurred())

			return result
		}

		longAway := integrationtest.Start.Add(integrationtest.OwnerLimit + models.OwnerUseInterval)

		environment.SetTime(longAway.Add(-time.Second))
		Expect(list().ManagerAway).To(BeFalse())
		Expect(list().Members).To(HaveExactElements(HaveField("Manages", true), HaveField("Manages", false)))

		environment.SetTime(longAway)
		Expect(list().ManagerAway).To(BeTrue())

		Expect(environment.TakeOver(ctx, roomID, "sam")).To(Succeed())
		Expect(list().ManagerAway).To(BeFalse())
		Expect(list().Members).To(HaveExactElements(HaveField("Manages", false), HaveField("Manages", true)))
	})

	It("is refused for someone who isn't in the room", func() {
		roomID, err := environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())

		_, err = environment.Members(ctx, roomID, "sam")

		Expect(err).To(MatchError(models.ErrNoRoom))
	})
})
