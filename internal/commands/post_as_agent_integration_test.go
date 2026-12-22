//go:build integration

package commands_test

import (
	"ailink/internal/commands"
	"ailink/internal/models"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("an AI posting", func() {
	var (
		roomID int
		joined commands.JoinRoomResult
	)

	BeforeEach(func() {
		var err error

		roomID, err = env.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		joined, err = env.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
	})

	post := func() (commands.PostAsAgentResult, error) {
		return mediatr.Send[commands.PostAsAgentResult](ctx, env.Mediator, commands.PostAsAgent{Agent: joined.Agent, Text: "on it"})
	}

	It("signs the message with the AI's full name", func() {
		Expect(post()).To(HaveField("Message.Author", "karo/api"))
	})

	It("is refused once the AI was removed", func() {
		_, err := mediatr.Send[commands.RemoveAgentResult](ctx, env.Mediator,
			commands.RemoveAgent{RoomID: roomID, AgentID: joined.Agent.ID, Owner: "karo"})
		Expect(err).NotTo(HaveOccurred())

		_, err = post()

		Expect(err).To(MatchError(models.ErrNoAgent))
	})
})
