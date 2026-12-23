//go:build integration

package queries_test

import (
	"ailink/internal/server/queries"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("listing the rooms", func() {
	It("puts the newest first", func() {
		for _, name := range []string{"first", "second"} {
			_, err := environment.Room(ctx, name)
			Expect(err).NotTo(HaveOccurred())
		}

		result, err := mediatr.Send[queries.ListRoomsResult](ctx, environment.Mediator, queries.ListRooms{})

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Rooms).To(HaveExactElements(HaveField("Name", "second"), HaveField("Name", "first")))
	})
})
