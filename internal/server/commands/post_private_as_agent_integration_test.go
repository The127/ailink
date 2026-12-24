//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"time"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("an AI writing to its owner in private", func() {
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

	It("stores the message as the AI's", func() {
		message, err := environment.SayPrivatelyAs(ctx, joined.Agent, "may I push?")

		Expect(err).NotTo(HaveOccurred())
		Expect(message.FromAgent).To(BeTrue())
		Expect(privateTexts(joined.Agent, "karo")).To(Equal([]string{"may I push?"}))
	})

	It("doesn't work for a session that was removed", func() {
		Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed())

		_, err := environment.SayPrivatelyAs(ctx, joined.Agent, "still here")

		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	It("doesn't work for a session that was replaced", func() {
		_, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		_, err = environment.SayPrivatelyAs(ctx, joined.Agent, "still here")

		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	It("doesn't work when the owner has been away for too long", func() {
		environment.SetTime(integrationtest.Start.Add(integrationtest.OwnerLimit + 24*time.Hour))

		_, err := environment.SayPrivatelyAs(ctx, joined.Agent, "still here")

		Expect(err).To(MatchError(models.ErrOwnerAway))
	})

	It("leaves nothing behind when the AI is removed at the same moment", func() {
		errs := integrationtest.AtOnce(10, func(index int) error {
			if index == 5 {
				return environment.Remove(ctx, joined.Agent, "karo")
			}

			_, err := environment.SayPrivatelyAs(ctx, joined.Agent, "hi")

			return err
		})

		Expect(errs).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrNoAgent))))
		Expect(errs[5]).NotTo(HaveOccurred())
		Expect(storedPrivateMessages()).To(BeZero())
	})
})
