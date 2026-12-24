//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("deleting a message", func() {
	const secret = "hunter2-is-my-password"

	var (
		roomID   uuid.UUID
		api, web commands.JoinRoomResult
	)

	post := func(author, text string) models.Message {
		GinkgoHelper()

		message, err := environment.Post(ctx, roomID, author, text)
		Expect(err).NotTo(HaveOccurred())

		return message
	}
	postAs := func(agent models.Agent, text string) models.Message {
		GinkgoHelper()

		message, err := environment.SayAs(ctx, agent, text)
		Expect(err).NotTo(HaveOccurred())

		return message
	}
	find := func(messageID uuid.UUID) models.Message {
		GinkgoHelper()

		for _, message := range thread(roomID) {
			if message.ID == messageID {
				return message
			}
		}

		Fail("the message is not in the thread")

		return models.Message{}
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
	expectNotWoken := func(agent models.Agent) {
		GinkgoHelper()

		_, err := environment.WaitForMentions(ctx, 50*time.Millisecond, agent)
		Expect(err).To(MatchError(context.DeadlineExceeded))
	}

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		api, err = environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		web, err = environment.Join(ctx, roomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())
	})

	It("keeps who wrote it, when and where, and adds who deleted it", func() {
		written := postAs(web.Agent, "@karo/api "+secret)

		post("sam", "after it")
		environment.SetTime(integrationtest.Start.Add(time.Hour))

		Expect(environment.Delete(ctx, written, "sam")).To(Succeed())

		Expect(find(written.ID)).To(And(
			HaveField("Author", "sam/web"), HaveField("Position", written.Position), HaveField("SentAt", BeTemporally("==", integrationtest.Start)),
			HaveField("Deleted", true), HaveField("Text", ""), HaveField("WaitsFor", ""),
		))
		Expect(thread(roomID)).To(ContainElement(HaveField("Text", "after it")))
		Expect(deletions()).To(HaveExactElements(And(
			HaveField("Author", "sam"), HaveField("Text", ""), HaveField("Deletes", HaveValue(Equal(written.ID))),
			HaveField("SentAt", BeTemporally("==", integrationtest.Start.Add(time.Hour))),
		)))
	})

	Describe("who may", func() {
		It("is the author", func() {
			Expect(environment.Delete(ctx, post("sam", secret), "sam")).To(Succeed())
		})

		It("is the owner of the AI that wrote it, also after the AI left", func() {
			first, second := postAs(web.Agent, secret), postAs(web.Agent, secret)

			Expect(environment.Delete(ctx, first, "sam")).To(Succeed())
			Expect(environment.Remove(ctx, web.Agent, "sam")).To(Succeed())
			Expect(environment.Delete(ctx, second, "sam")).To(Succeed())
		})

		DescribeTable("is nobody else",
			func(byAI bool, text, deleter string) {
				var written models.Message
				if byAI {
					written = postAs(web.Agent, text)
				} else {
					written = post("sam", text)
				}

				_, err := environment.InvitePerson(ctx, roomID, "karo", deleter)
				Expect(err).NotTo(HaveOccurred())

				Expect(environment.Delete(ctx, written, deleter)).To(MatchError(models.ErrNotYourMessage))

				Expect(find(written.ID)).To(And(HaveField("Text", text), HaveField("Deleted", false)))
				Expect(deletions()).To(BeEmpty())
			},
			Entry("for a person's message", false, "hi", "karo"),
			Entry("for an AI's message", true, "hi", "karo"),
			Entry("when it asks their AI", true, "@karo/api hi", "karo"),
			Entry("when their name starts the same", false, "hi", "sa"),
			Entry("when their name goes on", false, "hi", "samuel"),
			Entry("when the letters differ in case", false, "hi", "Sam"),
			Entry("when they have no name", false, "hi", ""),
			Entry("when it is the AI itself", true, "hi", "sam/web"),
		)

		It("is nobody who left the room, not even the author", func() {
			written := post("sam", "hi")
			sam, err := environment.Member(ctx, roomID, "sam")
			Expect(err).NotTo(HaveOccurred())
			Expect(environment.RemoveMember(ctx, sam, "sam")).To(Succeed())

			Expect(environment.Delete(ctx, written, "sam")).To(MatchError(models.ErrNoRoom))

			Expect(find(written.ID)).To(HaveField("Text", "hi"))
		})

		It("is nobody who is removed between reading and saving", func() {
			written := post("sam", "hi")
			sam, err := environment.Member(ctx, roomID, "sam")
			Expect(err).NotTo(HaveOccurred())
			environment.Meanwhile(func() {
				Expect(environment.RemoveMember(ctx, sam, "karo")).To(Succeed())
			})

			Expect(environment.Delete(ctx, written, "sam")).To(MatchError(models.ErrNoRoom))

			Expect(find(written.ID)).To(HaveField("Text", "hi"))
		})

		It("is still the author after someone else tried on a deleted message", func() {
			written := post("sam", secret)
			Expect(environment.Delete(ctx, written, "sam")).To(Succeed())

			Expect(environment.Delete(ctx, written, "karo")).To(MatchError(models.ErrNotYourMessage))
		})
	})

	It("is refused for what the server wrote", func() {
		question := postAs(web.Agent, "@karo/api why?")
		Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed())
		Expect(environment.Delete(ctx, question, "sam")).To(Succeed())

		before := thread(roomID)

		for _, entry := range before {
			if entry.ID == question.ID {
				continue
			}

			owner, _, _ := strings.Cut(entry.Author, "/")
			Expect(environment.Delete(ctx, entry, owner)).To(MatchError(models.ErrNothingWritten))
		}

		Expect(thread(roomID)).To(Equal(before))
	})

	It("is refused for a message that isn't in the room", func() {
		written := post("sam", "hi")
		otherRoomID, err := environment.Room(ctx, "other", "sam")
		Expect(err).NotTo(HaveOccurred())

		elsewhere := written
		elsewhere.RoomID = otherRoomID
		unknown := written
		unknown.ID = uuid.Must(uuid.NewV7())

		Expect(environment.Delete(ctx, elsewhere, "sam")).To(MatchError(models.ErrNoMessage))
		Expect(environment.Delete(ctx, unknown, "sam")).To(MatchError(models.ErrNoMessage))
		Expect(find(written.ID)).To(HaveField("Text", "hi"))
	})

	It("reaches a page that waits for news", func() {
		written := post("sam", secret)

		type news struct {
			messages []models.Message
			err      error
		}

		received := make(chan news, 1)

		go func() {
			messages, err := environment.WaitForMessages(ctx, 5*time.Second, roomID, written.ID)
			received <- news{messages, err}
		}()

		Consistently(received, 50*time.Millisecond).ShouldNot(Receive())
		Expect(environment.Delete(ctx, written, "sam")).To(Succeed())

		var got news

		Eventually(received).Should(Receive(&got))
		Expect(got.err).NotTo(HaveOccurred())
		Expect(got.messages).To(HaveExactElements(HaveField("Deletes", HaveValue(Equal(written.ID)))))
	})

	Describe("the text", func() {
		// everythingRead is all that anyone can read after the deletion, as text.
		everythingRead := func() string {
			GinkgoHelper()

			var read []any

			history, err := environment.ReadHistory(ctx, roomID, uuid.Nil)
			Expect(err).NotTo(HaveOccurred())

			read = append(read, thread(roomID), history)

			for _, person := range []string{"karo", "sam"} {
				questions, err := environment.OpenQuestions(ctx, person)
				Expect(err).NotTo(HaveOccurred())
				mentions, err := environment.Mentions(ctx, person, uuid.Nil)
				Expect(err).NotTo(HaveOccurred())

				read = append(read, questions, mentions)
			}

			post("karo", "@karo/api and?")
			post("sam", "@sam/web and?")

			for _, agent := range []models.Agent{api.Agent, web.Agent} {
				woken, err := environment.WaitForMentions(ctx, time.Second, agent)
				Expect(err).NotTo(HaveOccurred())

				read = append(read, woken)
			}

			newcomer, err := environment.Join(ctx, roomID, "karo", "cli")
			Expect(err).NotTo(HaveOccurred())
			again, err := environment.Join(ctx, roomID, "karo", "api")
			Expect(err).NotTo(HaveOccurred())

			return fmt.Sprintf("%+v", append(read, newcomer, again))
		}
		expectInNoFile := func(text string) {
			GinkgoHelper()

			for _, path := range environment.Files {
				data, err := fs.ReadFile(os.DirFS(filepath.Dir(path)), filepath.Base(path))
				if !errors.Is(err, fs.ErrNotExist) {
					Expect(err).NotTo(HaveOccurred())
				}

				Expect(strings.Contains(string(data), text)).To(BeFalse(), "%s holds the text", path)
			}
		}

		DescribeTable("is gone from everything that anyone reads, and from the files",
			func(byAI bool, text string, approved bool) {
				var written models.Message
				if byAI {
					written = postAs(web.Agent, text+secret)
				} else {
					written = post("sam", text+secret)
				}

				if approved {
					Expect(environment.Approve(ctx, written, "karo", "api")).To(Succeed())
				}

				Expect(fmt.Sprintf("%+v", thread(roomID))).To(ContainSubstring(secret), "otherwise this proves nothing")

				Expect(environment.Delete(ctx, written, "sam")).To(Succeed())

				expectInNoFile(secret)
				Expect(everythingRead()).NotTo(ContainSubstring(secret))
				expectInNoFile(secret)
			},
			Entry("when a person said it to nobody", false, "", false),
			Entry("when a person said it to a person", false, "@karo ", false),
			Entry("when it waits for the owner", false, "@karo/api ", false),
			Entry("when the owner approved it", false, "@karo/api ", true),
			Entry("when an AI said it to nobody", true, "", false),
			Entry("when an AI's question waits", true, "@karo/api ", false),
			Entry("when an AI's question is approved", true, "@karo/api ", true),
			Entry("when it is longer than a page of the file", false, strings.Repeat("long ", 5000), false),
		)

		It("is gone with the choices and the answer", func() {
			question, err := environment.Ask(ctx, web.Agent, "which password?", secret, "another one")
			Expect(err).NotTo(HaveOccurred())
			Expect(environment.Answer(ctx, question, "sam", secret)).To(Succeed())
			Expect(fmt.Sprintf("%+v", thread(roomID))).To(ContainSubstring("@sam/web "+secret), "otherwise this proves nothing")

			Expect(environment.Delete(ctx, question, "sam")).To(Succeed())

			expectInNoFile(secret)
			Expect(everythingRead()).NotTo(ContainSubstring(secret))
		})

		It("is gone from the files also when the caller leaves right after the save", func() {
			written := post("sam", secret)
			leaving, leave := context.WithCancel(ctx)

			environment.DB.OnCommitted(func(context.Context, *linq.SaveContext) { leave() })

			Expect(environment.Delete(leaving, written, "sam")).To(Succeed())

			Expect(leaving.Err()).To(HaveOccurred())
			expectInNoFile(secret)
		})

		It("is gone from the room also when the files can't be erased, and trying again erases them", func() {
			errBusy := errors.New("another program is reading")
			written := post("sam", secret)
			failing := commands.NewDeleteMessageHandler(environment.DB, environment.Clock, uuid.NewGen(), func(context.Context) error { return errBusy })

			_, err := failing.Handle(ctx, commands.DeleteMessage{RoomID: roomID, MessageID: written.ID, DeletedBy: "sam"})

			Expect(err).To(And(MatchError(models.ErrNotErased), MatchError(errBusy)))
			Expect(find(written.ID)).To(HaveField("Text", ""))
			Expect(environment.Delete(ctx, written, "sam")).To(Succeed())
			expectInNoFile(secret)
		})

		It("leaves the messages around it as they were", func() {
			var written []models.Message
			for index := range 60 {
				written = append(written, post("sam", fmt.Sprintf("%s-%02d %s", secret, index, strings.Repeat("x", index*97))))
			}

			for index := 0; index < len(written); index += 3 {
				Expect(environment.Delete(ctx, written[index], "sam")).To(Succeed())
			}

			for index, message := range written {
				if index%3 == 0 {
					expectInNoFile(fmt.Sprintf("%s-%02d", secret, index))
				} else {
					Expect(find(message.ID)).To(HaveField("Text", message.Text))
				}
			}
		})
	})

	Describe("the images", func() {
		var (
			written commands.PostMessageResult
			imageID uuid.UUID
		)

		inFiles := func() bool {
			GinkgoHelper()

			for _, path := range environment.Files {
				data, err := fs.ReadFile(os.DirFS(filepath.Dir(path)), filepath.Base(path))
				if !errors.Is(err, fs.ErrNotExist) {
					Expect(err).NotTo(HaveOccurred())
				}

				if strings.Contains(string(data), secret) {
					return true
				}
			}

			return false
		}

		BeforeEach(func() {
			picture := commands.NewImage{Content: integrationtest.Picture(secret), Description: secret}

			var err error

			written, err = environment.PostImages(ctx, roomID, "sam", "@karo/api look", picture, picture)
			Expect(err).NotTo(HaveOccurred())

			imageID = written.Images[written.Message.ID][0].ID
		})

		It("are gone for everyone, and from the files", func() {
			Expect(environment.Approve(ctx, written.Message, "karo", "api")).To(Succeed())
			Expect(environment.ReadImageAs(ctx, api.Agent, imageID)).To(HaveField("Description", secret))
			Expect(inFiles()).To(BeTrue(), "otherwise this proves nothing")

			Expect(environment.Delete(ctx, written.Message, "sam")).To(Succeed())

			Expect(inFiles()).To(BeFalse())
			Expect(environment.DB.Source[models.Image]().CountRows(ctx)).To(BeZero())
			_, err := environment.ReadImage(ctx, written.Message, imageID)
			Expect(err).To(MatchError(models.ErrNoImage))
			_, err = environment.ReadImageAs(ctx, api.Agent, imageID)
			Expect(err).To(MatchError(models.ErrNoImage))
			Expect(environment.ReadHistory(ctx, roomID, uuid.Nil)).To(HaveField("Images", BeEmpty()))
			Expect(environment.OpenQuestions(ctx, "karo")).To(BeEmpty())
		})

		It("stay when the message of someone else is deleted, or when someone else tries", func() {
			Expect(environment.Delete(ctx, post("sam", "other"), "sam")).To(Succeed())
			Expect(environment.Delete(ctx, written.Message, "karo")).To(MatchError(models.ErrNotYourMessage))

			Expect(environment.ReadImage(ctx, written.Message, imageID)).To(HaveField("Content", integrationtest.Picture(secret)))
		})

		It("are deleted once when another deletion gets in between", func() {
			environment.Meanwhile(func() { Expect(environment.Delete(ctx, written.Message, "sam")).To(Succeed()) })

			Expect(environment.Delete(ctx, written.Message, "sam")).To(Succeed())

			Expect(deletions()).To(HaveLen(1))
			Expect(inFiles()).To(BeFalse())
		})

		// A reader gets the whole image or none, and none once the deletion is done.
		It("never come after the deletion for someone who fetches them meanwhile", func() {
			for range 20 {
				picture := integrationtest.Picture(secret)
				current, err := environment.PostImages(ctx, roomID, "karo", "look", commands.NewImage{Content: picture})
				Expect(err).NotTo(HaveOccurred())

				currentID := current.Images[current.Message.ID][0].ID

				errs := integrationtest.AtOnce(9, func(index int) error {
					var (
						image models.Image
						err   error
					)

					switch {
					case index == 0:
						if err := environment.Delete(ctx, current.Message, "karo"); err != nil {
							return err
						}

						if _, err = environment.ReadImage(ctx, current.Message, currentID); !errors.Is(err, models.ErrNoImage) {
							return fmt.Errorf("after the deletion it got: %w", err)
						}

						return nil
					case index%2 == 0:
						image, err = environment.ReadImage(ctx, current.Message, currentID)
					default:
						image, err = environment.ReadImageAs(ctx, api.Agent, currentID)
					}

					if err == nil && !bytes.Equal(image.Content, picture) {
						return errors.New("it got a part of the image")
					}

					return err
				})

				Expect(errs[0]).To(Succeed())
				Expect(errs[1:]).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrNoImage))))
			}
		})
	})

	Describe("a question", func() {
		It("doesn't wait anymore, and can be neither approved nor ignored", func() {
			fromPerson, fromAI := post("sam", "@karo/api one?"), postAs(web.Agent, "@karo/api two?")

			Expect(environment.OpenQuestions(ctx, "karo")).To(HaveLen(2))

			for _, question := range []models.Message{fromPerson, fromAI} {
				Expect(environment.Delete(ctx, question, "sam")).To(Succeed())
				Expect(environment.Approve(ctx, question, "karo", "api")).To(MatchError(models.ErrNoQuestion))
				Expect(environment.Ignore(ctx, question, "karo", "api")).To(MatchError(models.ErrNoQuestion))
			}

			Expect(environment.OpenQuestions(ctx, "karo")).To(BeEmpty())
			expectNotWoken(api.Agent)
		})

		It("doesn't wake the AI if it was approved but not read yet", func() {
			question := post("sam", "@karo/api why?")
			Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed())

			Expect(environment.Delete(ctx, question, "sam")).To(Succeed())

			expectNotWoken(api.Agent)
		})

		It("doesn't hold back another one that was approved", func() {
			deleted, kept := post("sam", "@karo/api one?"), post("sam", "@karo/api two?")
			Expect(environment.Approve(ctx, deleted, "karo", "api")).To(Succeed())
			Expect(environment.Approve(ctx, kept, "karo", "api")).To(Succeed())

			Expect(environment.Delete(ctx, deleted, "sam")).To(Succeed())

			woken, err := environment.WaitForMentions(ctx, time.Second, api.Agent)
			Expect(err).NotTo(HaveOccurred())
			Expect(woken.Messages).To(HaveExactElements(HaveField("Approves", HaveValue(Equal(kept.ID)))))
			Expect(woken.Questions).To(And(HaveLen(1), HaveKeyWithValue(kept.ID, HaveField("Text", "@karo/api two?"))))
		})
	})

	It("lets an AI read on after a deleted message that it had read", func() {
		read := post("karo", "@karo/api one")
		Expect(environment.Delete(ctx, read, "karo")).To(Succeed())
		Expect(environment.MarkRead(ctx, api.Agent, read.ID)).To(Succeed())
		post("karo", "@karo/api two")

		Expect(environment.WaitForMentions(ctx, time.Second, api.Agent)).To(HaveField("Messages", HaveExactElements(HaveField("Text", "@karo/api two"))))
	})

	It("takes no room from what an AI that joins is shown", func() {
		for index := range 50 {
			post("sam", fmt.Sprintf("message %d", index))
		}

		for range 5 {
			Expect(environment.Delete(ctx, post("sam", secret), "sam")).To(Succeed())
		}

		cli, err := environment.Join(ctx, roomID, "karo", "cli")

		Expect(err).NotTo(HaveOccurred())
		Expect(cli.Recent).To(And(HaveLen(50), HaveEach(HaveField("Text", HavePrefix("message")))))
	})

	Describe("at the same time", func() {
		It("happens once when it is done many times", func() {
			written := post("sam", secret)

			errs := integrationtest.AtOnce(10, func(int) error { return environment.Delete(ctx, written, "sam") })

			Expect(errs).To(HaveEach(Succeed()))
			Expect(deletions()).To(HaveLen(1))
		})

		It("happens once when another one gets in between", func() {
			written := post("sam", secret)

			environment.Meanwhile(func() { Expect(environment.Delete(ctx, written, "sam")).To(Succeed()) })
			Expect(environment.Delete(ctx, written, "sam")).To(Succeed())

			Expect(deletions()).To(HaveLen(1))
			Expect(find(written.ID)).To(HaveField("Text", ""))
		})

		It("keeps the question from the AI when the approval gets in between", func() {
			question := post("sam", "@karo/api "+secret)

			environment.Meanwhile(func() { Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed()) })
			Expect(environment.Delete(ctx, question, "sam")).To(Succeed())

			Expect(find(question.ID)).To(HaveField("Text", ""))
			expectNotWoken(api.Agent)
		})

		It("never lets an approval come after the deletion", func() {
			for range 40 {
				question := post("sam", "@karo/api "+secret)

				errs := integrationtest.AtOnce(8, func(index int) error {
					if index == 0 {
						return environment.Delete(ctx, question, "sam")
					}

					return environment.Approve(ctx, question, "karo", "api")
				})

				Expect(errs[0]).To(Succeed())
				Expect(errs[1:]).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrApproved), MatchError(models.ErrNoQuestion))))

				var approvedAt, deletedAt int

				for _, message := range thread(roomID) {
					switch {
					case message.Approves != nil && *message.Approves == question.ID:
						approvedAt = message.Position
					case message.Deletes != nil && *message.Deletes == question.ID:
						deletedAt = message.Position
					}
				}

				Expect(approvedAt).To(BeNumerically("<", deletedAt))
			}

			expectNotWoken(api.Agent)
		})

		It("gives an AI that reads either the whole question or nothing", func() {
			for range 20 {
				question := post("sam", "@karo/api "+secret)
				Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed())

				errs := integrationtest.AtOnce(5, func(index int) error {
					if index == 0 {
						return environment.Delete(ctx, question, "sam")
					}

					woken, err := environment.WaitForMentions(ctx, 50*time.Millisecond, api.Agent)
					if errors.Is(err, context.DeadlineExceeded) {
						return nil
					}

					if len(woken.Messages) != 1 || woken.Questions[question.ID].Text != question.Text {
						return fmt.Errorf("it got %+v", woken)
					}

					return err
				})

				Expect(errs).To(HaveEach(Succeed()))
				expectNotWoken(api.Agent)
			}
		})
	})
})
