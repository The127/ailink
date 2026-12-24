//go:build integration

package queries_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"strconv"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("reading back in a private chat", func() {
	var joined commands.JoinRoomResult

	BeforeEach(func() {
		roomID, err := environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		joined, err = environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
	})

	It("comes in parts of 100, the newest first", func() {
		for number := range 101 {
			_, err := environment.SayPrivately(ctx, joined.Agent, "karo", strconv.Itoa(number))
			Expect(err).NotTo(HaveOccurred())
		}

		newest, err := environment.ReadPrivateHistory(ctx, joined.Agent, "karo", uuid.Nil)
		Expect(err).NotTo(HaveOccurred())
		oldest, err := environment.ReadPrivateHistory(ctx, joined.Agent, "karo", newest.Messages[0].ID)
		Expect(err).NotTo(HaveOccurred())

		Expect(newest.HasOlder).To(BeTrue())
		Expect(newest.Messages).To(HaveLen(100))
		Expect(newest.Messages[99].Text).To(Equal("100"))
		Expect(oldest.HasOlder).To(BeFalse())
		Expect(oldest.Messages).To(HaveExactElements(HaveField("Text", "0")))
	})

	It("works for the owner only", func() {
		_, err := environment.ReadPrivateHistory(ctx, joined.Agent, "sam", uuid.Nil)
		Expect(err).To(MatchError(models.ErrNoAgent))

		_, err = environment.ReadPrivateHistory(ctx, joined.Agent, "lea", uuid.Nil)
		Expect(err).To(MatchError(models.ErrNoRoom), "lea isn't in the room")
	})

	It("needs a message of this chat to start from", func() {
		_, err := environment.ReadPrivateHistory(ctx, joined.Agent, "karo", joined.Agent.ID)

		Expect(err).To(MatchError(models.ErrNoMessage))
	})
})
