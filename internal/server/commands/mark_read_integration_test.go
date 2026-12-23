//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("marking as read", func() {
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

	It("only moves forward, also when many mark at once", func() {
		for range 20 {
			Expect(environment.Say(ctx, roomID, "sam", "hi")).To(Succeed())
		}

		messages := thread(roomID)
		oldest, newest := messages[0], messages[len(messages)-1]

		errs := integrationtest.AtOnce(len(messages), func(index int) error {
			return environment.MarkRead(ctx, joined.Agent, messages[index].ID)
		})
		Expect(errs).To(HaveEach(Succeed()))
		// The newest may have been the last by chance, so this one comes after it for sure.
		Expect(environment.MarkRead(ctx, joined.Agent, oldest.ID)).To(Succeed())

		Expect(environment.FindAgent(ctx, joined.Token)).To(HaveField("LastReadPosition", newest.Position))
	})
})
