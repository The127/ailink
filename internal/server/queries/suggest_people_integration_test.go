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

var _ = Describe("suggesting people to invite into a room", func() {
	var roomID uuid.UUID

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
	})

	openRoomWith := func(people ...string) uuid.UUID {
		GinkgoHelper()

		sharedRoomID, err := environment.Room(ctx, "shared", people...)
		Expect(err).NotTo(HaveOccurred())

		return sharedRoomID
	}

	inviteIntoRoom := func(person string) {
		GinkgoHelper()

		_, err := environment.InvitePerson(ctx, roomID, "karo", person)
		Expect(err).NotTo(HaveOccurred())
	}

	remove := func(fromRoomID uuid.UUID, person string) {
		GinkgoHelper()

		member, err := environment.Member(ctx, fromRoomID, person)
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.RemoveMember(ctx, member, member.Person)).To(Succeed())
	}

	useBrowser := func(people ...string) {
		GinkgoHelper()

		for _, person := range people {
			Expect(environment.UseBrowser(ctx, person)).To(Succeed())
		}
	}

	Context("as the server does by default", func() {
		suggestTo := func(person string) []string {
			GinkgoHelper()

			result, err := mediatr.Send[queries.SuggestPeopleResult](ctx, environment.Mediator, queries.SuggestPeople{RoomID: roomID, Person: person})
			Expect(err).NotTo(HaveOccurred())

			return result.People
		}

		It("names everyone who shares a room with the person once, sorted by name", func() {
			openRoomWith("sam", "Lea")
			openRoomWith("sam", "bob")

			Expect(suggestTo("karo")).To(Equal([]string{"bob", "Lea", "sam"}))
		})

		It("names people from a closed room too, because the person still sees them there", func() {
			_, err := environment.CloseRoom(ctx, openRoomWith("sam"), "karo")
			Expect(err).NotTo(HaveOccurred())

			Expect(suggestTo("karo")).To(Equal([]string{"sam"}))
		})

		It("never names someone who is in the room already", func() {
			openRoomWith("sam", "lea")
			inviteIntoRoom("sam")

			Expect(suggestTo("karo")).To(Equal([]string{"lea"}))
			Expect(suggestTo("sam")).To(Equal([]string{"lea"}))
		})

		It("doesn't name someone who used ailink but shares no room with the person", func() {
			useBrowser("karo", "sam")

			Expect(suggestTo("karo")).To(BeEmpty())
		})

		It("doesn't tell one member whom another one knows", func() {
			openRoomWith("lea")
			inviteIntoRoom("sam")

			Expect(suggestTo("karo")).To(Equal([]string{"lea"}))
			Expect(suggestTo("sam")).To(BeEmpty())
		})

		It("doesn't name someone who left the room that they shared", func() {
			remove(openRoomWith("sam", "lea"), "sam")

			Expect(suggestTo("karo")).To(Equal([]string{"lea"}))
		})

		It("doesn't name the people of a room that the person left", func() {
			inviteIntoRoom("sam")

			sharedRoomID := openRoomWith("sam", "lea")

			Expect(suggestTo("sam")).To(Equal([]string{"lea"}))

			remove(sharedRoomID, "sam")

			Expect(suggestTo("sam")).To(BeEmpty())
		})

		It("is refused for someone who isn't in the room, like for a missing one", func() {
			openRoomWith("sam", "lea")

			for _, askedRoomID := range []uuid.UUID{roomID, uuid.Must(uuid.NewV7())} {
				_, err := mediatr.Send[queries.SuggestPeopleResult](ctx, environment.Mediator, queries.SuggestPeople{RoomID: askedRoomID, Person: "sam"})

				Expect(err).To(MatchError(models.ErrNoRoom))
			}
		})
	})

	Context("when whoever runs the server lets it suggest everyone", func() {
		suggest := func(person string) ([]string, error) {
			result, err := queries.NewSuggestPeopleHandler(environment.DB, true).Handle(ctx, queries.SuggestPeople{RoomID: roomID, Person: person})
			return result.People, err
		}

		It("also names everyone who used ailink, once and sorted by name", func() {
			openRoomWith("sam", "never-came")
			useBrowser("karo", "sam", "Lea", "bob")

			Expect(suggest("karo")).To(Equal([]string{"bob", "Lea", "never-came", "sam"}))
		})

		It("never names someone who is in the room already", func() {
			useBrowser("karo", "sam", "lea")
			inviteIntoRoom("sam")

			Expect(suggest("karo")).To(Equal([]string{"lea"}))
		})

		It("doesn't tell that someone who never came was invited elsewhere", func() {
			useBrowser("sam", "lea")
			inviteIntoRoom("sam")
			openRoomWith("never-came")

			Expect(suggest("sam")).To(Equal([]string{"lea"}))
		})

		It("is still refused for someone who isn't in the room", func() {
			useBrowser("karo", "sam", "lea")

			_, err := suggest("sam")

			Expect(err).To(MatchError(models.ErrNoRoom))
		})
	})
})
