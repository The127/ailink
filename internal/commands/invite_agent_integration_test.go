//go:build integration

package commands_test

import (
	"ailink/internal/commands"
	"ailink/internal/models"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("inviting an AI", func() {
	It("returns a code that runs out", func() {
		roomID, err := env.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())

		result, err := mediatr.Send[commands.InviteAgentResult](ctx, env.Mediator, commands.InviteAgent{RoomID: roomID, Owner: "karo", Name: "api"})

		Expect(err).NotTo(HaveOccurred())
		Expect(result.ExpiresAt).To(BeTemporally("==", env.Clock.Now().Add(models.InviteLifetime)))
	})

	It("is refused for a room that isn't there", func() {
		_, err := env.Invite(ctx, 42, "karo", "api")

		Expect(err).To(MatchError(models.ErrNoRoom))
	})
})
