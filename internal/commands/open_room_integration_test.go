//go:build integration

package commands_test

import (
	"ailink/internal/commands"
	"ailink/internal/integrationtest"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("opening a room", func() {
	It("keeps who opened it and when", func() {
		result, err := mediatr.Send[commands.OpenRoomResult](ctx, env.Mediator, commands.OpenRoom{Name: "login", OpenedBy: "sam"})

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Room.ID).To(BeNumerically(">", 0))
		Expect(result.Room.OpenedBy).To(Equal("sam"))
		Expect(result.Room.OpenedAt).To(BeTemporally("==", integrationtest.Start))
	})
})
