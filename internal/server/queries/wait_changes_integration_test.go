//go:build integration

package queries_test

import (
	"ailink/internal/server/hub"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"context"
	"strconv"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("waiting for changes", func() {
	var (
		roomID uuid.UUID
		api    models.Agent
	)

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		joined, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		api = joined.Agent
	})

	// changedFor returns what changes for each of the people while something happens.
	changedFor := func(something func(), people ...string) map[string][]hub.List {
		GinkgoHelper()

		marks := map[string]string{}
		for _, person := range people {
			_, marks[person] = environment.Hub.ChangedSince(person, "")
		}

		something()

		changed := map[string][]hub.List{}

		for _, person := range people {
			lists, mark := environment.Hub.ChangedSince(person, marks[person])
			if mark != marks[person] {
				changed[person] = lists
			}
		}

		return changed
	}

	member := func(person string) models.RoomMember {
		GinkgoHelper()

		found, err := environment.Member(ctx, roomID, person)
		Expect(err).NotTo(HaveOccurred())

		return found
	}

	say := func(author, text string) models.Message {
		GinkgoHelper()

		message, err := environment.Post(ctx, roomID, author, text)
		Expect(err).NotTo(HaveOccurred())

		return message
	}

	written := []hub.List{hub.Rooms, hub.Agents, hub.Questions, hub.Mentions}
	entry := []hub.List{hub.Rooms, hub.Members, hub.Agents, hub.Questions, hub.Mentions}

	It("starts with every list", func() {
		result, err := environment.WaitForChanges(ctx, time.Second, "karo", "")

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Lists).To(ConsistOf(hub.Rooms, hub.Members, hub.Agents, hub.Questions, hub.PermissionRequests, hub.Mentions, hub.PrivateNews))
	})

	It("waits until something changes", func() {
		_, mark := environment.Hub.ChangedSince("karo", "")

		shortly(func() { Expect(environment.Say(ctx, roomID, "sam", "hi")).To(Succeed()) })

		result, err := environment.WaitForChanges(ctx, 5*time.Second, "karo", mark)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Lists).To(Equal(written))
	})

	It("returns at once what changed between two waits", func() {
		first, err := environment.WaitForChanges(ctx, time.Second, "karo", "")
		Expect(err).NotTo(HaveOccurred())
		say("sam", "hi")

		second, err := environment.WaitForChanges(ctx, time.Second, "karo", first.Mark)

		Expect(err).NotTo(HaveOccurred())
		Expect(second.Lists).To(Equal(written))
	})

	It("lets someone miss nothing when much changes at once", func() {
		const count = 30

		changed := make(chan []error, 1)

		go func() {
			changed <- integrationtest.AtOnce(count*3, func(index int) error {
				switch index % 3 {
				case 0:
					_, err := environment.InvitePerson(ctx, roomID, "karo", "guest"+strconv.Itoa(index))
					return err
				case 1:
					_, err := environment.SayAs(ctx, api, "@karo ready")
					return err
				default:
					_, err := environment.Room(ctx, strconv.Itoa(index))
					return err
				}
			})
		}()

		// Like the browser: it only loads what it is told to, and then waits again.
		var (
			members, rooms, mentions int

			mark        string
			mentionedAt uuid.UUID
		)

		for members < count+2 || rooms < count+1 || mentions < count {
			result, err := environment.WaitForChanges(ctx, 5*time.Second, "karo", mark)
			Expect(err).NotTo(HaveOccurred(), "saw %d members, %d rooms and %d mentions", members, rooms, mentions)

			mark = result.Mark

			for _, list := range result.Lists {
				switch list {
				case hub.Members:
					found, err := environment.Members(ctx, roomID, "karo")
					Expect(err).NotTo(HaveOccurred())

					members = len(found)
				case hub.Rooms:
					found, err := mediatr.Send[queries.ListRoomsResult](ctx, environment.Mediator, queries.ListRooms{Person: "karo"})
					Expect(err).NotTo(HaveOccurred())

					rooms = len(found.Rooms)
				case hub.Mentions:
					found, err := environment.Mentions(ctx, "karo", mentionedAt)
					Expect(err).NotTo(HaveOccurred())

					mentions += len(found.Mentions)
					mentionedAt = found.LastMessageID
				}
			}
		}

		Expect(<-changed).To(HaveEach(Succeed()))
	})

	It("tells everyone in the room and nobody else what the room can see", func() {
		for _, change := range []struct {
			name      string
			something func()
			lists     []hub.List
		}{
			{"a message", func() { say("sam", "hi") }, written},
			{"a deletion", func() { Expect(environment.Delete(ctx, say("sam", "oops"), "sam")).To(Succeed()) }, entry},
			{"a new AI", func() { _, err := environment.Join(ctx, roomID, "karo", "web"); Expect(err).NotTo(HaveOccurred()) }, entry},
			{"a closed room", func() { _, err := environment.CloseRoom(ctx, roomID, "sam"); Expect(err).NotTo(HaveOccurred()) }, []hub.List{hub.Rooms}},
			{"another name", func() {
				_, err := environment.RenameRoom(ctx, roomID, "sam", "login", "sign-in")
				Expect(err).NotTo(HaveOccurred())
			}, entry},
			{"a new manager", func() { Expect(environment.HandOver(ctx, member("sam"), "karo")).To(Succeed()) }, entry},
			{"an AI that got a message", func() {
				Expect(environment.MarkRead(ctx, api, say("karo", "@karo/api why?").ID)).To(Succeed())
			}, written},
		} {
			// Karo owns the AI that some of it is about, so sam stands for the room.
			Expect(changedFor(change.something, "sam", "lea")).To(Equal(map[string][]hub.List{"sam": change.lists}), change.name)
		}
	})

	It("tells the room when the AI starts to listen, but not every time it asks", func() {
		listen := func() {
			_, err := environment.WaitForMentions(ctx, 50*time.Millisecond, api)
			Expect(err).To(MatchError(context.DeadlineExceeded))
		}

		Expect(changedFor(listen, "karo", "sam", "lea")).To(Equal(map[string][]hub.List{"karo": {hub.Agents}, "sam": {hub.Agents}}))
		Expect(changedFor(listen, "karo", "sam", "lea")).To(BeEmpty())
	})

	It("tells an invited person of the room", func() {
		invite := func() {
			_, err := environment.InvitePerson(ctx, roomID, "karo", "lea")
			Expect(err).NotTo(HaveOccurred())
		}

		Expect(changedFor(invite, "lea")).To(HaveKeyWithValue("lea", ContainElement(hub.Rooms)))
	})

	It("tells only the owner what the AI wants to do", func() {
		var requestID uuid.UUID

		ask := func() {
			var err error

			requestID, err = environment.AskPermission(ctx, api, "ls", true)
			Expect(err).NotTo(HaveOccurred())
		}
		answer := func() { Expect(environment.AnswerPermission(ctx, requestID, "karo", true)).To(Succeed()) }

		onlyOwner := map[string][]hub.List{"karo": {hub.PermissionRequests}}
		Expect(changedFor(ask, "karo", "sam", "lea")).To(Equal(onlyOwner))
		Expect(changedFor(answer, "karo", "sam", "lea")).To(Equal(onlyOwner))
	})

	It("tells only the owner of the private chat", func() {
		var fromAgent, fromOwner models.PrivateMessage

		inPrivate := []hub.List{hub.Rooms, hub.Agents, hub.PrivateNews}

		for _, step := range []struct {
			name      string
			something func() error
			lists     []hub.List
		}{
			{"the AI writes", func() (err error) {
				fromAgent, err = environment.SayPrivatelyAs(ctx, api, "between us")
				return err
			}, inPrivate},
			{"the owner reads it", func() error { return environment.MarkPrivateRead(ctx, api, "karo", fromAgent.ID) }, inPrivate},
			{"the owner deletes it", func() error { return environment.DeletePrivately(ctx, api, "karo", fromAgent.ID) }, inPrivate},
			{"the owner writes", func() (err error) {
				fromOwner, err = environment.SayPrivately(ctx, api, "karo", "thanks")
				return err
			}, nil},
			{"the AI reads it", func() error { return environment.MarkPrivateReadAs(ctx, api, fromOwner.ID) }, nil},
		} {
			changed := changedFor(func() { Expect(step.something()).To(Succeed(), step.name) }, "karo", "sam", "lea")

			if step.lists == nil {
				Expect(changed).To(BeEmpty(), step.name)
			} else {
				Expect(changed).To(Equal(map[string][]hub.List{"karo": step.lists}), step.name)
			}
		}
	})

	It("tells only the person what they read or ignored, for their other tabs", func() {
		question := say("sam", "@karo/api why?")

		read := func() { Expect(environment.ReadUpTo(ctx, question, "karo")).To(Succeed()) }
		ignore := func() { Expect(environment.Ignore(ctx, question, "karo", "api")).To(Succeed()) }

		Expect(changedFor(read, "karo", "sam")).To(Equal(map[string][]hub.List{"karo": {hub.Rooms}}))
		Expect(changedFor(ignore, "karo", "sam")).To(Equal(map[string][]hub.List{"karo": {hub.Questions}}))
	})

	It("tells nobody of a command that is refused", func() {
		refused := func() {
			Expect(environment.ReadUpTo(ctx, models.Message{RoomID: roomID, ID: uuid.Must(uuid.NewV7())}, "sam")).To(MatchError(models.ErrNoMessage))
		}

		Expect(changedFor(refused, "karo", "sam")).To(BeEmpty())
	})

	It("tells someone who is removed while they wait that they are gone, and nothing afterwards", func() {
		_, err := environment.Join(ctx, roomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())

		_, mark := environment.Hub.ChangedSince("sam", "")
		sam := member("sam")
		removed := make(chan struct{})

		shortly(func() {
			defer close(removed)

			Expect(environment.RemoveMember(ctx, sam, "karo")).To(Succeed())
		})

		result, err := environment.WaitForChanges(ctx, 5*time.Second, "sam", mark)
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Lists).To(ContainElement(hub.Rooms))
		Expect(result.Lists).NotTo(ContainElement(hub.Members))
		Eventually(removed).Should(BeClosed())

		afterwards := func() {
			Expect(environment.MarkRead(ctx, api, say("karo", "@sam @karo/api now that sam is gone").ID)).To(Succeed())

			_, err := environment.SayAs(ctx, api, "indeed")
			Expect(err).NotTo(HaveOccurred())
			_, err = environment.CloseRoom(ctx, roomID, "karo")
			Expect(err).NotTo(HaveOccurred())
			_, err = environment.InvitePerson(ctx, roomID, "karo", "lea")
			Expect(err).NotTo(HaveOccurred())
			_, err = environment.WaitForMentions(ctx, 50*time.Millisecond, api)
			Expect(err).To(HaveOccurred())
		}
		Expect(changedFor(afterwards, "karo", "sam")).To(And(HaveKey("karo"), Not(HaveKey("sam"))))
	})

	It("never tells someone who is removed while many write of what comes later", func() {
		const count = 30

		sam := member("sam")
		posted := make(chan []error, 1)

		go func() {
			posted <- integrationtest.AtOnce(count, func(index int) error { return environment.Say(ctx, roomID, "karo", strconv.Itoa(index)) })
		}()

		Expect(environment.RemoveMember(ctx, sam, "karo")).To(Succeed())

		// Whoever posted before the removal may still be about to tell sam.
		Expect(<-posted).To(HaveEach(Succeed()))

		_, mark := environment.Hub.ChangedSince("sam", "")

		Expect(integrationtest.AtOnce(count, func(int) error { return environment.Say(ctx, roomID, "karo", "later") })).To(HaveEach(Succeed()))

		_, markAfterwards := environment.Hub.ChangedSince("sam", mark)
		Expect(markAfterwards).To(Equal(mark))
	})
})
