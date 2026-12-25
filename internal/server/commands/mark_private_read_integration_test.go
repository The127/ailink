//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"

	"github.com/The127/mediatr"
	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("an owner reading a private chat", func() {
	var (
		roomID        uuid.UUID
		joined        commands.JoinRoomResult
		first, second models.PrivateMessage
	)

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		joined, err = environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		first, err = environment.SayPrivatelyAs(ctx, joined.Agent, "one")
		Expect(err).NotTo(HaveOccurred())
		second, err = environment.SayPrivatelyAs(ctx, joined.Agent, "two")
		Expect(err).NotTo(HaveOccurred())
	})

	hasNews := func() bool {
		GinkgoHelper()

		result, err := mediatr.Send[queries.ListAgentsResult](ctx, environment.Mediator, queries.ListAgents{RoomID: roomID, Person: "karo"})
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Agents).To(HaveLen(1))

		return result.Agents[0].UnreadPrivateCount > 0
	}

	It("has news until the last message is read", func() {
		Expect(environment.MarkPrivateRead(ctx, joined.Agent, "karo", first.ID)).To(Succeed())
		Expect(hasNews()).To(BeTrue())

		Expect(environment.MarkPrivateRead(ctx, joined.Agent, "karo", second.ID)).To(Succeed())
		Expect(hasNews()).To(BeFalse())
	})

	It("doesn't make a message unread again when an older tab is last", func() {
		errs := integrationtest.AtOnce(10, func(index int) error {
			return environment.MarkPrivateRead(ctx, joined.Agent, "karo", []uuid.UUID{first.ID, second.ID}[index%2])
		})

		Expect(errs).To(HaveEach(Succeed()))
		Expect(hasNews()).To(BeFalse())
	})

	It("doesn't mark what the owner wrote, which the AI hasn't read", func() {
		_, err := environment.SayPrivately(ctx, joined.Agent, "karo", "go on")
		Expect(err).NotTo(HaveOccurred())
		last, err := environment.SayPrivatelyAs(ctx, joined.Agent, "three")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.MarkPrivateRead(ctx, joined.Agent, "karo", last.ID)).To(Succeed())

		messages, err := environment.WaitForPrivateMessagesAs(ctx, longEnough, joined.Agent)
		Expect(err).NotTo(HaveOccurred())
		Expect(messages).To(HaveExactElements(HaveField("Text", "go on")))
	})

	It("works for the owner only, and only with a message of the chat", func() {
		other, err := environment.Join(ctx, roomID, "karo", "web")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.MarkPrivateRead(ctx, joined.Agent, "sam", second.ID)).To(MatchError(models.ErrNoAgent))
		Expect(environment.MarkPrivateRead(ctx, joined.Agent, "lea", second.ID)).To(MatchError(models.ErrNoRoom))
		Expect(environment.MarkPrivateRead(ctx, other.Agent, "karo", second.ID)).To(MatchError(models.ErrNoMessage))
	})
})
