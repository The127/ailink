//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"context"
	"errors"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("deleting an own image", func() {
	const secret = "hunter2-is-my-password"

	var (
		roomID   uuid.UUID
		written  models.Message
		imageIDs []uuid.UUID
	)

	picture := func(mark string) commands.NewImage {
		return commands.NewImage{Content: integrationtest.Picture(mark), Description: mark}
	}
	post := func(author, text string, images ...commands.NewImage) (models.Message, []uuid.UUID) {
		GinkgoHelper()

		posted, err := environment.PostImages(ctx, roomID, author, text, images...)
		Expect(err).NotTo(HaveOccurred())

		var ids []uuid.UUID
		for _, image := range posted.Images[posted.Message.ID] {
			ids = append(ids, image.ID)
		}

		return posted.Message, ids
	}
	leave := func(person string) {
		GinkgoHelper()

		member, err := environment.Member(ctx, roomID, person)
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.RemoveMember(ctx, member, person)).To(Succeed())
	}
	usedBy := func(person string) int {
		GinkgoHelper()

		list, err := environment.OwnImages(ctx, person)
		Expect(err).NotTo(HaveOccurred())

		return list.UsedBytes
	}
	deletions := func() []models.Message {
		var found []models.Message

		for _, message := range thread(roomID) {
			if message.Deletes != nil {
				found = append(found, message)
			}
		}

		return found
	}

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())

		written, imageIDs = post("sam", secret, picture(secret), picture(secret))
	})

	DescribeTable("deletes the message with its text and all its images, tells the room and frees the space",
		func(leavesBefore bool) {
			if leavesBefore {
				leave("sam")
			}

			environment.SetTime(integrationtest.Start.Add(time.Hour))

			Expect(environment.DeleteOwnImage(ctx, "sam", imageIDs[1])).To(Succeed())

			Expect(thread(roomID)).To(ContainElement(And(
				HaveField("ID", written.ID), HaveField("Position", written.Position), HaveField("Author", "sam"),
				HaveField("Deleted", true), HaveField("Text", ""),
			)))
			Expect(deletions()).To(HaveExactElements(And(
				HaveField("Author", "sam"), HaveField("Text", ""), HaveField("Deletes", HaveValue(Equal(written.ID))),
				HaveField("SentAt", BeTemporally("==", integrationtest.Start.Add(time.Hour))),
			)))
			Expect(environment.DB.Source[models.Image]().CountRows(ctx)).To(BeZero())
			Expect(usedBy("sam")).To(BeZero())
			expectInNoFile(secret)
		},
		Entry("in a room that the person is in", false),
		Entry("in a room that the person left", true),
	)

	It("keeps the person out of the room", func() {
		leave("sam")

		Expect(environment.DeleteOwnImage(ctx, "sam", imageIDs[0])).To(Succeed())

		_, err := environment.Member(ctx, roomID, "sam")
		Expect(err).To(MatchError(models.ErrNoRoom))
	})

	It("leaves other messages and their images alone", func() {
		_, otherIDs := post("sam", "another one", picture("other"))
		_, karosIDs := post("karo", "by karo", picture("karos"))

		Expect(environment.DeleteOwnImage(ctx, "sam", imageIDs[0])).To(Succeed())

		Expect(environment.ReadOwnImage(ctx, "sam", otherIDs[0])).To(HaveField("Content", integrationtest.Picture("other")))
		Expect(environment.ReadOwnImage(ctx, "karo", karosIDs[0])).To(HaveField("Content", integrationtest.Picture("karos")))
		Expect(thread(roomID)).To(ContainElements(HaveField("Text", "another one"), HaveField("Text", "by karo")))
	})

	DescribeTable("is the same as deleting none for everyone else",
		func(person string) {
			errOthers := environment.DeleteOwnImage(ctx, person, imageIDs[0])
			errMissing := environment.DeleteOwnImage(ctx, person, uuid.Must(uuid.NewV7()))

			Expect(errOthers).To(Equal(models.ErrNoImage))
			Expect(errMissing).To(Equal(models.ErrNoImage))
			Expect(deletions()).To(BeEmpty())
			Expect(environment.ReadOwnImage(ctx, "sam", imageIDs[0])).To(HaveField("Content", integrationtest.Picture(secret)))
		},
		Entry("who manages the room", "karo"),
		Entry("who isn't in it", "lea"),
		Entry("whose name starts the same", "sa"),
		Entry("whose name differs in case", "Sam"),
		Entry("who is an AI of the same person", "sam/web"),
		Entry("who has no name", ""),
	)

	It("doesn't delete the message of someone else, also if the image has the wrong owner", func() {
		_, err := environment.DB.ExecuteSQL(ctx, "UPDATE images SET person = 'lea'")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.DeleteOwnImage(ctx, "lea", imageIDs[0])).To(MatchError(models.ErrNoImage))

		Expect(deletions()).To(BeEmpty())
	})

	It("deletes the message of the person's AI, with the choices and the answer", func() {
		api, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		posted, err := mediatr.Send[commands.PostAsAgentResult](ctx, environment.Mediator, commands.PostAsAgent{
			SessionID: api.Agent.SessionID, Text: "which one?", Choices: []string{"the left one", "the right one"}, Images: []commands.NewImage{picture("shown")},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Answer(ctx, posted.Message, "karo", "the left one")).To(Succeed())

		imageID := posted.Images[posted.Message.ID][0].ID
		Expect(environment.DeleteOwnImage(ctx, "sam", imageID)).To(MatchError(models.ErrNoImage))
		Expect(environment.DeleteOwnImage(ctx, "karo", imageID)).To(Succeed())

		Expect(deletions()).To(HaveExactElements(And(HaveField("Author", "karo"), HaveField("Deletes", HaveValue(Equal(posted.Message.ID))))))
		Expect(usedBy("karo")).To(BeZero())
		expectInNoFile("the left one")
	})

	It("finds no image when it is done again", func() {
		leave("sam")
		Expect(environment.DeleteOwnImage(ctx, "sam", imageIDs[0])).To(Succeed())

		for _, imageID := range imageIDs {
			Expect(environment.DeleteOwnImage(ctx, "sam", imageID)).To(Equal(models.ErrNoImage))
		}

		Expect(deletions()).To(HaveLen(1))
	})

	It("reaches a page that waits for news", func() {
		leave("sam")

		last := thread(roomID)[len(thread(roomID))-1]
		received := make(chan []models.Message, 1)

		go func() {
			messages, _ := environment.WaitForMessages(ctx, 5*time.Second, roomID, last.ID)
			received <- messages
		}()

		Consistently(received, 50*time.Millisecond).ShouldNot(Receive())
		Expect(environment.DeleteOwnImage(ctx, "sam", imageIDs[0])).To(Succeed())

		Eventually(received).Should(Receive(HaveExactElements(HaveField("Deletes", HaveValue(Equal(written.ID))))))
	})

	It("is gone from the files also when the caller leaves right after the save", func() {
		leaving, cancel := context.WithCancel(ctx)

		environment.DB.OnCommitted(func(context.Context, *linq.SaveContext) { cancel() })

		Expect(environment.DeleteOwnImage(leaving, "sam", imageIDs[0])).To(Succeed())

		Expect(leaving.Err()).To(HaveOccurred())
		expectInNoFile(secret)
	})

	It("says so when the files can't be erased", func() {
		errBusy := errors.New("another program is reading")
		failing := commands.NewDeleteOwnImageHandler(environment.DB, environment.Clock, uuid.NewGen(), func(context.Context) error { return errBusy })

		_, err := failing.Handle(ctx, commands.DeleteOwnImage{ImageID: imageIDs[0], Person: "sam"})

		Expect(err).To(And(MatchError(models.ErrNotErased), MatchError(errBusy)))
		Expect(usedBy("sam")).To(BeZero())
	})

	Describe("at the same time", func() {
		It("happens once when it is done many times, for each image of the message", func() {
			leave("sam")

			errs := integrationtest.AtOnce(10, func(index int) error { return environment.DeleteOwnImage(ctx, "sam", imageIDs[index%2]) })

			Expect(errs).To(integrationtest.HaveOneWinner(models.ErrNoImage))
			Expect(deletions()).To(HaveLen(1))
			expectInNoFile(secret)
		})

		It("happens once when another one gets in between", func() {
			environment.Meanwhile(func() { Expect(environment.DeleteOwnImage(ctx, "sam", imageIDs[1])).To(Succeed()) })

			Expect(environment.DeleteOwnImage(ctx, "sam", imageIDs[0])).To(MatchError(models.ErrNoImage))

			Expect(deletions()).To(HaveLen(1))
			expectInNoFile(secret)
		})

		It("happens once when the message is deleted in the room in between", func() {
			environment.Meanwhile(func() { Expect(environment.Delete(ctx, written, "sam")).To(Succeed()) })

			Expect(environment.DeleteOwnImage(ctx, "sam", imageIDs[0])).To(MatchError(models.ErrNoImage))

			Expect(deletions()).To(HaveLen(1))
		})

		It("lets a deletion in the room succeed when it gets in between that one", func() {
			environment.Meanwhile(func() { Expect(environment.DeleteOwnImage(ctx, "sam", imageIDs[0])).To(Succeed()) })

			Expect(environment.Delete(ctx, written, "sam")).To(Succeed())

			Expect(deletions()).To(HaveLen(1))
		})

		It("works when the person leaves the room in between", func() {
			environment.Meanwhile(func() { leave("sam") })

			Expect(environment.DeleteOwnImage(ctx, "sam", imageIDs[0])).To(Succeed())

			Expect(deletions()).To(HaveLen(1))
			expectInNoFile(secret)
		})
	})
})
