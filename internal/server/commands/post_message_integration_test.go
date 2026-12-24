//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"slices"
	"strings"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("posting a message", func() {
	var roomID uuid.UUID

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam", "Karo", "k_ro")
		Expect(err).NotTo(HaveOccurred())
	})

	It("is refused for a room that isn't there", func() {
		Expect(environment.Say(ctx, uuid.Must(uuid.NewV7()), "sam", "hello?")).To(MatchError(models.ErrNoRoom))
	})

	waitsFor := func(author, text string) []string {
		GinkgoHelper()

		message, err := environment.Post(ctx, roomID, author, text)
		Expect(err).NotTo(HaveOccurred())

		return message.WaitsForNames()
	}

	It("waits for the owner of a mentioned AI, unless the owner wrote it", func() {
		Expect(waitsFor("sam", "@karo/api why?")).To(HaveExactElements("karo/api"))
		Expect(waitsFor("karo", "@karo/api why?")).To(BeEmpty())
		Expect(waitsFor("sam", "@karo why? see karo/api and a@karo/api")).To(BeEmpty())
	})

	It("takes someone whose name only looks like the owner's for another person", func() {
		Expect(waitsFor("Karo", "@karo/api why?")).To(HaveExactElements("karo/api"))
		Expect(waitsFor("k_ro", "@karo/api why?")).To(HaveExactElements("karo/api"))
	})

	It("lets each owner decide for their own AIs", func() {
		Expect(environment.SaveSettings(ctx, "lea", true)).To(Succeed())

		Expect(waitsFor("sam", "@karo/api @lea/cli @karo/ci @sam/web who broke it?")).To(ConsistOf("karo/api", "karo/ci"))
	})

	It("follows the owner's choice for the room before the general one, and only in that room", func() {
		otherRoomID, err := environment.Room(ctx, "upload", "sam")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.SaveRoomSettings(ctx, roomID, "karo", true)).To(Succeed())
		Expect(waitsFor("sam", "@karo/api open here")).To(BeEmpty())
		Expect(environment.Post(ctx, otherRoomID, "sam", "@karo/api not there")).To(HaveField("WaitsFor", "karo/api"))

		Expect(environment.SaveSettings(ctx, "karo", true)).To(Succeed())
		Expect(environment.SaveRoomSettings(ctx, roomID, "karo", false)).To(Succeed())
		Expect(waitsFor("sam", "@karo/api closed here")).To(HaveExactElements("karo/api"))
		Expect(environment.Post(ctx, otherRoomID, "sam", "@karo/api open there")).To(HaveField("WaitsFor", ""))

		Expect(environment.ClearRoomSettings(ctx, roomID, "karo")).To(Succeed())
		Expect(waitsFor("sam", "@karo/api open again")).To(BeEmpty())
	})

	It("copes with as many mentions as fit in a request", func() {
		var text strings.Builder
		for index := range 6000 {
			fmt.Fprintf(&text, "@%d/a ", index)
		}

		Expect(waitsFor("sam", text.String())).To(HaveLen(6000))
	})

	It("either waits or goes through while the owner changes the settings, never both or neither", func() {
		api, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		errs := integrationtest.AtOnce(40, func(index int) error {
			switch index % 4 {
			case 0:
				return environment.SaveSettings(ctx, "karo", index%8 == 0)
			case 1:
				return environment.SaveRoomSettings(ctx, roomID, "karo", index%8 == 1)
			case 2:
				return environment.ClearRoomSettings(ctx, roomID, "karo")
			default:
				return environment.Say(ctx, roomID, "sam", "@karo/api why?")
			}
		})
		Expect(errs).To(HaveEach(Succeed()))
		Expect(environment.Say(ctx, roomID, "karo", "@karo/api and?")).To(Succeed())

		waiting, err := environment.OpenQuestions(ctx, "karo")
		Expect(err).NotTo(HaveOccurred())
		woken, err := environment.WaitForMentions(ctx, time.Second, api.Agent)
		Expect(err).NotTo(HaveOccurred())

		var asked, waitingOrDelivered []uuid.UUID

		for _, message := range thread(roomID) {
			if message.Author == "sam" && message.Event == nil {
				asked = append(asked, message.ID)
			}
		}

		for _, question := range waiting {
			waitingOrDelivered = append(waitingOrDelivered, question.MessageID)
		}

		for _, message := range woken.Messages {
			if message.Author == "sam" {
				waitingOrDelivered = append(waitingOrDelivered, message.ID)
			}
		}

		Expect(asked).To(HaveLen(10))
		Expect(waitingOrDelivered).To(ConsistOf(asked))
	})

	It("keeps every message when many are posted at once", func() {
		errs := integrationtest.AtOnce(30, func(int) error {
			return environment.Say(ctx, roomID, "sam", "x")
		})

		Expect(errs).To(HaveEach(Succeed()))

		seenIDs := map[uuid.UUID]bool{}

		for _, message := range thread(roomID) {
			if message.Event == nil {
				seenIDs[message.ID] = true
			}
		}

		Expect(seenIDs).To(HaveLen(30))
	})

	It("doesn't record that the person joined, because they did when they were invited", func() {
		before := happened(roomID)

		Expect(environment.Say(ctx, roomID, "sam", "hi")).To(Succeed())

		Expect(happenedSince(before, roomID)).To(Equal([]string{"sam: hi"}))
	})

	It("is refused for someone who isn't in the room", func() {
		Expect(environment.Say(ctx, roomID, "lea", "let me in")).To(MatchError(models.ErrNoRoom))
	})

	It("says nothing anymore after the person was removed, also when both happen at once", func() {
		before := happened(roomID)
		sam, err := environment.Member(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())

		errs := integrationtest.AtOnce(20, func(index int) error {
			if index == 10 {
				return environment.RemoveMember(ctx, sam, "karo")
			}

			return environment.Say(ctx, roomID, "sam", "x")
		})

		Expect(errs[10]).To(Succeed())
		Expect(errs).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrNoRoom))))

		lines := happenedSince(before, roomID)
		Expect(lines[len(lines)-1]).To(Equal("sam left"))
		// Besides the removal, each success is one message.
		Expect(lines).To(HaveLen(succeeded(errs)))
	})

	Describe("as a reply", func() {
		const secret = "hunter2-is-my-password"

		post := func(author, text string) models.Message {
			GinkgoHelper()

			message, err := environment.Post(ctx, roomID, author, text)
			Expect(err).NotTo(HaveOccurred())

			return message
		}

		It("names the message that it answers", func() {
			question := post("sam", "why?")

			reply, err := environment.Reply(ctx, roomID, "karo", "a unit is wrong", question.ID)

			Expect(err).NotTo(HaveOccurred())
			Expect(thread(roomID)).To(ContainElement(And(HaveField("ID", reply.ID), HaveField("RepliesTo", HaveValue(Equal(question.ID))))))
		})

		It("is refused in the same way for a message of another room and for one that isn't there", func() {
			otherRoomID, err := environment.Room(ctx, "other", "sam")
			Expect(err).NotTo(HaveOccurred())
			elsewhere, err := environment.Post(ctx, otherRoomID, "sam", "why?")
			Expect(err).NotTo(HaveOccurred())

			for _, answeredID := range []uuid.UUID{elsewhere.ID, uuid.Must(uuid.NewV7()), uuid.Nil} {
				_, err := environment.Reply(ctx, roomID, "karo", "because", answeredID)
				Expect(err).To(Equal(models.ErrNoMessage))
			}

			Expect(environment.ReadHistory(ctx, roomID, uuid.Nil)).To(HaveField("Messages", HaveEach(HaveField("Event", Not(BeNil())))))
		})

		It("is refused for what the server wrote", func() {
			api, err := environment.Join(ctx, roomID, "karo", "api")
			Expect(err).NotTo(HaveOccurred())

			question := post("sam", "@"+api.Agent.FullName()+" why?")
			Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed())
			Expect(environment.Delete(ctx, question, "sam")).To(Succeed())

			for _, entry := range thread(roomID) {
				if entry.IsWritten() {
					continue
				}

				_, err := environment.Reply(ctx, roomID, "karo", "because", entry.ID)
				Expect(err).To(MatchError(models.ErrNoMessage))
			}
		})

		It("keeps nothing of a message that is deleted before, while or after it is posted", func() {
			for range 20 {
				question := post("sam", secret)

				errs := integrationtest.AtOnce(8, func(index int) error {
					if index == 0 {
						return environment.Delete(ctx, question, "sam")
					}

					_, err := environment.Reply(ctx, roomID, "karo", "because", question.ID)

					return err
				})

				Expect(errs).To(HaveEach(Succeed()), "nobody loses what they wrote")

				read, err := environment.ReadHistory(ctx, roomID, uuid.Nil)
				Expect(err).NotTo(HaveOccurred())
				Expect(read.Answered).To(HaveKeyWithValue(question.ID, And(HaveField("Deleted", true), HaveField("Text", ""))))
				Expect(fmt.Sprintf("%+v", read)).NotTo(ContainSubstring(secret))
			}
		})

		It("doesn't say what it answered once it is deleted itself", func() {
			reply, err := environment.Reply(ctx, roomID, "karo", "because", post("sam", "why?").ID)
			Expect(err).NotTo(HaveOccurred())

			Expect(environment.Delete(ctx, reply, "karo")).To(Succeed())

			Expect(thread(roomID)).To(ContainElement(And(HaveField("ID", reply.ID), HaveField("RepliesTo", BeNil()))))
		})
	})

	Describe("with images", func() {
		It("keeps them in their order", func() {
			written, err := environment.PostImages(ctx, roomID, "sam", "look",
				commands.NewImage{Content: integrationtest.Picture("a"), Description: "first"},
				commands.NewImage{Content: integrationtest.Picture("b"), Description: "second"})

			Expect(err).NotTo(HaveOccurred())
			Expect(written.Images[written.Message.ID]).To(HaveExactElements(HaveField("Description", "first"), HaveField("Description", "second")))
		})

		It("stores only what the picture needs", func() {
			picture := integrationtest.Picture("a")
			written, err := environment.PostImages(ctx, roomID, "sam", "look", commands.NewImage{Content: append(picture, "52.5N 13.4E"...)})
			Expect(err).NotTo(HaveOccurred())

			Expect(environment.ReadImage(ctx, written.Message, written.Images[written.Message.ID][0].ID)).To(HaveField("Content", picture))
		})

		It("stores nothing if one of them is refused", func() {
			picture := commands.NewImage{Content: integrationtest.Picture("a")}

			_, errNoImage := environment.PostImages(ctx, roomID, "sam", "look", picture, commands.NewImage{Content: []byte("<svg/>")})
			_, errTooMany := environment.PostImages(ctx, roomID, "sam", "look", picture, picture, picture, picture, picture)
			_, errNoRoom := environment.PostImages(ctx, uuid.Must(uuid.NewV7()), "sam", "look", picture)

			Expect(errNoImage).To(MatchError(models.ErrBadImage))
			Expect(errTooMany).To(MatchError(models.ErrBadImage))
			Expect(errNoRoom).To(MatchError(models.ErrNoRoom))
			Expect(happened(roomID)).To(HaveEach(HaveSuffix(" joined")))
			Expect(environment.DB.Source[models.Image]().CountRows(ctx)).To(BeZero())
		})

		It("stores none for someone outside the room", func() {
			_, err := environment.PostImages(ctx, roomID, "eve", "look", commands.NewImage{Content: integrationtest.Picture("a")})

			Expect(err).To(Equal(models.ErrNoRoom))
			Expect(environment.DB.Source[models.Image]().CountRows(ctx)).To(BeZero())
		})

		It("stores none after its author was removed, also when both happen at once", func() {
			sam, err := environment.Member(ctx, roomID, "sam")
			Expect(err).NotTo(HaveOccurred())

			errs := integrationtest.AtOnce(10, func(index int) error {
				if index == 5 {
					return environment.RemoveMember(ctx, sam, "karo")
				}

				_, err := environment.PostImages(ctx, roomID, "sam", "look", commands.NewImage{Content: integrationtest.Picture("a")})

				return err
			})

			Expect(errs[5]).To(Succeed())
			Expect(errs).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrNoRoom))))

			posted := 0

			for index, err := range errs {
				if index != 5 && err == nil {
					posted++
				}
			}

			Expect(environment.DB.Source[models.Image]().CountRows(ctx)).To(BeEquivalentTo(posted))

			lines := happened(roomID)
			Expect(lines[len(lines)-1]).To(Equal("sam left"))
		})

		// The two are saved in one transaction. A reader who saw the message alone
		// would never hear of its images, because readers only ask for what is new.
		It("never shows the message without them, also to someone who reads meanwhile", func() {
			for range 20 {
				const sent = 4

				errs := integrationtest.AtOnce(8, func(index int) error {
					if index < sent {
						_, err := environment.PostImages(ctx, roomID, "sam", "look", commands.NewImage{Content: integrationtest.Picture("a")})
						return err
					}

					history, err := environment.ReadHistory(ctx, roomID, uuid.Nil)
					for _, message := range history.Messages {
						if message.Event == nil && len(history.Images[message.ID]) != 1 {
							return errors.New("a message came without its image")
						}
					}

					return err
				})

				Expect(errs).To(HaveEach(Succeed()))
			}
		})

		It("has no image without a message, because the database refuses it", func() {
			session := environment.DB.NewSession()
			Expect(session.Add(&models.Image{ID: uuid.Must(uuid.NewV7()), MessagePosition: 999, Content: []byte{}})).To(Succeed())

			Expect(session.SaveChanges(ctx)).To(MatchError(linq.ErrForeignKeyViolation))
		})

		Describe("and a limit for how much space they take", func() {
			picture := commands.NewImage{Content: integrationtest.Picture("a")}

			// postWithSpaceFor posts the pictures while a person can store no more than most of them.
			postWithSpaceFor := func(most int, postedRoomID uuid.UUID, author string, count int) error {
				handler := commands.NewPostMessageHandler(environment.DB, environment.Clock, uuid.NewGen(), most*len(picture.Content))
				_, err := handler.Handle(ctx, commands.PostMessage{
					RoomID: postedRoomID, Author: author, Text: "look", Images: slices.Repeat([]commands.NewImage{picture}, count),
				})

				return err
			}
			stored := func() int {
				GinkgoHelper()

				count, err := environment.DB.Source[models.Image]().CountRows(ctx)
				Expect(err).NotTo(HaveOccurred())

				return int(count)
			}

			It("takes as many as fit exactly, and then stores neither the message nor its images", func() {
				Expect(postWithSpaceFor(3, roomID, "sam", 1)).To(Succeed())
				Expect(postWithSpaceFor(3, roomID, "sam", 2)).To(Succeed())
				before := happened(roomID)

				Expect(postWithSpaceFor(3, roomID, "sam", 1)).To(MatchError(models.ErrNoImageSpace))

				Expect(happened(roomID)).To(Equal(before))
				Expect(stored()).To(Equal(3))
			})

			It("says how much space there is", func() {
				handler := commands.NewPostMessageHandler(environment.DB, environment.Clock, uuid.NewGen(), 1<<20)

				var large bytes.Buffer
				Expect((&png.Encoder{CompressionLevel: png.NoCompression}).Encode(&large, image.NewGray(image.Rect(0, 0, 1024, 1024)))).To(Succeed())

				_, err := handler.Handle(ctx, commands.PostMessage{RoomID: roomID, Author: "sam", Text: "look", Images: []commands.NewImage{{Content: large.Bytes()}}})

				Expect(err).To(MatchError(ContainSubstring("can take 1 MB")))
			})

			It("counts the images of one person in every room, also in one that they left", func() {
				otherRoomID, err := environment.Room(ctx, "upload", "sam")
				Expect(err).NotTo(HaveOccurred())
				Expect(postWithSpaceFor(2, roomID, "sam", 2)).To(Succeed())
				sam, err := environment.Member(ctx, roomID, "sam")
				Expect(err).NotTo(HaveOccurred())
				Expect(environment.RemoveMember(ctx, sam, "sam")).To(Succeed())

				Expect(postWithSpaceFor(2, otherRoomID, "sam", 1)).To(MatchError(models.ErrNoImageSpace))
				Expect(postWithSpaceFor(2, otherRoomID, "karo", 2)).To(Succeed())
			})

			It("keeps what is there when the limit is lowered, and takes text and other people's images", func() {
				Expect(postWithSpaceFor(3, roomID, "sam", 3)).To(Succeed())

				Expect(postWithSpaceFor(1, roomID, "sam", 1)).To(MatchError(models.ErrNoImageSpace))
				Expect(postWithSpaceFor(1, roomID, "sam", 0)).To(Succeed())
				Expect(postWithSpaceFor(1, roomID, "karo", 1)).To(Succeed())

				Expect(stored()).To(Equal(4))
			})

			It("has the space again after the message is deleted", func() {
				written, err := environment.PostImages(ctx, roomID, "sam", "look", picture, picture)
				Expect(err).NotTo(HaveOccurred())
				Expect(postWithSpaceFor(2, roomID, "sam", 1)).To(MatchError(models.ErrNoImageSpace))

				Expect(environment.Delete(ctx, written.Message, "sam")).To(Succeed())

				Expect(postWithSpaceFor(2, roomID, "sam", 2)).To(Succeed())
			})

			It("can't be passed by uploads at once", func() {
				for range 10 {
					before := stored()

					errs := integrationtest.AtOnce(8, func(int) error { return postWithSpaceFor(before+1, roomID, "sam", 1) })

					Expect(errs).To(integrationtest.HaveOneWinner(models.ErrNoImageSpace))
					Expect(stored()).To(Equal(before + 1))
				}
			})

			It("can't be passed by uploads while a message is deleted, and frees its space once", func() {
				for range 10 {
					current, err := environment.PostImages(ctx, roomID, "sam", "look", picture, picture)
					Expect(err).NotTo(HaveOccurred())

					most := stored()

					errs := integrationtest.AtOnce(8, func(index int) error {
						if index < 2 {
							return environment.Delete(ctx, current.Message, "sam")
						}

						return postWithSpaceFor(most, roomID, "sam", 1)
					})

					Expect(errs[:2]).To(HaveEach(Succeed()))
					Expect(errs[2:]).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrNoImageSpace))))
					Expect(stored()).To(BeNumerically("<=", most))

					for stored() < most {
						Expect(postWithSpaceFor(most, roomID, "sam", 1)).To(Succeed())
					}

					Expect(postWithSpaceFor(most, roomID, "sam", 1)).To(MatchError(models.ErrNoImageSpace))
				}
			})
		})
	})
})
