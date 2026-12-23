//go:build integration

package queries_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"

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

		roomID, err = environment.Room(ctx, "login")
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
})
