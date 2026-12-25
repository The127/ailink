//go:build integration

package queries_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("someone's own image", func() {
	var (
		roomID  uuid.UUID
		imageID uuid.UUID
		content []byte
	)

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())

		content = integrationtest.Picture("the pixels")
		posted, err := environment.PostImages(ctx, roomID, "sam", "look", commands.NewImage{Content: content})
		Expect(err).NotTo(HaveOccurred())

		imageID = posted.Images[posted.Message.ID][0].ID
	})

	It("is there for who added it, in the room and after they left it", func() {
		Expect(environment.ReadOwnImage(ctx, "sam", imageID)).To(And(HaveField("Content", content), HaveField("ContentType", "image/png")))

		sam, err := environment.Member(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.RemoveMember(ctx, sam, "karo")).To(Succeed())

		Expect(environment.ReadOwnImage(ctx, "sam", imageID)).To(And(HaveField("Content", content), HaveField("ContentType", "image/png")))
	})

	DescribeTable("is the same as none for everyone else",
		func(person string) {
			_, errOthers := environment.ReadOwnImage(ctx, person, imageID)
			_, errMissing := environment.ReadOwnImage(ctx, person, uuid.Must(uuid.NewV7()))

			Expect(errOthers).To(Equal(models.ErrNoImage))
			Expect(errMissing).To(Equal(models.ErrNoImage))
		},
		Entry("who is in the room", "karo"),
		Entry("who isn't", "lea"),
		Entry("whose name starts the same", "sa"),
		Entry("whose name differs in case", "Sam"),
		Entry("who is an AI of the same person", "sam/web"),
		Entry("who has no name", ""),
	)
})
