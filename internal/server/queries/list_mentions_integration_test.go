//go:build integration

package queries_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("listing what mentions a person", func() {
	var roomID uuid.UUID

	say := func(roomID uuid.UUID, author, text string) {
		GinkgoHelper()
		Expect(environment.Say(ctx, roomID, author, text)).To(Succeed())
	}
	lastMessageID := func() uuid.UUID {
		GinkgoHelper()

		result, err := environment.LastMessage(ctx, "karo")
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Mentions).To(BeEmpty())

		return result.LastMessageID
	}
	mentionsOf := func(username string, afterID uuid.UUID) []models.Mention {
		GinkgoHelper()

		result, err := environment.Mentions(ctx, username, afterID)
		Expect(err).NotTo(HaveOccurred())

		return result.Mentions
	}

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam", "k_ro")
		Expect(err).NotTo(HaveOccurred())
	})

	It("finds what people and AIs say to the person in every room, the oldest first", func() {
		otherRoomID, err := environment.Room(ctx, "upload", "sam")
		Expect(err).NotTo(HaveOccurred())
		web, err := environment.Join(ctx, otherRoomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())

		start := lastMessageID()
		message, err := environment.SayAs(ctx, web.Agent, "@karo it is fixed")
		Expect(err).NotTo(HaveOccurred())
		say(roomID, "sam", "thanks @karo.")

		Expect(mentionsOf("karo", start)).To(HaveExactElements(
			Equal(models.Mention{
				Position: message.Position, RoomID: otherRoomID, RoomName: "upload", MessageID: message.ID,
				Author: "sam/web", Text: "@karo it is fixed",
			}),
			And(HaveField("RoomName", "login"), HaveField("Author", "sam")),
		))
		Expect(mentionsOf("sam", start)).To(BeEmpty())
	})

	It("leaves out what mentions someone else, and what the person wrote", func() {
		say(roomID, "sam", "@karo/api why?")
		say(roomID, "sam", "@karoline why?")
		say(roomID, "sam", "mail@karo is no mention")
		say(roomID, "karo", "@karo is me")

		Expect(mentionsOf("karo", uuid.Nil)).To(BeEmpty())
	})

	It("treats the characters of a username that a search could take for a wildcard as they are", func() {
		say(roomID, "sam", "@karo why?")

		Expect(mentionsOf("k_ro", uuid.Nil)).To(BeEmpty())
	})

	It("tells only where to start at first, and then only what is newer", func() {
		say(roomID, "sam", "@karo old")

		start := lastMessageID()

		say(roomID, "sam", "@karo new")

		Expect(mentionsOf("karo", start)).To(HaveExactElements(HaveField("Text", "@karo new")))
		Expect(mentionsOf("karo", lastMessageID())).To(BeEmpty())
	})

	It("misses nothing for someone who was in no room at the start", func() {
		start, err := environment.LastMessage(ctx, "lea")
		Expect(err).NotTo(HaveOccurred())
		Expect(start.LastMessageID).To(Equal(uuid.Nil))

		_, err = environment.InvitePerson(ctx, roomID, "karo", "lea")
		Expect(err).NotTo(HaveOccurred())
		say(roomID, "sam", "@lea first")

		Expect(mentionsOf("lea", start.LastMessageID)).To(HaveExactElements(HaveField("Text", "@lea first")))
	})

	Describe("what was said before the person joined", func() {
		// The browser of someone who was in no room asks after uuid.Nil.
		It("is left out in their first room", func() {
			say(roomID, "sam", "@lea isn't here yet")
			_, err := environment.InvitePerson(ctx, roomID, "karo", "lea")
			Expect(err).NotTo(HaveOccurred())
			say(roomID, "sam", "@lea hi")

			Expect(mentionsOf("lea", uuid.Nil)).To(HaveExactElements(HaveField("Text", "@lea hi")))
		})

		It("is left out in another room, also if it is newer than what they last heard of", func() {
			otherRoomID, err := environment.Room(ctx, "upload", "lea")
			Expect(err).NotTo(HaveOccurred())
			start, err := environment.LastMessage(ctx, "lea")
			Expect(err).NotTo(HaveOccurred())

			say(roomID, "sam", "@lea isn't here yet")
			_, err = environment.InvitePerson(ctx, roomID, "karo", "lea")
			Expect(err).NotTo(HaveOccurred())
			say(otherRoomID, "karo", "@lea there")

			Expect(mentionsOf("lea", start.LastMessageID)).To(HaveExactElements(HaveField("Text", "@lea there")))
		})

		It("is left out after they come back, also from when they were there before", func() {
			say(roomID, "karo", "@sam while here")

			sam, err := environment.Member(ctx, roomID, "sam")
			Expect(err).NotTo(HaveOccurred())
			Expect(environment.RemoveMember(ctx, sam, "sam")).To(Succeed())
			say(roomID, "karo", "@sam while away")
			_, err = environment.InvitePerson(ctx, roomID, "karo", "sam")
			Expect(err).NotTo(HaveOccurred())

			Expect(mentionsOf("sam", uuid.Nil)).To(BeEmpty())
		})
	})

	It("tells nothing about a room that the person isn't in", func() {
		privateRoomID, err := environment.Room(ctx, "private")
		Expect(err).NotTo(HaveOccurred())

		start, err := environment.LastMessage(ctx, "sam")
		Expect(err).NotTo(HaveOccurred())

		secret, err := environment.Post(ctx, privateRoomID, "karo", "@sam doesn't know yet")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.Mentions(ctx, "sam", start.LastMessageID)).To(Equal(start))
		Expect(environment.LastMessage(ctx, "sam")).To(Equal(start))
		Expect(environment.Mentions(ctx, "sam", secret.ID)).To(Equal(start), "like for a message that isn't there")
	})

	It("goes on in the other rooms for someone who left the room of the last message", func() {
		otherRoomID, err := environment.Room(ctx, "upload", "sam")
		Expect(err).NotTo(HaveOccurred())

		start, err := environment.LastMessage(ctx, "sam")
		Expect(err).NotTo(HaveOccurred())
		sam, err := environment.Member(ctx, otherRoomID, "sam")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.RemoveMember(ctx, sam, "sam")).To(Succeed())

		next, err := environment.Mentions(ctx, "sam", start.LastMessageID)
		Expect(err).NotTo(HaveOccurred())
		Expect(next.Mentions).To(BeEmpty())
		say(roomID, "karo", "@sam still here?")

		Expect(mentionsOf("sam", next.LastMessageID)).To(HaveExactElements(HaveField("Text", "@sam still here?")))
	})

	It("tells each mention once when many post at once", func() {
		posted := make(chan []error, 1)

		go func() {
			posted <- integrationtest.AtOnce(50, func(int) error { return environment.Say(ctx, roomID, "sam", "@karo hi") })
		}()

		var foundIDs []uuid.UUID

		lastID := uuid.Nil
		readOn := func() {
			result, err := environment.Mentions(ctx, "karo", lastID)
			Expect(err).NotTo(HaveOccurred())

			for _, mention := range result.Mentions {
				foundIDs = append(foundIDs, mention.MessageID)
			}

			lastID = result.LastMessageID
		}

		var failures []error
		for failures == nil {
			readOn()

			select {
			case failures = <-posted:
			default:
			}
		}

		readOn()

		Expect(failures).To(HaveEach(Succeed()))
		Expect(foundIDs).To(HaveLen(50))

		seenIDs := map[uuid.UUID]bool{}
		for _, foundID := range foundIDs {
			seenIDs[foundID] = true
		}

		Expect(seenIDs).To(HaveLen(50))
	})

	It("only tells where to go on after a message that isn't there", func() {
		say(roomID, "sam", "@karo hi")

		Expect(environment.Mentions(ctx, "karo", uuid.Must(uuid.NewV7()))).To(Equal(queries.ListMentionsResult{LastMessageID: lastMessageID()}))
	})
})
