//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("deleting a private message", func() {
	const secret = "hunter2-is-between-us"

	var (
		roomID uuid.UUID
		joined commands.JoinRoomResult
	)

	say := func(text string) models.PrivateMessage {
		GinkgoHelper()

		message, err := environment.SayPrivately(ctx, joined.Agent, "karo", text)
		Expect(err).NotTo(HaveOccurred())

		return message
	}
	answer := func(text string) models.PrivateMessage {
		GinkgoHelper()

		message, err := environment.SayPrivatelyAs(ctx, joined.Agent, text)
		Expect(err).NotTo(HaveOccurred())

		return message
	}
	remove := func(message models.PrivateMessage) error {
		return environment.DeletePrivately(ctx, joined.Agent, "karo", message.ID)
	}
	chat := func() []models.PrivateMessage {
		GinkgoHelper()

		history, err := environment.ReadPrivateHistory(ctx, joined.Agent, "karo", uuid.Nil)
		Expect(err).NotTo(HaveOccurred())

		return history.Messages
	}
	deletions := func() []models.PrivateMessage {
		GinkgoHelper()

		var found []models.PrivateMessage

		for _, message := range chat() {
			if message.Deletes != nil {
				found = append(found, message)
			}
		}

		return found
	}
	hasNews := func() bool {
		GinkgoHelper()

		result, err := mediatr.Send[queries.ListAgentsResult](ctx, environment.Mediator, queries.ListAgents{RoomID: roomID, Person: "karo"})
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Agents).To(HaveLen(1))

		return result.Agents[0].UnreadPrivateCount > 0
	}
	expectNotWoken := func(agent models.Agent) {
		GinkgoHelper()

		_, err := environment.WaitForPrivateMessagesAs(ctx, shortWait, agent)
		Expect(err).To(MatchError(context.DeadlineExceeded))
	}

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		joined, err = environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
	})

	It("keeps who wrote it, when and where, and adds an entry of the owner", func() {
		written := answer(secret)

		say("after it")
		environment.SetTime(integrationtest.Start.Add(time.Hour))

		Expect(remove(written)).To(Succeed())

		Expect(chat()).To(HaveExactElements(
			And(
				HaveField("ID", written.ID), HaveField("FromAgent", true), HaveField("SentAt", BeTemporally("==", integrationtest.Start)),
				HaveField("Deleted", true), HaveField("Text", ""),
			),
			And(HaveField("Text", "after it"), HaveField("Deleted", false)),
			And(
				HaveField("FromAgent", false), HaveField("Text", ""), HaveField("Deletes", HaveValue(Equal(written.ID))),
				HaveField("SentAt", BeTemporally("==", integrationtest.Start.Add(time.Hour))),
			),
		))
	})

	Describe("who may", func() {
		It("is nobody but the owner, who gets the usual answers for everything else", func() {
			other, err := environment.Join(ctx, roomID, "karo", "web")
			Expect(err).NotTo(HaveOccurred())
			inRoom, err := environment.Post(ctx, roomID, "karo", "in the room")
			Expect(err).NotTo(HaveOccurred())

			written := say(secret)

			Expect(environment.DeletePrivately(ctx, joined.Agent, "sam", written.ID)).To(MatchError(models.ErrNoAgent))
			Expect(environment.DeletePrivately(ctx, joined.Agent, "lea", written.ID)).To(MatchError(models.ErrNoRoom))
			Expect(environment.DeletePrivately(ctx, joined.Agent, "karo/api", written.ID)).To(MatchError(models.ErrNoRoom))
			Expect(environment.DeletePrivately(ctx, other.Agent, "karo", written.ID)).To(MatchError(models.ErrNoMessage))
			Expect(environment.DeletePrivately(ctx, joined.Agent, "karo", inRoom.ID)).To(MatchError(models.ErrNoMessage))

			Expect(privateTexts(joined.Agent, "karo")).To(Equal([]string{secret}))
		})

		It("is nobody who is removed from the room between reading and saving", func() {
			web, err := environment.Join(ctx, roomID, "sam", "web")
			Expect(err).NotTo(HaveOccurred())
			written, err := environment.SayPrivately(ctx, web.Agent, "sam", secret)
			Expect(err).NotTo(HaveOccurred())
			sam, err := environment.Member(ctx, roomID, "sam")
			Expect(err).NotTo(HaveOccurred())
			environment.Meanwhile(func() { Expect(environment.RemoveMember(ctx, sam, "karo")).To(Succeed()) })

			Expect(environment.DeletePrivately(ctx, web.Agent, "sam", written.ID)).To(MatchError(models.ErrNoRoom))

			Expect(storedPrivateMessages()).To(BeZero())
		})
	})

	It("is refused for the entry of a deletion", func() {
		Expect(remove(say(secret))).To(Succeed())

		Expect(remove(deletions()[0])).To(MatchError(models.ErrNothingWritten))

		Expect(chat()).To(HaveLen(2))
	})

	It("reaches a page that waits for news", func() {
		written := say(secret)

		type news struct {
			messages []models.PrivateMessage
			err      error
		}

		received := make(chan news, 1)

		go func() {
			messages, err := environment.WaitForPrivateMessages(ctx, longEnough, joined.Agent, "karo", written.ID)
			received <- news{messages, err}
		}()

		Consistently(received, shortWait).ShouldNot(Receive())
		Expect(remove(written)).To(Succeed())

		var got news

		Eventually(received).Should(Receive(&got))
		Expect(got.err).NotTo(HaveOccurred())
		Expect(got.messages).To(HaveExactElements(HaveField("Deletes", HaveValue(Equal(written.ID)))))
	})

	Describe("the text", func() {
		DescribeTable("is gone from everything that anyone reads, and from the files",
			func(byAI, read bool, text string) {
				write := say
				if byAI {
					write = answer
				}

				written := write(text)
				if read {
					Expect(environment.MarkPrivateReadAs(ctx, joined.Agent, written.ID)).To(Succeed())
					Expect(environment.MarkPrivateRead(ctx, joined.Agent, "karo", written.ID)).To(Succeed())
				}

				Expect(privateTexts(joined.Agent, "karo")).To(Equal([]string{text}), "otherwise this proves nothing")

				Expect(remove(written)).To(Succeed())

				expectInNoFile(secret)
				expectNotWoken(joined.Agent)

				all, err := environment.WaitForPrivateMessages(ctx, longEnough, joined.Agent, "karo", uuid.Nil)
				Expect(err).NotTo(HaveOccurred())
				again, err := environment.Join(ctx, roomID, "karo", "api")
				Expect(err).NotTo(HaveOccurred())
				expectNotWoken(again.Agent)

				Expect(again.PrivateRecent).To(BeEmpty())
				Expect(fmt.Sprintf("%+v", []any{all, chat()})).NotTo(ContainSubstring(secret))
				expectInNoFile(secret)
			},
			Entry("when the AI hasn't read it", false, false, secret),
			Entry("when the AI has read it", false, true, secret),
			Entry("when the AI wrote it and the owner hasn't read it", true, false, secret),
			Entry("when the AI wrote it and the owner has read it", true, true, secret),
			Entry("when it is longer than a page of the file", false, false, strings.Repeat("long ", 3000)+secret),
		)

		It("is gone from the files also when the caller leaves right after the save", func() {
			written := say(secret)
			leaving, leave := context.WithCancel(ctx)

			environment.DB.OnCommitted(func(context.Context, *linq.SaveContext) { leave() })

			Expect(environment.DeletePrivately(leaving, joined.Agent, "karo", written.ID)).To(Succeed())

			Expect(leaving.Err()).To(HaveOccurred())
			expectInNoFile(secret)
		})

		It("is gone from the chat also when the files can't be erased, and trying again erases them", func() {
			errBusy := errors.New("another program is reading")
			written := say(secret)
			failing := commands.NewDeletePrivateMessageHandler(environment.DB, environment.Clock, uuid.NewGen(), func(context.Context) error { return errBusy })

			_, err := failing.Handle(ctx, commands.DeletePrivateMessage{RoomID: roomID, AgentID: joined.Agent.ID, Owner: "karo", MessageID: written.ID})

			Expect(err).To(And(MatchError(models.ErrPrivateNotErased), MatchError(errBusy)))
			Expect(privateTexts(joined.Agent, "karo")).To(HaveEach(""))
			Expect(remove(written)).To(Succeed())
			expectInNoFile(secret)
			Expect(deletions()).To(HaveLen(1))
		})
	})

	Describe("for the AI", func() {
		It("takes only the deleted message out of what waits", func() {
			first, deleted := say("one"), say(secret)
			say("three")

			Expect(remove(deleted)).To(Succeed())

			Expect(environment.WaitForPrivateMessagesAs(ctx, longEnough, joined.Agent)).To(HaveExactElements(HaveField("Text", "one"), HaveField("Text", "three")))
			Expect(environment.MarkPrivateReadAs(ctx, joined.Agent, first.ID)).To(Succeed())
			Expect(environment.WaitForPrivateMessagesAs(ctx, longEnough, joined.Agent)).To(HaveExactElements(HaveField("Text", "three")))
		})

		It("goes on after a deleted message that it had read, without a repetition, also in a new session", func() {
			say("one")
			lastRead := say(secret)
			Expect(remove(lastRead)).To(Succeed())
			Expect(environment.MarkPrivateReadAs(ctx, joined.Agent, lastRead.ID)).To(Succeed())
			say("three")

			Expect(environment.WaitForPrivateMessagesAs(ctx, longEnough, joined.Agent)).To(HaveExactElements(HaveField("Text", "three")))

			again, err := environment.Join(ctx, roomID, "karo", "api")
			Expect(err).NotTo(HaveOccurred())
			Expect(again.PrivateRecent).To(HaveExactElements(HaveField("Text", "one")))
			Expect(environment.WaitForPrivateMessagesAs(ctx, longEnough, again.Agent)).To(HaveExactElements(HaveField("Text", "three")))
		})

		It("doesn't end a wait", func() {
			written := say(secret)
			Expect(environment.MarkPrivateReadAs(ctx, joined.Agent, written.ID)).To(Succeed())

			type news struct {
				messages []models.PrivateMessage
				err      error
			}

			woken := make(chan news, 1)

			go func() {
				messages, err := environment.WaitForPrivateMessagesAs(ctx, longEnough, joined.Agent)
				woken <- news{messages, err}
			}()

			Consistently(woken, shortWait).ShouldNot(Receive())
			Expect(remove(written)).To(Succeed())
			Consistently(woken, shortWait).ShouldNot(Receive())
			say("go on")

			var got news

			Eventually(woken).Should(Receive(&got))
			Expect(got.err).NotTo(HaveOccurred())
			Expect(got.messages).To(HaveExactElements(HaveField("Text", "go on")))
		})

		It("takes no room from what a new session is shown", func() {
			for index := range 50 {
				answer(fmt.Sprintf("message %d", index))
			}

			for range 3 {
				Expect(remove(answer(secret))).To(Succeed())
			}

			again, err := environment.Join(ctx, roomID, "karo", "api")

			Expect(err).NotTo(HaveOccurred())
			Expect(again.PrivateRecent).To(And(HaveLen(50), HaveEach(HaveField("Text", HavePrefix("message")))))
		})
	})

	It("takes back that there is something new for the owner, unless something else is", func() {
		first, second := answer("one"), answer("two")

		Expect(remove(first)).To(Succeed())
		Expect(hasNews()).To(BeTrue())
		Expect(remove(second)).To(Succeed())
		Expect(hasNews()).To(BeFalse())
	})

	Describe("at the same time", func() {
		It("happens once when it is done many times", func() {
			written := say(secret)

			errs := integrationtest.AtOnce(10, func(int) error { return remove(written) })

			Expect(errs).To(HaveEach(Succeed()))
			Expect(deletions()).To(HaveLen(1))
			expectInNoFile(secret)
		})

		It("happens once when another one gets in between", func() {
			written := say(secret)

			environment.Meanwhile(func() { Expect(remove(written)).To(Succeed()) })

			Expect(remove(written)).To(Succeed())

			Expect(deletions()).To(HaveLen(1))
			Expect(privateTexts(joined.Agent, "karo")).To(HaveEach(""))
		})

		It("gives an AI that reads either the whole message or nothing, and nothing after the deletion", func() {
			for range 20 {
				written := say(secret)

				errs := integrationtest.AtOnce(6, func(index int) error {
					if index == 1 {
						return environment.MarkPrivateReadAs(ctx, joined.Agent, written.ID)
					}

					if index == 0 {
						if err := remove(written); err != nil {
							return err
						}
					}

					messages, err := environment.WaitForPrivateMessagesAs(ctx, shortWait, joined.Agent)
					if errors.Is(err, context.DeadlineExceeded) {
						return nil
					}

					if index == 0 || len(messages) != 1 || messages[0].Text != secret {
						return fmt.Errorf("it got %+v: %w", messages, err)
					}

					return err
				})

				Expect(errs).To(HaveEach(Succeed()))
				Expect(chat()).To(HaveEach(HaveField("Text", "")))
			}

			expectInNoFile(secret)
		})

		It("stays deleted when the AI marks it as read between reading and saving", func() {
			written := say(secret)

			environment.Meanwhile(func() { Expect(environment.MarkPrivateReadAs(ctx, joined.Agent, written.ID)).To(Succeed()) })

			Expect(remove(written)).To(Succeed())

			Expect(privateTexts(joined.Agent, "karo")).To(Equal([]string{"", ""}))
		})

		It("stays deleted when it gets in between while the AI marks it as read", func() {
			written := say(secret)

			environment.Meanwhile(func() { Expect(remove(written)).To(Succeed()) })

			Expect(environment.MarkPrivateReadAs(ctx, joined.Agent, written.ID)).To(Succeed())

			Expect(privateTexts(joined.Agent, "karo")).To(Equal([]string{"", ""}))
			expectNotWoken(joined.Agent)
		})

		It("keeps the text from a new session that has read the chat but isn't saved yet", func() {
			written := answer(secret)
			code, err := environment.Invite(ctx, roomID, "karo", "api")
			Expect(err).NotTo(HaveOccurred())
			environment.Meanwhile(func() { Expect(remove(written)).To(Succeed()) })

			again, err := environment.JoinWith(ctx, code)

			Expect(err).NotTo(HaveOccurred())
			Expect(again.PrivateRecent).To(BeEmpty())
		})

		It("finds no AI when that is removed between reading and saving", func() {
			written := say(secret)

			environment.Meanwhile(func() { Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed()) })

			Expect(remove(written)).To(MatchError(models.ErrNoAgent))

			Expect(storedPrivateMessages()).To(BeZero())
			expectInNoFile(secret)
		})

		It("leaves nothing behind when it gets in between while the AI is removed", func() {
			written := say(secret)

			environment.Meanwhile(func() { Expect(remove(written)).To(Succeed()) })

			Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed())

			Expect(storedPrivateMessages()).To(BeZero())
			expectInNoFile(secret)
		})

		It("leaves nothing behind when both are done many times", func() {
			written := say(secret)

			errs := integrationtest.AtOnce(10, func(index int) error {
				if index%2 == 0 {
					return remove(written)
				}

				return environment.Remove(ctx, joined.Agent, "karo")
			})

			// If the AI goes away after a deletion has read it, the message is what's missing.
			Expect(errs).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrNoAgent), MatchError(models.ErrNoMessage))))
			Expect(storedPrivateMessages()).To(BeZero())
			expectInNoFile(secret)
		})
	})
})
