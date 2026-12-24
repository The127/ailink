//go:build integration

package queries_test

import (
	"ailink/internal/server/models"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("listing the members of a room", func() {
	It("names who opened the room first, and then who was invited", func() {
		roomID, err := environment.Room(ctx, "login", "sam", "lea")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.Members(ctx, roomID, "sam")).To(HaveExactElements(
			HaveField("Person", "karo"), HaveField("Person", "sam"), HaveField("Person", "lea"),
		))
	})

	It("is refused for someone who isn't in the room", func() {
		roomID, err := environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())

		_, err = environment.Members(ctx, roomID, "sam")

		Expect(err).To(MatchError(models.ErrNoRoom))
	})
})
