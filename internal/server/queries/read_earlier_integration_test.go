//go:build integration

package queries_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("an AI reading back", func() {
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

	say := func(first, last int) {
		GinkgoHelper()

		for number := first; number <= last; number++ {
			post("sam", strconv.Itoa(number))
		}
	}

	join := func(owner, name string) commands.JoinRoomResult {
		GinkgoHelper()

		joined, err := environment.Join(ctx, roomID, owner, name)
		Expect(err).NotTo(HaveOccurred())

		return joined
	}

	// readBack reads every part before the message, and returns their texts in the
	// order of the thread, and how many parts there were.
	readBack := func(agent models.Agent, before uuid.UUID) (texts []string, parts int) {
		GinkgoHelper()

		for hasOlder := true; hasOlder; parts++ {
			earlier, err := environment.ReadEarlier(ctx, agent, before)
			Expect(err).NotTo(HaveOccurred())

			var said []string
			for _, message := range earlier.Messages {
				said = append(said, message.Text)
			}

			texts = append(said, texts...)
			before, hasOlder = earlier.FirstMessageID, earlier.HasOlder
		}

		return texts, parts
	}

	numbers := func(first, last int) []string {
		var said []string
		for number := first; number <= last; number++ {
			said = append(said, strconv.Itoa(number))
		}

		return said
	}

	It("starts before what it got when it joined, and gets everything once", func() {
		say(1, 170)

		joined := join("karo", "api")

		post("sam", "after it joined")

		texts, parts := readBack(joined.Agent, joined.FirstMessageID)

		Expect(joined.Recent[0].Text).To(Equal("121"))
		Expect(texts).To(Equal(numbers(1, 120)))
		Expect(parts).To(Equal(3))
	})

	DescribeTable("tells whether there is anything older",
		func(count int, hasOlder bool) {
			say(1, count)

			last := post("sam", "the last one")

			earlier, err := environment.ReadEarlier(ctx, join("karo", "api").Agent, last.ID)

			Expect(err).NotTo(HaveOccurred())
			Expect(earlier.Messages).To(HaveLen(50))
			Expect(earlier.HasOlder).To(Equal(hasOlder))
		},
		// The room also has the event that sam joined, which isn't anything older.
		Entry("with exactly 50 messages", 50, false),
		Entry("with one more", 51, true),
	)

	It("skips nothing when all it would have got on joining waits, or a whole part does", func() {
		say(1, 3)

		for range 110 {
			post("sam", "@karo/api why?")
		}

		joined := join("karo", "api")

		hidden, err := environment.ReadEarlier(ctx, joined.Agent, joined.FirstMessageID)
		Expect(err).NotTo(HaveOccurred())

		texts, parts := readBack(joined.Agent, joined.FirstMessageID)

		Expect(joined.Recent).To(BeEmpty())
		Expect(hidden.Messages).To(BeEmpty())
		Expect(hidden.HasOlder).To(BeTrue())
		Expect(texts).To(Equal(numbers(1, 3)))
		Expect(parts).To(Equal(2))
	})

	It("finds nothing when nothing was said before it joined", func() {
		joined := join("karo", "api")

		post("karo", "@karo/api hi")

		Expect(environment.ReadEarlier(ctx, joined.Agent, joined.FirstMessageID)).To(BeZero())
	})

	It("never gets what waits for its owner, whoever asked and whatever the owner chooses later", func() {
		web := join("sam", "web")

		post("sam", "the build is red")
		post("sam", "@karo/api secret of a person")

		_, err := environment.SayAs(ctx, web.Agent, "@karo/api secret of an AI")
		Expect(err).NotTo(HaveOccurred())

		both := post("sam", "@karo/api @karo/cli secret for two")
		joined := join("karo", "api")
		// The approval counts for karo's other AI only.
		join("karo", "cli")
		Expect(environment.Approve(ctx, both, "karo", "cli")).To(Succeed())
		Expect(environment.SaveSettings(ctx, "karo", true)).To(Succeed())

		last := post("sam", "the last one")

		earlier, err := environment.ReadEarlier(ctx, joined.Agent, last.ID)

		Expect(err).NotTo(HaveOccurred())
		Expect(earlier.Messages).To(HaveExactElements(HaveField("Text", "the build is red")))
		Expect(earlier.Questions).To(BeEmpty())
		Expect(fmt.Sprintf("%+v", earlier)).NotTo(ContainSubstring("secret"))
	})

	It("gets a question that its owner approved with the approval", func() {
		joined := join("karo", "api")
		question := post("sam", "@karo/api why?")
		Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed())

		last := post("sam", "the last one")

		earlier, err := environment.ReadEarlier(ctx, joined.Agent, last.ID)

		Expect(err).NotTo(HaveOccurred())
		Expect(earlier.Messages).To(HaveExactElements(HaveField("Approves", HaveValue(Equal(question.ID)))))
		Expect(earlier.Questions).To(HaveKeyWithValue(question.ID, HaveField("Text", "@karo/api why?")))
	})

	It("gets its own messages too, also from an earlier session and when they wait for another owner", func() {
		first := join("karo", "api")

		post("sam", "the build is red")

		_, err := environment.SayAs(ctx, first.Agent, "@sam/web is it yours?")
		Expect(err).NotTo(HaveOccurred())
		deleted, err := environment.SayAs(ctx, first.Agent, "secret")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Delete(ctx, deleted, "karo")).To(Succeed())

		again := join("karo", "api")
		web := join("sam", "web")
		last := post("sam", "the last one")

		own, _ := readBack(again.Agent, last.ID)
		others, _ := readBack(web.Agent, last.ID)

		Expect(own).To(Equal([]string{"the build is red", "@sam/web is it yours?"}))
		Expect(others).To(Equal([]string{"the build is red"}))
	})

	It("gets nothing that was deleted, also not as an approved question", func() {
		joined := join("karo", "api")
		written := post("sam", "secret one")
		question := post("sam", "@karo/api secret two")
		Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed())
		Expect(environment.Delete(ctx, written, "sam")).To(Succeed())
		Expect(environment.Delete(ctx, question, "sam")).To(Succeed())

		last := post("sam", "the last one")

		earlier, err := environment.ReadEarlier(ctx, joined.Agent, last.ID)

		Expect(err).NotTo(HaveOccurred())
		Expect(earlier.Messages).To(BeEmpty())
		Expect(earlier.Questions).To(BeEmpty())
		Expect(earlier.HasOlder).To(BeFalse())
	})

	It("still reads on from a message that was deleted meanwhile", func() {
		say(1, 2)

		first := post("sam", "the first one it got")
		joined := join("karo", "api")

		Expect(environment.Delete(ctx, first, "sam")).To(Succeed())

		texts, _ := readBack(joined.Agent, first.ID)

		Expect(texts).To(Equal(numbers(1, 2)))
	})

	It("doesn't change what counts as read", func() {
		say(1, 60)

		joined := join("karo", "api")

		post("karo", "@karo/api why?")
		last := post("sam", "the last one")

		before, err := environment.FindAgent(ctx, joined.Token)
		Expect(err).NotTo(HaveOccurred())
		readBack(joined.Agent, last.ID)
		after, err := environment.FindAgent(ctx, joined.Token)
		Expect(err).NotTo(HaveOccurred())
		woken, err := environment.WaitForMentions(ctx, time.Second, joined.Agent)
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.MarkRead(ctx, joined.Agent, last.ID)).To(Succeed())
		readBack(joined.Agent, joined.FirstMessageID)
		_, err = environment.WaitForMentions(ctx, 50*time.Millisecond, joined.Agent)

		Expect(after.Session.Row.LastReadPosition).To(Equal(before.Session.Row.LastReadPosition))
		Expect(woken.Messages).To(HaveExactElements(HaveField("Text", "@karo/api why?"), HaveField("Text", "the last one")))
		Expect(err).To(MatchError(context.DeadlineExceeded))
	})

	It("reads only its own room", func() {
		otherRoomID, err := environment.Room(ctx, "upload", "sam")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Say(ctx, otherRoomID, "sam", "elsewhere")).To(Succeed())
		elsewhere, err := environment.Post(ctx, otherRoomID, "sam", "elsewhere too")
		Expect(err).NotTo(HaveOccurred())
		say(1, 2)

		last := post("sam", "the last one")
		joined := join("karo", "api")

		_, err = environment.ReadEarlier(ctx, joined.Agent, elsewhere.ID)
		texts, _ := readBack(joined.Agent, last.ID)

		Expect(err).To(MatchError(models.ErrNoMessage))
		Expect(texts).To(Equal(numbers(1, 2)))
	})

	It("is refused when it was removed, replaced or its owner stayed away", func() {
		last := post("sam", "the last one")
		removed, replaced := join("karo", "removed"), join("karo", "api")
		Expect(environment.Remove(ctx, removed.Agent, "karo")).To(Succeed())

		replacement := join("karo", "api")

		_, removedErr := environment.ReadEarlier(ctx, removed.Agent, last.ID)
		_, replacedErr := environment.ReadEarlier(ctx, replaced.Agent, last.ID)
		environment.SetTime(integrationtest.Start.Add(integrationtest.OwnerLimit + 24*time.Hour))
		_, awayErr := environment.ReadEarlier(ctx, replacement.Agent, last.ID)

		Expect(removedErr).To(MatchError(models.ErrNoAgent))
		Expect(replacedErr).To(MatchError(models.ErrNoAgent))
		Expect(awayErr).To(MatchError(models.ErrOwnerAway))
	})
})
