//go:build integration

package queries_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"errors"
	"strconv"
	"sync/atomic"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("a part of an exported room", func() {
	var roomID uuid.UUID

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
	})

	post := func(author, text string) models.Message {
		GinkgoHelper()

		message, err := environment.Post(ctx, roomID, author, text)
		Expect(err).NotTo(HaveOccurred())

		return message
	}

	textsOf := func(messages []models.Message) []string {
		var texts []string
		for _, message := range messages {
			texts = append(texts, message.Text)
		}

		return texts
	}

	It("holds only so much, and the parts together hold everything once, the oldest first", func() {
		var said []string
		for number := range 250 {
			said = append(said, post("sam", strconv.Itoa(number)).Text)
		}

		var (
			texts []string
			sizes []int
			after uuid.UUID
		)

		for hasMore := true; hasMore; {
			part, err := environment.ReadExportPart(ctx, "karo", roomID, after)
			Expect(err).NotTo(HaveOccurred())
			Expect(part.RoomName).To(Equal("login"))

			texts, sizes = append(texts, textsOf(part.Messages)...), append(sizes, len(part.Messages))
			after, hasMore = part.Messages[len(part.Messages)-1].ID, part.HasMore
		}

		Expect(texts).To(Equal(said))
		Expect(sizes).To(Equal([]int{100, 100, 50}))
	})

	It("has nothing after it if it ends with the last message", func() {
		for number := range 100 {
			post("sam", strconv.Itoa(number))
		}

		part, err := environment.ReadExportPart(ctx, "karo", roomID, uuid.Nil)

		Expect(err).NotTo(HaveOccurred())
		Expect(part.Messages).To(HaveLen(100))
		Expect(part.HasMore).To(BeFalse())
	})

	It("is empty in a room where nobody wrote", func() {
		part, err := environment.ReadExportPart(ctx, "karo", roomID, uuid.Nil)

		Expect(err).NotTo(HaveOccurred())
		Expect(part.RoomName).To(Equal("login"))
		Expect(part.Messages).To(BeEmpty())
		Expect(part.HasMore).To(BeFalse())
	})

	It("leaves out events, approvals, deleted messages and private chats, and keeps the choice of an owner", func() {
		joined, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		question := post("sam", "@karo/api why?")
		Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed())
		Expect(environment.Delete(ctx, post("sam", "the password is hunter2"), "sam")).To(Succeed())
		_, err = environment.SayPrivately(ctx, joined.Agent, "karo", "between us")
		Expect(err).NotTo(HaveOccurred())
		offer, err := environment.Ask(ctx, joined.Agent, "what now?", "Retry", "Stop")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Answer(ctx, offer, "karo", "Retry")).To(Succeed())

		part, err := environment.ReadExportPart(ctx, "sam", roomID, uuid.Nil)

		Expect(err).NotTo(HaveOccurred())
		Expect(textsOf(part.Messages)).To(Equal([]string{"@karo/api why?", "what now?", "@karo/api Retry"}))
		Expect(part.Messages[2].Choice).To(Equal("Retry"))
	})

	It("knows what its messages answer, and which images they have", func() {
		written, err := environment.PostImages(ctx, roomID, "sam", "look",
			commands.NewImage{Content: integrationtest.Picture("the pixels"), Description: "the error dialog"})
		Expect(err).NotTo(HaveOccurred())
		_, err = environment.Reply(ctx, roomID, "karo", "I see", written.Message.ID)
		Expect(err).NotTo(HaveOccurred())

		whole, err := environment.ReadExportPart(ctx, "karo", roomID, uuid.Nil)
		Expect(err).NotTo(HaveOccurred())
		onlyReply, err := environment.ReadExportPart(ctx, "karo", roomID, written.Message.ID)
		Expect(err).NotTo(HaveOccurred())

		Expect(whole.Images).To(HaveKeyWithValue(written.Message.ID, HaveExactElements(HaveField("Description", "the error dialog"))))
		Expect(onlyReply.Messages).To(HaveLen(1))
		Expect(onlyReply.Answered).To(HaveKeyWithValue(written.Message.ID, HaveField("Author", "sam")))
	})

	It("goes on after a message that was deleted in between", func() {
		first := post("sam", "one")
		post("sam", "two")
		Expect(environment.Delete(ctx, first, "sam")).To(Succeed())

		part, err := environment.ReadExportPart(ctx, "karo", roomID, first.ID)

		Expect(err).NotTo(HaveOccurred())
		Expect(textsOf(part.Messages)).To(Equal([]string{"two"}))
	})

	It("isn't there for someone who isn't in the room, like a room that doesn't exist", func() {
		post("sam", "secret")

		_, errOutsider := environment.ReadExportPart(ctx, "lea", roomID, uuid.Nil)
		_, errNoRoom := environment.ReadExportPart(ctx, "lea", uuid.Must(uuid.NewV7()), uuid.Nil)

		Expect(errOutsider).To(Equal(models.ErrNoRoom))
		Expect(errNoRoom).To(Equal(models.ErrNoRoom))
	})

	It("isn't there for a member from the moment they are removed, also in the middle of a download", func() {
		first := post("sam", "one")
		post("karo", "two")

		sam, err := environment.Member(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())

		var removed atomic.Bool

		errs := integrationtest.AtOnce(20, func(index int) error {
			if index == 10 {
				err := environment.RemoveMember(ctx, sam, "karo")

				removed.Store(true)

				return err
			}

			wasRemoved := removed.Load()

			_, err := environment.ReadExportPart(ctx, "sam", roomID, first.ID)
			if wasRemoved && err == nil {
				return errors.New("sam got a part after the removal")
			}

			return err
		})

		Expect(errs[10]).To(Succeed())
		Expect(errs).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrNoRoom))))
		Expect(environment.ReadExportPart(ctx, "sam", roomID, first.ID)).Error().To(Equal(models.ErrNoRoom))
	})
})
