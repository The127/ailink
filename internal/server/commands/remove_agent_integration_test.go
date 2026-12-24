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

var _ = Describe("removing an AI", func() {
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

	It("works for its owner only", func() {
		Expect(environment.Remove(ctx, joined.Agent, "sam")).To(MatchError(models.ErrNoAgent))
		Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed())
		Expect(environment.Remove(ctx, joined.Agent, "karo")).To(MatchError(models.ErrNoAgent))
	})

	It("removes an AI that reads while it is removed", func() {
		Expect(environment.Say(ctx, roomID, "sam", "hi")).To(Succeed())
		messages := thread(roomID)

		environment.Meanwhile(func() {
			Expect(environment.MarkRead(ctx, joined.Agent, messages[0].ID)).To(Succeed())
		})

		Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed())

		_, err := environment.FindAgent(ctx, joined.Token)
		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	It("records that the AI left, and that it joined again", func() {
		Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed())
		_, err := environment.Join(ctx, roomID, "karo", "api")

		Expect(err).NotTo(HaveOccurred())
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"karo/api joined", "karo/api left", "karo/api joined"}))
	})

	It("records one leave when the AI is removed many times at once", func() {
		errs := integrationtest.AtOnce(10, func(int) error {
			return environment.Remove(ctx, joined.Agent, "karo")
		})

		Expect(errs).To(integrationtest.HaveOneWinner(models.ErrNoAgent))
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"karo/api joined", "karo/api left"}))
	})

	It("records one leave when another removal gets in between reading and saving", func() {
		environment.Meanwhile(func() {
			Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed())
		})

		Expect(environment.Remove(ctx, joined.Agent, "karo")).To(MatchError(models.ErrNoAgent))
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"karo/api joined", "karo/api left"}))
	})
})
