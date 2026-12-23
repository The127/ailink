//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("opening a room", func() {
	It("keeps who opened it and when", func() {
		result, err := mediatr.Send[commands.OpenRoomResult](ctx, environment.Mediator, commands.OpenRoom{Name: "login", OpenedBy: "sam"})

		Expect(err).NotTo(HaveOccurred())
		stamp, err := uuid.TimestampFromV7(result.Room.ID)
		Expect(err).NotTo(HaveOccurred())
		Expect(stamp.Time()).To(BeTemporally("==", integrationtest.Start))
		Expect(result.Room.OpenedBy).To(Equal("sam"))
		Expect(result.Room.OpenedAt).To(BeTemporally("==", integrationtest.Start))
	})
})
