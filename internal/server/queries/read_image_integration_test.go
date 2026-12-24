//go:build integration

package queries_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"errors"
	"sync/atomic"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("an image of a message", func() {
	var (
		roomID  uuid.UUID
		written commands.PostMessageResult
		content []byte
	)

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())

		content = integrationtest.Picture("the pixels")
		written, err = environment.PostImages(ctx, roomID, "sam", "look", commands.NewImage{Content: content, Description: "the error dialog"})
		Expect(err).NotTo(HaveOccurred())
	})

	imageID := func() uuid.UUID { return written.Images[written.Message.ID][0].ID }

	It("comes back with its pixels as they were sent, and with the type that the server found out", func() {
		image, err := environment.ReadImage(ctx, written.Message, imageID())

		Expect(err).NotTo(HaveOccurred())
		Expect(image.Content).To(Equal(content))
		Expect(image.ContentType).To(Equal("image/png"))
	})

	It("is only there through its own message and room", func() {
		otherRoomID, err := environment.Room(ctx, "other", "sam")
		Expect(err).NotTo(HaveOccurred())
		otherMessage, err := environment.Post(ctx, roomID, "sam", "no image here")
		Expect(err).NotTo(HaveOccurred())

		elsewhere := written.Message
		elsewhere.RoomID = otherRoomID
		nowhere := written.Message
		nowhere.RoomID = uuid.Must(uuid.NewV7())

		_, errOtherRoom := environment.ReadImage(ctx, elsewhere, imageID())
		_, errNoRoom := environment.ReadImage(ctx, nowhere, imageID())
		_, errOtherMessage := environment.ReadImage(ctx, otherMessage, imageID())
		_, errNoMessage := environment.ReadImage(ctx, models.Message{RoomID: roomID}, imageID())
		_, errNoImage := environment.ReadImage(ctx, written.Message, uuid.Must(uuid.NewV7()))

		Expect(errOtherRoom).To(MatchError(models.ErrNoMessage))
		Expect(errNoRoom).To(MatchError(models.ErrNoRoom))
		Expect(errOtherMessage).To(MatchError(models.ErrNoImage))
		Expect(errNoMessage).To(MatchError(models.ErrNoImage))
		Expect(errNoImage).To(MatchError(models.ErrNoImage))
	})

	It("is there for every member, and for nobody else", func() {
		nowhere := written.Message
		nowhere.RoomID = uuid.Must(uuid.NewV7())

		Expect(environment.ReadImageAsPerson(ctx, "sam", written.Message, imageID())).To(HaveField("Content", content))

		_, errOutsider := environment.ReadImageAsPerson(ctx, "lea", written.Message, imageID())
		_, errNoRoom := environment.ReadImageAsPerson(ctx, "lea", nowhere, imageID())

		Expect(errOutsider).To(Equal(models.ErrNoRoom))
		Expect(errNoRoom).To(Equal(models.ErrNoRoom))
	})

	It("is gone for a member from the moment they are removed, also for their own image", func() {
		sam, err := environment.Member(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())

		var removed atomic.Bool

		errs := integrationtest.AtOnce(20, func(index int) error {
			if index == 10 {
				err := environment.RemoveMember(ctx, sam, "karo")

				removed.Store(true)

				return err
			}

			wasRemoved := removed.Load()

			_, err := environment.ReadImageAsPerson(ctx, "sam", written.Message, imageID())
			if wasRemoved && err == nil {
				return errors.New("sam got the image after the removal")
			}

			return err
		})

		Expect(errs[10]).To(Succeed())
		Expect(errs).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrNoRoom))))
		Expect(environment.ReadImageAsPerson(ctx, "sam", written.Message, imageID())).Error().To(Equal(models.ErrNoRoom))
		Expect(environment.ReadImage(ctx, written.Message, imageID())).To(HaveField("Content", content), "it stays for the others")
	})

	It("is named wherever people read its message, and nowhere else", func() {
		_, err := environment.Post(ctx, roomID, "sam", "no image here")
		Expect(err).NotTo(HaveOccurred())

		history, err := environment.ReadHistory(ctx, roomID, uuid.Nil)

		Expect(err).NotTo(HaveOccurred())
		Expect(history.Images).To(And(HaveLen(1), HaveKeyWithValue(written.Message.ID,
			HaveExactElements(And(HaveField("ID", imageID()), HaveField("Description", "the error dialog"))))))
	})
})
