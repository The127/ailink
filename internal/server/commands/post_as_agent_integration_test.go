//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"slices"
	"strings"
	"time"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("an AI posting", func() {
	var (
		roomID uuid.UUID
		joined commands.JoinRoomResult
	)

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		joined, err = environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
	})

	post := func() (models.Message, error) {
		return environment.SayAs(ctx, joined.Agent, "on it")
	}

	It("signs the message with the AI's full name", func() {
		Expect(post()).To(HaveField("Author", "karo/api"))
	})

	It("keeps what its session reads while it posts", func() {
		first, err := environment.Post(ctx, roomID, "karo", "@karo/api why?")
		Expect(err).NotTo(HaveOccurred())
		second, err := environment.Post(ctx, roomID, "karo", "@karo/api and since when?")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.MarkRead(ctx, joined.Agent, first.ID)).To(Succeed())

		errs := integrationtest.AtOnce(20, func(index int) error {
			if index == 10 {
				return environment.MarkRead(ctx, joined.Agent, second.ID)
			}

			_, err := post()

			return err
		})

		Expect(errs).To(HaveEach(Succeed()))
		Expect(environment.FindAgent(ctx, joined.Token)).To(HaveField("Session.Row", SatisfyAll(
			HaveField("LastReadPosition", second.Position),
			// Which one it is depends on whether a post came after the reading.
			HaveField("AnsweredPosition", BeElementOf(first.Position, second.Position)),
		)))

		Expect(post()).Error().NotTo(HaveOccurred())
		Expect(environment.FindAgent(ctx, joined.Token)).To(HaveField("Session.Row.AnsweredPosition", second.Position))
	})

	It("is refused once the AI was removed", func() {
		Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed())

		_, err := post()

		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	It("is refused when its owner is away, also if its token was checked before", func() {
		environment.SetTime(integrationtest.Start.Add(integrationtest.OwnerLimit + 24*time.Hour))

		_, err := post()

		Expect(err).To(MatchError(models.ErrOwnerAway))
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"karo/api joined"}))
	})

	It("says nothing anymore after it was removed, also when both happen at once", func() {
		errs := integrationtest.AtOnce(20, func(index int) error {
			if index == 10 {
				return environment.Remove(ctx, joined.Agent, "karo")
			}

			_, err := post()

			return err
		})

		Expect(errs[10]).To(Succeed())
		Expect(errs).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrNoAgent))))

		lines := happenedSince(peopleCame, roomID)
		Expect(lines[len(lines)-1]).To(Equal("karo/api left"))
		// Besides the removal, each success is one message.
		Expect(lines).To(HaveLen(succeeded(errs) + 1))
	})

	It("is refused once a new session took its place, also when both happen at once", func() {
		errs := integrationtest.AtOnce(20, func(index int) error {
			if index == 10 {
				_, err := environment.Join(ctx, roomID, "karo", "api")
				return err
			}

			_, err := post()

			return err
		})
		_, late := post()

		Expect(errs[10]).To(Succeed())
		Expect(errs).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrNoAgent))))
		Expect(late).To(MatchError(models.ErrNoAgent))
		Expect(happenedSince(peopleCame, roomID)).To(HaveLen(succeeded(errs)))
	})

	It("keeps every message when the AI posts many at once", func() {
		errs := integrationtest.AtOnce(20, func(int) error {
			_, err := post()
			return err
		})

		Expect(errs).To(HaveEach(Succeed()))

		lines := happenedSince(peopleCame, roomID)
		Expect(lines).To(HaveLen(21))
		Expect(lines[0]).To(Equal("karo/api joined"))
		Expect(lines[1:]).To(HaveEach("karo/api: on it"))
	})

	Describe("a reply", func() {
		ask := func(author, text string) models.Message {
			GinkgoHelper()

			question, err := environment.Post(ctx, roomID, author, text)
			Expect(err).NotTo(HaveOccurred())

			return question
		}
		reply := func(answeredID uuid.UUID) error {
			_, err := environment.ReplyAs(ctx, joined.Agent, "on it", answeredID)
			return err
		}

		It("names the message that it answers", func() {
			question := ask("karo", "@karo/api why?")

			Expect(environment.ReplyAs(ctx, joined.Agent, "on it", question.ID)).To(HaveField("RepliesTo", HaveValue(Equal(question.ID))))
		})

		It("can answer what waited for the owner only after the approval", func() {
			question := ask("sam", "@karo/api why?")
			Expect(reply(question.ID)).To(Equal(models.ErrNoMessage))

			Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed())

			Expect(reply(question.ID)).To(Succeed())
		})

		It("is refused in the same way for everything else that the AI can't see", func() {
			otherRoomID, err := environment.Room(ctx, "other", "sam")
			Expect(err).NotTo(HaveOccurred())
			elsewhere, err := environment.Post(ctx, otherRoomID, "sam", "why?")
			Expect(err).NotTo(HaveOccurred())

			deleted := ask("sam", "why?")
			Expect(environment.Delete(ctx, deleted, "sam")).To(Succeed())

			for _, answeredID := range []uuid.UUID{elsewhere.ID, deleted.ID, uuid.Must(uuid.NewV7()), thread(roomID)[0].ID} {
				Expect(reply(answeredID)).To(Equal(models.ErrNoMessage))
			}
		})

		It("is either refused or kept without the text when the message is deleted at that moment", func() {
			question := ask("sam", "why?")

			errs := integrationtest.AtOnce(20, func(index int) error {
				if index == 10 {
					return environment.Delete(ctx, question, "sam")
				}

				return reply(question.ID)
			})

			Expect(errs[10]).NotTo(HaveOccurred())
			Expect(errs).To(HaveEach(Or(BeNil(), Equal(models.ErrNoMessage))))

			history, err := environment.ReadHistory(ctx, roomID, uuid.Nil)
			Expect(err).NotTo(HaveOccurred())

			replies := slices.DeleteFunc(history.Messages, func(message models.Message) bool { return message.RepliesTo == nil })
			Expect(replies).To(HaveLen(succeeded(errs) - 1))

			if len(replies) > 0 {
				Expect(history.Answered).To(HaveKeyWithValue(question.ID, HaveField("Text", "")))
			}
		})

		It("can answer the owner's choice, and loses its text with the question", func() {
			question, err := environment.Ask(ctx, joined.Agent, "Which way?", "Retry", "Give up")
			Expect(err).NotTo(HaveOccurred())
			Expect(environment.Answer(ctx, question, "karo", "Retry")).To(Succeed())

			history, err := environment.ReadHistory(ctx, roomID, uuid.Nil)
			Expect(err).NotTo(HaveOccurred())

			answer := history.Messages[len(history.Messages)-1]
			Expect(reply(answer.ID)).To(Succeed())
			Expect(environment.Delete(ctx, question, "karo")).To(Succeed())

			Expect(environment.ReadHistory(ctx, roomID, uuid.Nil)).To(
				HaveField("Answered", HaveKeyWithValue(answer.ID, HaveField("Text", ""))))
		})
	})

	Describe("with images", func() {
		picture := commands.NewImage{Content: integrationtest.Picture("a"), Description: "the dialog"}

		// postWithSpaceFor posts the pictures while a person can store no more than most of them.
		postWithSpaceFor := func(most, count int) error {
			handler := commands.NewPostAsAgentHandler(environment.DB, environment.Clock, uuid.NewGen(), integrationtest.OwnerLimit, most*len(picture.Content))
			_, err := handler.Handle(ctx, commands.PostAsAgent{
				SessionID: joined.Agent.SessionID, Text: "look", Images: slices.Repeat([]commands.NewImage{picture}, count),
			})

			return err
		}
		stored := func() int {
			GinkgoHelper()

			count, err := environment.DB.Source[models.Image]().CountRows(ctx)
			Expect(err).NotTo(HaveOccurred())

			return int(count)
		}

		It("keeps them in their order, and everyone in the room can see them", func() {
			posted, err := environment.PostImagesAs(ctx, joined.Agent, "look", picture,
				commands.NewImage{Content: integrationtest.Picture("b"), Description: " the list "})
			Expect(err).NotTo(HaveOccurred())

			images := posted.Images[posted.Message.ID]
			Expect(images).To(HaveExactElements(HaveField("Description", "the dialog"), HaveField("Description", "the list")))

			history, err := environment.ReadHistory(ctx, roomID, uuid.Nil)
			Expect(err).NotTo(HaveOccurred())
			Expect(history.Images).To(HaveKeyWithValue(posted.Message.ID, Equal(images)))
			Expect(environment.ReadImageAsPerson(ctx, "sam", posted.Message, images[1].ID)).To(HaveField("Content", integrationtest.Picture("b")))
		})

		It("removes what the picture doesn't need", func() {
			posted, err := environment.PostImagesAs(ctx, joined.Agent, "look",
				commands.NewImage{Content: append(integrationtest.Picture("a"), "52.5N 13.4E"...), Description: "the dialog"})
			Expect(err).NotTo(HaveOccurred())

			Expect(environment.ReadImage(ctx, posted.Message, posted.Images[posted.Message.ID][0].ID)).To(HaveField("Content", integrationtest.Picture("a")))
		})

		DescribeTable("stores nothing if one can't be posted",
			func(reason string, images ...commands.NewImage) {
				_, err := environment.PostImagesAs(ctx, joined.Agent, "look", images...)

				Expect(err).To(MatchError(models.ErrBadImage))
				Expect(err).To(MatchError(ContainSubstring(reason)))
				Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"karo/api joined"}))
				Expect(stored()).To(BeZero())
			},
			Entry("because it has no description", "describe each image", picture, commands.NewImage{Content: integrationtest.Picture("b")}),
			Entry("because its description is empty", "describe each image", commands.NewImage{Content: integrationtest.Picture("b"), Description: " \n"}),
			Entry("because its description is too long", "500 characters",
				commands.NewImage{Content: integrationtest.Picture("b"), Description: strings.Repeat("x", models.LongestImageDescription+1)}),
			Entry("because it is an SVG", "no PNG, JPEG, GIF or WebP", picture, commands.NewImage{Content: []byte("<svg/>"), Description: "a drawing"}),
			Entry("because it is too large", "larger than 5 MB",
				commands.NewImage{Content: append(integrationtest.Picture("b"), make([]byte, models.MostImageBytes)...), Description: "large"}),
			Entry("because there are too many", "can have 4", picture, picture, picture, picture, picture),
		)

		It("is refused once the AI was removed, and stores none of them", func() {
			Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed())

			Expect(environment.PostImagesAs(ctx, joined.Agent, "look", picture)).Error().To(MatchError(models.ErrNoAgent))

			Expect(stored()).To(BeZero())
		})

		It("stores the images of its messages and no others when it is removed at that moment", func() {
			errs := integrationtest.AtOnce(20, func(index int) error {
				if index == 10 {
					return environment.Remove(ctx, joined.Agent, "karo")
				}

				_, err := environment.PostImagesAs(ctx, joined.Agent, "look", picture)

				return err
			})

			Expect(errs[10]).To(Succeed())
			Expect(errs).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrNoAgent))))
			Expect(stored()).To(Equal(succeeded(errs) - 1))
		})

		It("goes away with the message, which its owner can delete", func() {
			posted, err := environment.PostImagesAs(ctx, joined.Agent, "look", picture)
			Expect(err).NotTo(HaveOccurred())

			Expect(environment.Delete(ctx, posted.Message, "sam")).To(MatchError(models.ErrNotYourMessage))
			Expect(stored()).To(Equal(1))
			Expect(environment.Delete(ctx, posted.Message, "karo")).To(Succeed())

			Expect(stored()).To(BeZero())
		})

		It("counts them toward the space of the owner, together with the owner's own", func() {
			_, err := environment.PostImages(ctx, roomID, "karo", "look", picture)
			Expect(err).NotTo(HaveOccurred())
			_, err = environment.PostImages(ctx, roomID, "sam", "look", picture)
			Expect(err).NotTo(HaveOccurred())

			Expect(postWithSpaceFor(2, 1)).To(Succeed())

			before := happened(roomID)

			Expect(postWithSpaceFor(2, 1)).To(MatchError(models.ErrNoImageSpace))

			Expect(happened(roomID)).To(Equal(before))
			Expect(postWithSpaceFor(2, 0)).To(Succeed())
			Expect(environment.OwnImages(ctx, "karo")).To(HaveField("UsedBytes", 2*len(picture.Content)))
		})

		It("can't pass the space of the owner by uploads of the AI and the owner at once", func() {
			for range 10 {
				before := stored()
				most := before + 1

				errs := integrationtest.AtOnce(8, func(index int) error {
					if index%2 == 0 {
						return postWithSpaceFor(most, 1)
					}

					handler := commands.NewPostMessageHandler(environment.DB, environment.Clock, uuid.NewGen(), most*len(picture.Content))
					_, err := handler.Handle(ctx, commands.PostMessage{RoomID: roomID, Author: "karo", Text: "look", Images: []commands.NewImage{picture}})

					return err
				})

				Expect(errs).To(integrationtest.HaveOneWinner(models.ErrNoImageSpace))
				Expect(stored()).To(Equal(most))
			}
		})
	})
})

func succeeded(errs []error) int {
	count := 0

	for _, err := range errs {
		if err == nil {
			count++
		}
	}

	return count
}
