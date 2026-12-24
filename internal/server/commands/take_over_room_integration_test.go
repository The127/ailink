//go:build integration

package commands_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"time"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("taking over a room", func() {
	var roomID uuid.UUID

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam", "lea")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.UseBrowser(ctx, "karo")).To(Succeed())
	})

	It("lets a member manage the room, remove the old manager, and tells the thread", func() {
		karo, err := environment.Member(ctx, roomID, "karo")
		Expect(err).NotTo(HaveOccurred())
		environment.SetTime(longAway)

		Expect(environment.TakeOver(ctx, roomID, "sam")).To(Succeed())
		Expect(managersOf(roomID)).To(Equal([]string{"sam"}))
		Expect(environment.RemoveMember(ctx, karo, "sam")).To(Succeed())

		messages, err := environment.WaitForMessagesAs(ctx, time.Second, "sam", roomID, uuid.Nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(messages[len(messages)-2:]).To(HaveExactElements(
			And(HaveField("Author", "sam"), HaveField("Event", HaveValue(Equal(models.TookOver)))),
			And(HaveField("Author", "karo"), HaveField("Event", HaveValue(Equal(models.Left)))),
		))
	})

	// The stored use can be a day old, so the last second counts for the manager.
	It("is refused until the limit and the day that a stored use can be old are over", func() {
		environment.SetTime(longAway.Add(-time.Second))

		Expect(environment.TakeOver(ctx, roomID, "sam")).To(MatchError(models.ErrManagerNotAway))
		Expect(managersOf(roomID)).To(Equal([]string{"karo"}))
	})

	It("is refused when the manager was there on the last day before the limit, which isn't stored", func() {
		// This use comes less than a day after the stored one.
		lastUse := integrationtest.Start.Add(models.OwnerUseInterval - time.Second)
		environment.SetTime(lastUse)
		Expect(environment.UseBrowser(ctx, "karo")).To(Succeed())

		environment.SetTime(lastUse.Add(integrationtest.OwnerLimit))

		Expect(environment.TakeOver(ctx, roomID, "sam")).To(MatchError(models.ErrManagerNotAway))
	})

	It("is refused once the manager came back", func() {
		environment.SetTime(longAway)
		Expect(environment.UseBrowser(ctx, "karo")).To(Succeed())

		Expect(environment.TakeOver(ctx, roomID, "sam")).To(MatchError(models.ErrManagerNotAway))
	})

	It("is refused for someone who isn't in the room, in the same way as for no room", func() {
		environment.SetTime(longAway)

		Expect(environment.TakeOver(ctx, roomID, "eve")).To(Equal(models.ErrNoRoom))
		Expect(environment.TakeOver(ctx, uuid.Must(uuid.NewV7()), "eve")).To(Equal(models.ErrNoRoom))
	})

	It("works at once if the room was handed to someone who never used ailink", func() {
		sam, err := environment.Member(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.HandOver(ctx, sam, "karo")).To(Succeed())

		Expect(environment.TakeOver(ctx, roomID, "karo")).To(Succeed())
		Expect(managersOf(roomID)).To(Equal([]string{"karo"}))
	})

	It("has one winner when many take the room over at once", func() {
		environment.SetTime(longAway)

		errs := integrationtest.AtOnce(20, func(index int) error { return environment.TakeOver(ctx, roomID, []string{"sam", "lea"}[index%2]) })

		Expect(errs).To(integrationtest.HaveOneWinner(models.ErrManagerNotAway))
		Expect(managersOf(roomID)).To(HaveLen(1))
	})

	It("either wins against a manager who comes back at that moment, or leaves them the room", func() {
		for round := range 20 {
			// Each round is one absence later, so karo and sam are both away again.
			environment.SetTime(integrationtest.Start.Add(time.Duration(round) * 100 * 24 * time.Hour))

			roomID, err := environment.Room(ctx, "login", "sam")
			Expect(err).NotTo(HaveOccurred())
			Expect(environment.UseBrowser(ctx, "karo")).To(Succeed())
			environment.SetTime(integrationtest.Start.Add(time.Duration(round)*100*24*time.Hour + 50*24*time.Hour))

			errs := integrationtest.AtOnce(2, func(index int) error {
				if index == 0 {
					return environment.UseBrowser(ctx, "karo")
				}

				return environment.TakeOver(ctx, roomID, "sam")
			})
			Expect(errs[0]).NotTo(HaveOccurred())

			if errs[1] == nil {
				Expect(managersOf(roomID)).To(Equal([]string{"sam"}))
			} else {
				Expect(errs[1]).To(MatchError(models.ErrManagerNotAway))
				Expect(managersOf(roomID)).To(Equal([]string{"karo"}))
			}
		}
	})

	It("leaves exactly one manager who is in the room when it is handed over and people leave at the same moment", func() {
		members := map[string]models.RoomMember{}

		for _, person := range []string{"sam", "lea"} {
			member, err := environment.Member(ctx, roomID, person)
			Expect(err).NotTo(HaveOccurred())

			members[person] = member
		}

		environment.SetTime(longAway)

		refusals := SatisfyAny(MatchError(models.ErrManagerNotAway), MatchError(models.ErrNotYourRoom), MatchError(models.ErrManagerStays),
			MatchError(models.ErrNoMember), MatchError(models.ErrNoRoom))

		errs := integrationtest.AtOnce(20, func(index int) error {
			switch index % 5 {
			case 0:
				return environment.TakeOver(ctx, roomID, "sam")
			case 1:
				return environment.TakeOver(ctx, roomID, "lea")
			case 2:
				return environment.HandOver(ctx, members["lea"], "sam")
			case 3:
				return environment.HandOver(ctx, members["sam"], "karo")
			default:
				return environment.RemoveMember(ctx, members["sam"], "sam")
			}
		})

		Expect(errs).To(HaveEach(SatisfyAny(Succeed(), refusals)))
		Expect(managersOf(roomID)).To(HaveLen(1))
	})
})
