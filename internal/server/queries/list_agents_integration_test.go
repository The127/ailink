//go:build integration

package queries_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"context"
	"time"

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

	list := func() []queries.Presence {
		GinkgoHelper()

		result, err := mediatr.Send[queries.ListAgentsResult](ctx, environment.Mediator, queries.ListAgents{RoomID: roomID})
		Expect(err).NotTo(HaveOccurred())

		return result.Agents
	}
	// listen waits for mentions that don't come.
	listen := func(joined commands.JoinRoomResult) error {
		_, err := environment.WaitForMentions(ctx, 20*time.Millisecond, joined.Agent)
		return err
	}

	It("says which are listening", func() {
		before := list()

		Expect(listen(joined)).To(MatchError(context.DeadlineExceeded))

		after := list()

		Expect(before).To(HaveExactElements(HaveField("Connected", false)))
		Expect(after).To(HaveExactElements(HaveField("Connected", true)))
	})

	It("doesn't count a session that was replaced as listening", func() {
		_, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		Expect(listen(joined)).To(MatchError(models.ErrNoAgent))

		Expect(list()).To(HaveExactElements(HaveField("Connected", false)))
	})

	It("refuses a room that isn't there", func() {
		_, err := mediatr.Send[queries.ListAgentsResult](ctx, environment.Mediator, queries.ListAgents{RoomID: uuid.Must(uuid.NewV7())})

		Expect(err).To(MatchError(models.ErrNoRoom))
	})
})
