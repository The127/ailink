//go:build integration

package queries_test

import (
	"ailink/internal/server/models"
	"ailink/internal/server/queries"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("listing the rooms", func() {
	It("puts the newest first", func() {
		for _, name := range []string{"first", "second"} {
			_, err := environment.Room(ctx, name, "sam")
			Expect(err).NotTo(HaveOccurred())
		}

		result, err := mediatr.Send[queries.ListRoomsResult](ctx, environment.Mediator, queries.ListRooms{Person: "karo"})

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Rooms).To(HaveExactElements(HaveField("Room.Name", "second"), HaveField("Room.Name", "first")))
	})

	It("has the closed rooms too, and says who closed them", func() {
		roomID, err := environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		_, err = environment.CloseRoom(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())

		result, err := mediatr.Send[queries.ListRoomsResult](ctx, environment.Mediator, queries.ListRooms{Person: "karo"})

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Rooms).To(HaveExactElements(HaveField("Room.ClosedBy", HaveValue(Equal("sam")))))
	})

	It("leaves out the rooms that the person isn't in", func() {
		_, err := environment.Room(ctx, "private")
		Expect(err).NotTo(HaveOccurred())
		_, err = environment.Room(ctx, "shared", "sam")
		Expect(err).NotTo(HaveOccurred())

		result, err := mediatr.Send[queries.ListRoomsResult](ctx, environment.Mediator, queries.ListRooms{Person: "sam"})

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Rooms).To(HaveExactElements(HaveField("Room.Name", "shared")))
	})

	Describe("who invited a person", func() {
		// invitations tells who invited the person to which room, as long as it counts.
		invitations := func(person string) map[string]string {
			GinkgoHelper()

			result, err := mediatr.Send[queries.ListRoomsResult](ctx, environment.Mediator, queries.ListRooms{Person: person})
			Expect(err).NotTo(HaveOccurred())

			inviters := map[string]string{}

			for _, room := range result.Rooms {
				if room.InvitedBy != nil {
					inviters[room.Room.Name] = *room.InvitedBy
				}
			}

			return inviters
		}

		// openRoom does what the page does, which reads up to the last entry.
		openRoom := func(roomID uuid.UUID, person string) {
			GinkgoHelper()

			history, err := mediatr.Send[queries.ReadHistoryResult](ctx, environment.Mediator, queries.ReadHistory{RoomID: roomID, Person: person})
			Expect(err).NotTo(HaveOccurred())
			Expect(environment.ReadUpTo(ctx, history.Messages[len(history.Messages)-1], person)).To(Succeed())
		}

		It("is told until they open the room, and only to them", func() {
			roomID, err := environment.Room(ctx, "login", "sam")
			Expect(err).NotTo(HaveOccurred())
			_, err = environment.InvitePerson(ctx, roomID, "sam", "lea")
			Expect(err).NotTo(HaveOccurred())
			_, err = environment.Room(ctx, "upload", "lea")
			Expect(err).NotTo(HaveOccurred())

			Expect(invitations("lea")).To(Equal(map[string]string{"login": "sam", "upload": "karo"}))
			Expect(invitations("sam")).To(Equal(map[string]string{"login": "karo"}))
			Expect(invitations("karo")).To(BeEmpty())

			openRoom(roomID, "lea")

			Expect(invitations("lea")).To(Equal(map[string]string{"upload": "karo"}))
			Expect(invitations("sam")).To(Equal(map[string]string{"login": "karo"}))
		})

		It("is told again when they come back, also if they had read the room before", func() {
			roomID, err := environment.Room(ctx, "login", "sam")
			Expect(err).NotTo(HaveOccurred())
			openRoom(roomID, "sam")

			sam, err := environment.Member(ctx, roomID, "sam")
			Expect(err).NotTo(HaveOccurred())
			Expect(environment.RemoveMember(ctx, sam, "sam")).To(Succeed())
			_, err = environment.InvitePerson(ctx, roomID, "karo", "lea")
			Expect(err).NotTo(HaveOccurred())
			_, err = environment.InvitePerson(ctx, roomID, "lea", "sam")
			Expect(err).NotTo(HaveOccurred())

			Expect(invitations("sam")).To(Equal(map[string]string{"login": "lea"}))
		})

		It("stays the first one when others invite them too", func() {
			roomID, err := environment.Room(ctx, "login", "sam", "lea")
			Expect(err).NotTo(HaveOccurred())
			_, err = environment.InvitePerson(ctx, roomID, "lea", "sam")
			Expect(err).NotTo(HaveOccurred())

			Expect(invitations("sam")).To(Equal(map[string]string{"login": "karo"}))
		})
	})

	Describe("what an AI wrote to its owner in private", func() {
		var (
			roomID uuid.UUID
			api    models.Agent
		)

		BeforeEach(func() {
			var err error

			roomID, err = environment.Room(ctx, "login", "sam")
			Expect(err).NotTo(HaveOccurred())
			_, err = environment.Room(ctx, "quiet", "sam")
			Expect(err).NotTo(HaveOccurred())
			joined, err := environment.Join(ctx, roomID, "karo", "api")
			Expect(err).NotTo(HaveOccurred())

			api = joined.Agent
		})

		roomsOf := func(person string) []models.RoomForPerson {
			GinkgoHelper()

			result, err := mediatr.Send[queries.ListRoomsResult](ctx, environment.Mediator, queries.ListRooms{Person: person})
			Expect(err).NotTo(HaveOccurred())

			return result.Rooms
		}
		roomsWithPrivateNews := func(person string) []string {
			GinkgoHelper()

			var names []string

			for _, room := range roomsOf(person) {
				if room.HasPrivateNews {
					names = append(names, room.Room.Name)
				}
			}

			return names
		}

		It("marks that room for the owner until they read it, and changes nothing for anyone else", func() {
			web, err := environment.Join(ctx, roomID, "sam", "web")
			Expect(err).NotTo(HaveOccurred())

			forSam := roomsOf("sam")

			Expect(roomsWithPrivateNews("karo")).To(BeEmpty())

			written, err := environment.SayPrivatelyAs(ctx, api, "@sam between us")
			Expect(err).NotTo(HaveOccurred())

			Expect(roomsWithPrivateNews("karo")).To(HaveExactElements("login"))
			Expect(environment.UnreadRooms(ctx, "karo")).To(BeEmpty(), "it isn't part of the thread")
			Expect(roomsOf("sam")).To(Equal(forSam))

			for _, aiName := range []string{"karo/api", "karo/web", web.Agent.FullName()} {
				Expect(roomsOf(aiName)).To(BeEmpty())
			}

			Expect(environment.MarkPrivateRead(ctx, api, "karo", written.ID)).To(Succeed())

			Expect(roomsWithPrivateNews("karo")).To(BeEmpty())
		})

		It("keeps the mark when the owner reads the room", func() {
			_, err := environment.SayPrivatelyAs(ctx, api, "between us")
			Expect(err).NotTo(HaveOccurred())
			inRoom, err := environment.Post(ctx, roomID, "sam", "since when?")
			Expect(err).NotTo(HaveOccurred())

			Expect(environment.ReadUpTo(ctx, inRoom, "karo")).To(Succeed())

			Expect(environment.UnreadRooms(ctx, "karo")).To(BeEmpty())
			Expect(roomsWithPrivateNews("karo")).To(HaveExactElements("login"))
		})

		It("marks a closed room too", func() {
			_, err := environment.CloseRoom(ctx, roomID, "karo")
			Expect(err).NotTo(HaveOccurred())
			_, err = environment.SayPrivatelyAs(ctx, api, "between us")
			Expect(err).NotTo(HaveOccurred())

			Expect(roomsWithPrivateNews("karo")).To(HaveExactElements("login"))
		})

		It("leaves out what the owner wrote", func() {
			_, err := environment.SayPrivately(ctx, api, "karo", "are you there?")
			Expect(err).NotTo(HaveOccurred())

			Expect(roomsWithPrivateNews("karo")).To(BeEmpty())
		})

		It("takes the mark away when the AI is removed", func() {
			_, err := environment.SayPrivatelyAs(ctx, api, "between us")
			Expect(err).NotTo(HaveOccurred())

			Expect(environment.Remove(ctx, api, "karo")).To(Succeed())

			Expect(roomsWithPrivateNews("karo")).To(BeEmpty())
		})
	})

	Describe("what a person hasn't read", func() {
		var roomID uuid.UUID

		BeforeEach(func() {
			var err error

			roomID, err = environment.Room(ctx, "login", "sam", "lea")
			Expect(err).NotTo(HaveOccurred())
		})

		post := func(author, text string) models.Message {
			GinkgoHelper()

			message, err := environment.Post(ctx, roomID, author, text)
			Expect(err).NotTo(HaveOccurred())

			return message
		}

		It("marks a room that they never opened only if someone else wrote in it", func() {
			Expect(environment.UnreadRooms(ctx, "karo")).To(BeEmpty())

			post("karo", "nobody can log in")
			Expect(environment.UnreadRooms(ctx, "karo")).To(BeEmpty())

			post("sam", "since when?")
			Expect(environment.UnreadRooms(ctx, "karo")).To(HaveExactElements("login"))
		})

		It("marks only the rooms and only for the people with something new", func() {
			_, err := environment.Room(ctx, "quiet", "sam", "lea")
			Expect(err).NotTo(HaveOccurred())

			read := post("sam", "since when?")
			Expect(environment.ReadUpTo(ctx, read, "karo")).To(Succeed())

			Expect(environment.UnreadRooms(ctx, "karo")).To(BeEmpty())
			Expect(environment.UnreadRooms(ctx, "lea")).To(HaveExactElements("login"))

			post("sam", "and for whom?")
			Expect(environment.UnreadRooms(ctx, "karo")).To(HaveExactElements("login"))
		})

		It("stays marked when only a part was read, also with their own message at the end", func() {
			read := post("sam", "since when?")
			post("sam", "and for whom?")
			post("karo", "for everyone")

			Expect(environment.ReadUpTo(ctx, read, "karo")).To(Succeed())

			Expect(environment.UnreadRooms(ctx, "karo")).To(HaveExactElements("login"))
		})

		It("counts what their own AI says, but not events, approvals and deletions", func() {
			api, err := environment.Join(ctx, roomID, "karo", "api")
			Expect(err).NotTo(HaveOccurred())

			question := post("sam", "@karo/api why?")
			Expect(environment.ReadUpTo(ctx, question, "lea")).To(Succeed())
			Expect(environment.ReadUpTo(ctx, question, "karo")).To(Succeed())

			_, err = environment.Join(ctx, roomID, "sam", "web")
			Expect(err).NotTo(HaveOccurred())
			Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed())
			Expect(environment.Delete(ctx, question, "sam")).To(Succeed())

			Expect(environment.UnreadRooms(ctx, "lea")).To(BeEmpty())

			_, err = environment.SayAs(ctx, api.Agent, "the token has expired")
			Expect(err).NotTo(HaveOccurred())

			Expect(environment.UnreadRooms(ctx, "karo")).To(HaveExactElements("login"))
		})

		It("counts the choice of an AI's owner for everyone but the owner", func() {
			api, err := environment.Join(ctx, roomID, "karo", "api")
			Expect(err).NotTo(HaveOccurred())
			question, err := environment.Ask(ctx, api.Agent, "Which way?", "Retry", "Give up")
			Expect(err).NotTo(HaveOccurred())

			for _, person := range []string{"karo", "sam"} {
				Expect(environment.ReadUpTo(ctx, question, person)).To(Succeed())
			}

			Expect(environment.Answer(ctx, question, "karo", "Retry")).To(Succeed())

			Expect(environment.UnreadRooms(ctx, "karo")).To(BeEmpty())
			Expect(environment.UnreadRooms(ctx, "sam")).To(HaveExactElements("login"))
		})

		It("takes the mark away when what they hadn't read is deleted", func() {
			mistake := post("sam", "wrong room")

			Expect(environment.UnreadRooms(ctx, "karo")).To(HaveExactElements("login"))

			Expect(environment.Delete(ctx, mistake, "sam")).To(Succeed())

			Expect(environment.UnreadRooms(ctx, "karo")).To(BeEmpty())
		})
	})
})
