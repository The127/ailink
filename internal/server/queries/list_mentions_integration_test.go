//go:build integration

package queries_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"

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

		roomID, err = environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
	})

	It("finds what people and AIs say to the person in every room, the oldest first", func() {
		otherRoomID, err := environment.Room(ctx, "upload")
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

	It("misses nothing if there were no messages at the start", func() {
		start := lastMessageID()
		Expect(start).To(Equal(uuid.Nil))
		say(roomID, "sam", "@karo first")

		Expect(mentionsOf("karo", start)).To(HaveExactElements(HaveField("Text", "@karo first")))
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

	It("refuses to read on from a message that isn't there", func() {
		_, err := environment.Mentions(ctx, "karo", uuid.Must(uuid.NewV7()))

		Expect(err).To(MatchError(models.ErrNoMessage))
	})
})
