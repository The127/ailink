//go:build integration

package queries_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"time"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("finding an AI by its token", func() {
	var (
		roomID uuid.UUID
		joined commands.JoinRoomResult
	)

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		joined, err = environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
	})

	It("knows no token it did not give out", func() {
		_, err := environment.FindAgent(ctx, "nope")

		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	It("finds the AI", func() {
		found, err := environment.FindAgent(ctx, joined.Token)

		Expect(err).NotTo(HaveOccurred())
		Expect(found.ID).To(Equal(joined.Agent.ID))
	})

	Describe("when the owner stays away", func() {
		// The owner could have used ailink up to a day after the stored time.
		const untilRefused = integrationtest.OwnerLimit + 24*time.Hour

		It("refuses the AI once the time is over, and not before", func() {
			environment.SetTime(integrationtest.Start.Add(untilRefused - time.Second))
			_, errBefore := environment.FindAgent(ctx, joined.Token)

			environment.SetTime(integrationtest.Start.Add(untilRefused))
			_, errAfter := environment.FindAgent(ctx, joined.Token)

			Expect(errBefore).NotTo(HaveOccurred())
			Expect(errAfter).To(MatchError(models.ErrOwnerAway))
		})

		It("doesn't count what the AI does or what others do", func() {
			environment.SetTime(integrationtest.Start.Add(untilRefused - time.Second))
			_, err := environment.FindAgent(ctx, joined.Token)
			Expect(err).NotTo(HaveOccurred())
			_, err = environment.SayAs(ctx, joined.Agent, "still here")
			Expect(err).NotTo(HaveOccurred())
			Expect(environment.UseBrowser(ctx, "sam")).To(Succeed())

			environment.SetTime(integrationtest.Start.Add(untilRefused))
			_, err = environment.FindAgent(ctx, joined.Token)

			Expect(err).To(MatchError(models.ErrOwnerAway))
		})

		It("keeps the AI of an owner who uses ailink", func() {
			for day := range 90 {
				environment.SetTime(integrationtest.Start.Add(time.Duration(day) * 24 * time.Hour))
				Expect(environment.UseBrowser(ctx, "karo")).To(Succeed())

				_, err := environment.FindAgent(ctx, joined.Token)
				Expect(err).NotTo(HaveOccurred())
			}
		})

		It("refuses the AI of an owner without a stored time", func() {
			_, err := environment.DB.Source[models.Owner]().ExecuteDelete(ctx)
			Expect(err).NotTo(HaveOccurred())

			_, err = environment.FindAgent(ctx, joined.Token)

			Expect(err).To(MatchError(models.ErrOwnerAway))
		})

		It("needs a new invite after the owner came back", func() {
			environment.SetTime(integrationtest.Start.Add(untilRefused))
			Expect(environment.UseBrowser(ctx, "karo")).To(Succeed())
			_, errOld := environment.FindAgent(ctx, joined.Token)

			again, err := environment.Join(ctx, roomID, "karo", "api")
			Expect(err).NotTo(HaveOccurred())

			_, errNew := environment.FindAgent(ctx, again.Token)
			_, errReplaced := environment.FindAgent(ctx, joined.Token)

			Expect(errOld).To(MatchError(models.ErrOwnerAway))
			Expect(errNew).NotTo(HaveOccurred())
			Expect(errReplaced).To(MatchError(models.ErrNoAgent))
			Expect(again.Agent.ID).To(Equal(joined.Agent.ID), "it is the same AI again")
		})
	})
})
