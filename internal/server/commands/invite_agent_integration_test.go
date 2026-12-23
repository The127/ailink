//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("inviting an AI", func() {
	var roomID uuid.UUID

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
	})

	It("returns a code that runs out", func() {
		result, err := mediatr.Send[commands.InviteAgentResult](ctx, environment.Mediator, commands.InviteAgent{RoomID: roomID, Owner: "karo", Name: "api"})

		Expect(err).NotTo(HaveOccurred())
		Expect(result.ExpiresAt).To(BeTemporally("==", environment.Clock.Now().Add(models.InviteLifetime)))
	})

	It("answers in UTC when the server is in another time zone", func() {
		environment.SetTime(environment.Clock.Now().In(time.FixedZone("UTC+2", 2*60*60)))

		result, err := mediatr.Send[commands.InviteAgentResult](ctx, environment.Mediator, commands.InviteAgent{RoomID: roomID, Owner: "karo", Name: "api"})

		Expect(err).NotTo(HaveOccurred())
		Expect(result.ExpiresAt.Location()).To(Equal(time.UTC))
	})

	It("is refused for a room that isn't there", func() {
		_, err := environment.Invite(ctx, uuid.Must(uuid.NewV7()), "karo", "api")

		Expect(err).To(MatchError(models.ErrNoRoom))
	})
})
