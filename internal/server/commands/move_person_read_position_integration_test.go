//go:build integration

package commands_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("moving the read position of a person", func() {
	var roomID uuid.UUID

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())

		for range 20 {
			Expect(environment.Say(ctx, roomID, "sam", "hi")).To(Succeed())
		}
	})

	stored := func() []models.PersonReadPosition {
		GinkgoHelper()

		readPositions, err := environment.DB.Source[models.PersonReadPosition]().ToList(ctx)
		Expect(err).NotTo(HaveOccurred())

		return readPositions
	}
	of := func(person string, message models.Message) any {
		return And(HaveField("RoomID", roomID), HaveField("Person", person), HaveField("LastReadPosition", message.Position))
	}

	It("only moves forward, also when many tabs report at once", func() {
		messages := thread(roomID)
		oldest, newest := messages[0], messages[len(messages)-1]

		errs := integrationtest.AtOnce(len(messages), func(index int) error {
			return environment.ReadUpTo(ctx, messages[index], "karo")
		})
		Expect(errs).To(HaveEach(Succeed()))
		// The newest may have been the last by chance, so this one comes after it for sure.
		Expect(environment.ReadUpTo(ctx, oldest, "karo")).To(Succeed())

		Expect(stored()).To(HaveExactElements(of("karo", newest)))
	})

	It("keeps one for each person", func() {
		messages := thread(roomID)

		Expect(environment.ReadUpTo(ctx, messages[1], "karo")).To(Succeed())
		Expect(environment.ReadUpTo(ctx, messages[2], "sam")).To(Succeed())
		Expect(environment.ReadUpTo(ctx, messages[3], "karo")).To(Succeed())

		Expect(stored()).To(ConsistOf(of("karo", messages[3]), of("sam", messages[2])))
	})

	It("refuses a message of another room", func() {
		message := thread(roomID)[0]

		var err error

		message.RoomID, err = environment.Room(ctx, "other", "sam")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.ReadUpTo(ctx, message, "karo")).To(MatchError(models.ErrNoMessage))
		Expect(stored()).To(BeEmpty())
	})
})
