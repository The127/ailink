//go:build integration

package queries_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"slices"
	"strconv"
	"time"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("reading the history of a room", func() {
	var roomID uuid.UUID

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam", "lea")
		Expect(err).NotTo(HaveOccurred())
	})

	// fill writes until the room has count messages. The first three are the events
	// that karo, sam and lea joined, and the others say their number.
	fill := func(count int) {
		for number := 4; number <= count; number++ {
			Expect(environment.Say(ctx, roomID, "sam", strconv.Itoa(number))).To(Succeed())
		}
	}

	texts := func(messages []models.Message) []string {
		var said []string
		for _, message := range messages {
			said = append(said, message.Text)
		}

		return said
	}

	numbers := func(first, last int) []string {
		var said []string
		for number := first; number <= last; number++ {
			said = append(said, strconv.Itoa(number))
		}

		return said
	}

	It("starts with the newest 100 and goes back from there", func() {
		fill(250)

		newest, err := environment.ReadHistory(ctx, roomID, uuid.Nil)
		Expect(err).NotTo(HaveOccurred())
		middle, err := environment.ReadHistory(ctx, roomID, newest.Messages[0].ID)
		Expect(err).NotTo(HaveOccurred())
		oldest, err := environment.ReadHistory(ctx, roomID, middle.Messages[0].ID)
		Expect(err).NotTo(HaveOccurred())

		Expect(texts(newest.Messages)).To(Equal(numbers(151, 250)))
		Expect(newest.HasOlder).To(BeTrue())
		Expect(texts(middle.Messages)).To(Equal(numbers(51, 150)))
		Expect(middle.HasOlder).To(BeTrue())
		Expect(texts(oldest.Messages)).To(Equal(append([]string{"", "", ""}, numbers(4, 50)...)))
		Expect(oldest.HasOlder).To(BeFalse())
	})

	DescribeTable("tells whether there is anything older",
		func(count int, hasOlder bool) {
			fill(count)

			history, err := environment.ReadHistory(ctx, roomID, uuid.Nil)

			Expect(err).NotTo(HaveOccurred())
			Expect(history.Messages).To(HaveLen(100))
			Expect(history.HasOlder).To(Equal(hasOlder))
		},
		Entry("with exactly 100 messages", 100, false),
		Entry("with one more", 101, true),
	)

	It("returns only the messages of that room", func() {
		otherRoomID, err := environment.Room(ctx, "upload", "sam")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Say(ctx, otherRoomID, "sam", "elsewhere")).To(Succeed())
		fill(4)

		history, err := environment.ReadHistory(ctx, roomID, uuid.Nil)

		Expect(err).NotTo(HaveOccurred())
		Expect(texts(history.Messages)).To(Equal([]string{"", "", "", "4"}))
		Expect(history.HasOlder).To(BeFalse())
	})

	It("returns only who joined if nobody wrote", func() {
		history, err := environment.ReadHistory(ctx, roomID, uuid.Nil)

		Expect(err).NotTo(HaveOccurred())
		Expect(history.Messages).To(HaveExactElements(HaveField("Author", "karo"), HaveField("Author", "sam"), HaveField("Author", "lea")))
		Expect(history.HasOlder).To(BeFalse())
	})

	It("goes back without a gap or a repetition while many post at once", func() {
		fill(150)

		posted := make(chan []error, 1)

		go func() {
			posted <- integrationtest.AtOnce(50, func(int) error {
				return environment.Say(ctx, roomID, "lea", "news")
			})
		}()

		newest, err := environment.ReadHistory(ctx, roomID, uuid.Nil)
		Expect(err).NotTo(HaveOccurred())
		older, err := environment.ReadHistory(ctx, roomID, newest.Messages[0].ID)
		Expect(err).NotTo(HaveOccurred())
		Expect(<-posted).To(HaveEach(Succeed()))
		Expect(environment.Say(ctx, roomID, "lea", "the last one")).To(Succeed())

		news, err := environment.WaitForMessages(ctx, time.Second, roomID, newest.Messages[99].ID)
		Expect(err).NotTo(HaveOccurred())

		readInParts := slices.Concat(older.Messages, newest.Messages, news)
		everything, err := environment.WaitForMessages(ctx, time.Second, roomID, readInParts[0].ID)
		Expect(err).NotTo(HaveOccurred())
		Expect(readInParts[1:]).To(Equal(everything))
	})

	It("refuses to read back from a message of another room", func() {
		otherRoomID, err := environment.Room(ctx, "upload", "sam")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Say(ctx, otherRoomID, "sam", "elsewhere")).To(Succeed())
		elsewhere, err := environment.ReadHistory(ctx, otherRoomID, uuid.Nil)
		Expect(err).NotTo(HaveOccurred())

		_, err = environment.ReadHistory(ctx, roomID, elsewhere.Messages[0].ID)

		Expect(err).To(MatchError(models.ErrNoMessage))
	})

	It("refuses a room that isn't there", func() {
		_, err := environment.ReadHistory(ctx, uuid.Must(uuid.NewV7()), uuid.Nil)

		Expect(err).To(MatchError(models.ErrNoRoom))
	})

	It("names the oldest message of others that the person hasn't read, also if it is older than the newest part", func() {
		fill(4)

		read, err := environment.Post(ctx, roomID, "sam", "read")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.ReadUpTo(ctx, read, "karo")).To(Succeed())
		Expect(environment.FirstUnread(ctx, roomID, "karo")).To(BeNil())

		Expect(environment.Say(ctx, roomID, "karo", "my own")).To(Succeed())
		unread, err := environment.Post(ctx, roomID, "sam", "new")
		Expect(err).NotTo(HaveOccurred())
		fill(101)

		Expect(environment.FirstUnread(ctx, roomID, "karo")).To(HaveValue(Equal(unread.ID)))
	})

	It("names no unread message in an older part", func() {
		fill(4)

		newest, err := environment.ReadHistory(ctx, roomID, uuid.Nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(newest.FirstUnreadID).To(HaveValue(Equal(newest.Messages[3].ID)))

		older, err := environment.ReadHistory(ctx, roomID, newest.Messages[3].ID)

		Expect(err).NotTo(HaveOccurred())
		Expect(older.FirstUnreadID).To(BeNil())
	})
})
