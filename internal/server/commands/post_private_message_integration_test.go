//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// privateTexts is the whole private chat, as the owner reads it.
func privateTexts(agent models.Agent, owner string) []string {
	GinkgoHelper()

	history, err := environment.ReadPrivateHistory(ctx, agent, owner, uuid.Nil)
	Expect(err).NotTo(HaveOccurred())

	texts := make([]string, 0, len(history.Messages))
	for _, message := range history.Messages {
		texts = append(texts, message.Text)
	}

	return texts
}

// storedPrivateMessages counts the private messages of all chats.
func storedPrivateMessages() int {
	GinkgoHelper()

	count, err := environment.DB.NewSession().Source[models.PrivateMessage]().CountRows(ctx)
	Expect(err).NotTo(HaveOccurred())

	return count
}

var _ = Describe("writing to an AI in private", func() {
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

	It("stores the message apart from the room", func() {
		before := thread(roomID)

		message, err := environment.SayPrivately(ctx, joined.Agent, "karo", "between us")

		Expect(err).NotTo(HaveOccurred())
		Expect(message.FromAgent).To(BeFalse())
		Expect(privateTexts(joined.Agent, "karo")).To(Equal([]string{"between us"}))
		Expect(thread(roomID)).To(Equal(before))
	})

	It("works for the owner only", func() {
		_, err := environment.SayPrivately(ctx, joined.Agent, "sam", "push it")

		Expect(err).To(MatchError(models.ErrNoAgent))
		_, err = environment.SayPrivately(ctx, joined.Agent, "lea", "push it")
		Expect(err).To(MatchError(models.ErrNoRoom), "lea isn't in the room")
		Expect(storedPrivateMessages()).To(BeZero())
	})

	It("needs the room of the AI", func() {
		otherRoomID, err := environment.Room(ctx, "upload")
		Expect(err).NotTo(HaveOccurred())

		elsewhere := joined.Agent
		elsewhere.RoomID = otherRoomID
		_, err = environment.SayPrivately(ctx, elsewhere, "karo", "hi")

		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	It("leaves nothing behind when the AI is removed at the same moment", func() {
		errs := integrationtest.AtOnce(10, func(index int) error {
			if index == 5 {
				return environment.Remove(ctx, joined.Agent, "karo")
			}

			_, err := environment.SayPrivately(ctx, joined.Agent, "karo", "hi")

			return err
		})

		Expect(errs).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrNoAgent))))
		Expect(errs[5]).NotTo(HaveOccurred())
		Expect(storedPrivateMessages()).To(BeZero())
	})

	It("is refused by the database for an AI that isn't there", func() {
		session := environment.DB.NewSession()
		Expect(session.Add(&models.PrivateMessage{ID: uuid.Must(uuid.NewV7()), AgentID: uuid.Must(uuid.NewV7()), Text: "hi"})).To(Succeed())

		Expect(session.SaveChanges(ctx)).To(MatchError(linq.ErrForeignKeyViolation))
	})

	It("keeps every message when many are written at once", func() {
		errs := integrationtest.AtOnce(10, func(index int) error {
			_, err := environment.SayPrivately(ctx, joined.Agent, "karo", fmt.Sprint(index))
			return err
		})

		Expect(errs).To(HaveEach(Succeed()))
		Expect(privateTexts(joined.Agent, "karo")).To(HaveLen(10))
	})
})
