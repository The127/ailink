//go:build integration

package commands_test

import (
	"ailink/internal/commands"
	"ailink/internal/models"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("removing an AI", func() {
	It("works for its owner only", func() {
		roomID, err := env.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		joined, err := env.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		remove := func(owner string) error {
			_, err := mediatr.Send[commands.RemoveAgentResult](ctx, env.Mediator,
				commands.RemoveAgent{RoomID: roomID, AgentID: joined.Agent.ID, Owner: owner})

			return err
		}

		Expect(remove("sam")).To(MatchError(models.ErrNoAgent))
		Expect(remove("karo")).To(Succeed())
		Expect(remove("karo")).To(MatchError(models.ErrNoAgent))
	})
})
