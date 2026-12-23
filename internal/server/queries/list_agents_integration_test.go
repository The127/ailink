//go:build integration

package queries_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("listing the AIs of a room", func() {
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

	It("says which are listening", func() {
		list := func() []queries.Presence {
			result, err := mediatr.Send[queries.ListAgentsResult](ctx, environment.Mediator, queries.ListAgents{RoomID: roomID})
			Expect(err).NotTo(HaveOccurred())

			return result.Agents
		}
		before := list()

		environment.Hub.Heard(joined.Agent.ID)

		after := list()

		Expect(before).To(HaveExactElements(HaveField("Connected", false)))
		Expect(after).To(HaveExactElements(HaveField("Connected", true)))
	})

	It("refuses a room that isn't there", func() {
		_, err := mediatr.Send[queries.ListAgentsResult](ctx, environment.Mediator, queries.ListAgents{RoomID: uuid.Must(uuid.NewV7())})

		Expect(err).To(MatchError(models.ErrNoRoom))
	})
})
