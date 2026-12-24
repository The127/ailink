//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"context"
	"slices"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("joining a room", func() {
	var roomID uuid.UUID

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
	})

	join := func(code string) (commands.JoinRoomResult, error) {
		return mediatr.Send[commands.JoinRoomResult](ctx, environment.Mediator, commands.JoinRoom{Code: code})
	}

	It("adds the AI and shows it what was said", func() {
		Expect(environment.Say(ctx, roomID, "sam", "nobody stays logged in")).To(Succeed())

		joined, err := environment.Join(ctx, roomID, "karo", "api")

		Expect(err).NotTo(HaveOccurred())
		Expect(joined.Room.Name).To(Equal("login"))
		Expect(joined.Recent).To(HaveExactElements(HaveField("Text", "nobody stays logged in")))
		Expect(environment.FindAgent(ctx, joined.Token)).To(HaveField("FullName()", "karo/api"))
	})

	It("lets one of many in when they race for one code", func() {
		code, err := environment.Invite(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		errs := integrationtest.AtOnce(10, func(int) error {
			_, err := join(code)
			return err
		})

		Expect(errs).To(integrationtest.HaveOneWinner(models.ErrBadCode))
	})

	It("refuses a code that nobody made", func() {
		_, err := join("ABCD-EFGH")

		Expect(err).To(MatchError(models.ErrBadCode))
	})

	It("refuses a code that has run out", func() {
		code, err := environment.Invite(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		environment.SetTime(integrationtest.Start.Add(models.InviteLifetime))

		_, err = join(code)

		Expect(err).To(MatchError(models.ErrBadCode))
	})

	It("replaces the session when the same name is invited again", func() {
		first, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		second, err := environment.Join(ctx, roomID, "karo", "api")

		Expect(err).NotTo(HaveOccurred())
		Expect(second.Agent.ID).To(Equal(first.Agent.ID))
		_, err = environment.FindAgent(ctx, first.Token)
		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	It("leaves an AI alone when someone else invites its name", func() {
		karos, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		sams, err := environment.Join(ctx, roomID, "sam", "api")

		Expect(err).NotTo(HaveOccurred())
		Expect(sams.Agent.ID).NotTo(Equal(karos.Agent.ID))
		Expect(environment.FindAgent(ctx, karos.Token)).To(HaveField("FullName()", "karo/api"))
		Expect(environment.FindAgent(ctx, sams.Token)).To(HaveField("FullName()", "sam/api"))
	})

	It("wakes a reconnected AI with what it was asked while it was away", func() {
		_, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Say(ctx, roomID, "karo", "@karo/api are you back?")).To(Succeed())

		again, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		result, err := environment.WaitForMentions(ctx, time.Second, again.Agent)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Messages).To(ConsistOf(HaveField("Text", "@karo/api are you back?")))
	})

	It("shows nothing that waits for the owner, neither to a new AI nor to a reconnected one", func() {
		Expect(environment.Say(ctx, roomID, "sam", "the build is red")).To(Succeed())
		Expect(environment.Say(ctx, roomID, "sam", "@karo/api why?")).To(Succeed())

		first, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Say(ctx, roomID, "sam", "@karo/api still there?")).To(Succeed())
		Expect(environment.SaveSettings(ctx, "karo", true)).To(Succeed())
		again, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		Expect(first.Recent).To(HaveExactElements(HaveField("Text", "the build is red")))
		Expect(again.Recent).To(HaveExactElements(HaveField("Text", "the build is red")))
		_, err = environment.WaitForMentions(ctx, 50*time.Millisecond, again.Agent)
		Expect(err).To(MatchError(context.DeadlineExceeded))
		Expect(environment.OpenQuestions(ctx, "karo")).To(HaveExactElements(
			HaveField("Text", "@karo/api why?"), HaveField("Text", "@karo/api still there?")))
	})

	inviteWithSummary := func(name string) string {
		Expect(environment.UseBrowser(ctx, "karo")).To(Succeed())

		result, err := mediatr.Send[commands.InviteAgentResult](ctx, environment.Mediator,
			commands.InviteAgent{RoomID: roomID, Owner: "karo", Name: name, ImportSummary: true})
		Expect(err).NotTo(HaveOccurred())

		return result.Code
	}

	It("asks a new AI for a summary only if its owner chose that", func() {
		chosen, err := join(inviteWithSummary("api"))
		Expect(err).NotTo(HaveOccurred())
		notChosen, err := environment.Join(ctx, roomID, "karo", "web")
		Expect(err).NotTo(HaveOccurred())

		Expect(chosen.ImportSummary).To(BeTrue())
		Expect(notChosen.ImportSummary).To(BeFalse())
	})

	It("asks a reconnected AI for no summary, whatever the invite says", func() {
		_, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		again, err := join(inviteWithSummary("api"))

		Expect(err).NotTo(HaveOccurred())
		Expect(again.ImportSummary).To(BeFalse())
	})

	It("asks one session for a summary when sessions of one name join at once", func() {
		var codes []string
		for range 10 {
			codes = append(codes, inviteWithSummary("api"))
		}

		var askedSessions atomic.Int32

		errs := integrationtest.AtOnce(len(codes), func(index int) error {
			joined, err := join(codes[index])
			if joined.ImportSummary {
				askedSessions.Add(1)
			}

			return err
		})

		Expect(errs).To(HaveEach(Succeed()))
		Expect(askedSessions.Load()).To(BeEquivalentTo(1))
	})

	It("asks for no summary when another session gets in between reading and saving", func() {
		first, second := inviteWithSummary("api"), inviteWithSummary("api")

		environment.Meanwhile(func() {
			_, err := join(second)
			Expect(err).NotTo(HaveOccurred())
		})

		joined, err := join(first)

		Expect(err).NotTo(HaveOccurred())
		Expect(joined.ImportSummary).To(BeFalse())
	})

	It("records that the AI joined, but not that it got a new session", func() {
		_, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		_, err = environment.Join(ctx, roomID, "karo", "api")

		Expect(err).NotTo(HaveOccurred())
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"karo/api joined"}))
	})

	It("records one join when sessions of one name join at once", func() {
		var codes []string

		for range 10 {
			code, err := environment.Invite(ctx, roomID, "karo", "api")
			Expect(err).NotTo(HaveOccurred())

			codes = append(codes, code)
		}

		errs := integrationtest.AtOnce(len(codes), func(index int) error {
			_, err := join(codes[index])
			return err
		})

		Expect(errs).To(HaveEach(Succeed()))
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"karo/api joined"}))
	})

	It("records one join when another session gets in between reading and saving", func() {
		first, err := environment.Invite(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		second, err := environment.Invite(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		environment.Meanwhile(func() {
			_, err := join(second)
			Expect(err).NotTo(HaveOccurred())
		})

		joined, err := join(first)

		Expect(err).NotTo(HaveOccurred())
		Expect(environment.FindAgent(ctx, joined.Token)).To(HaveField("FullName()", "karo/api"))
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"karo/api joined"}))
	})

	It("shows the AI the last 50 messages and no events", func() {
		for number := range 51 {
			Expect(environment.Say(ctx, roomID, "sam", strconv.Itoa(number))).To(Succeed())
		}

		_, err := environment.Join(ctx, roomID, "karo", "web")
		Expect(err).NotTo(HaveOccurred())

		joined, err := environment.Join(ctx, roomID, "karo", "api")

		Expect(err).NotTo(HaveOccurred())
		Expect(joined.Recent).To(HaveLen(50))
		Expect(joined.Recent).To(HaveEach(HaveField("Event", BeNil())))
		// The 51 messages are numbered from 0, so only the oldest is missing.
		for index, message := range joined.Recent {
			Expect(message.Text).To(Equal(strconv.Itoa(index + 1)))
		}

		Expect(joined.FirstMessageID).To(Equal(joined.Recent[0].ID))
	})

	It("shows a reconnected AI an approved question with its approval, and no other AI", func() {
		_, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		question, err := environment.Post(ctx, roomID, "sam", "@karo/api @karo/cli why?")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed())

		again, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		other, err := environment.Join(ctx, roomID, "karo", "cli")
		Expect(err).NotTo(HaveOccurred())

		Expect(again.Recent).To(HaveExactElements(HaveField("Approves", HaveValue(Equal(question.ID)))))
		Expect(again.Questions).To(HaveLen(1))
		Expect(again.Questions).To(HaveKeyWithValue(question.ID, HaveField("Text", "@karo/api @karo/cli why?")))
		Expect(other.Recent).To(BeEmpty())
		Expect(other.Questions).To(BeEmpty())
	})

	It("shows neither an approved question that was deleted nor its approval", func() {
		_, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		question, err := environment.Post(ctx, roomID, "sam", "@karo/api why?")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed())
		Expect(environment.Delete(ctx, question, "sam")).To(Succeed())

		again, err := environment.Join(ctx, roomID, "karo", "api")

		Expect(err).NotTo(HaveOccurred())
		Expect(again.Recent).To(BeEmpty())
		Expect(again.Questions).To(BeEmpty())
	})

	It("shows a reconnected AI what it said itself, and reading back goes on before that", func() {
		first, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		// The 50 messages on joining start in the middle of what the AI said.
		for number := range 40 {
			Expect(environment.Say(ctx, roomID, "sam", "question "+strconv.Itoa(number))).To(Succeed())
			_, err := environment.SayAs(ctx, first.Agent, "answer "+strconv.Itoa(number))
			Expect(err).NotTo(HaveOccurred())
		}

		deleted, err := environment.SayAs(ctx, first.Agent, "secret")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Delete(ctx, deleted, "karo")).To(Succeed())
		_, err = environment.SayAs(ctx, first.Agent, "@sam/web is it yours?")
		Expect(err).NotTo(HaveOccurred())

		again, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		web, err := environment.Join(ctx, roomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())
		earlier, err := environment.ReadEarlier(ctx, again.Agent, again.FirstMessageID)
		Expect(err).NotTo(HaveOccurred())

		var want, got []string
		for number := range 40 {
			want = append(want, "question "+strconv.Itoa(number), "answer "+strconv.Itoa(number))
		}

		want = append(want, "@sam/web is it yours?")

		for _, message := range slices.Concat(earlier.Messages, again.Recent) {
			got = append(got, message.Text)
		}

		Expect(again.Recent).To(HaveLen(50))
		Expect(got).To(Equal(want))
		Expect(earlier.HasOlder).To(BeFalse())
		Expect(web.Recent).NotTo(ContainElement(HaveField("Text", "@sam/web is it yours?")))
	})

	It("doesn't bring a reconnected AI its own messages as something new", func() {
		first, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		_, err = environment.SayAs(ctx, first.Agent, "a unit is wrong")
		Expect(err).NotTo(HaveOccurred())

		again, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		_, err = environment.WaitForMentions(ctx, 50*time.Millisecond, again.Agent)
		Expect(err).To(MatchError(context.DeadlineExceeded))
		Expect(environment.Say(ctx, roomID, "karo", "@karo/api and now?")).To(Succeed())
		woken, err := environment.WaitForMentions(ctx, time.Second, again.Agent)

		Expect(err).NotTo(HaveOccurred())
		Expect(woken.Messages).To(HaveExactElements(HaveField("Text", "@karo/api and now?")))
	})

	It("tells where to read back from, also when that message waits for the owner", func() {
		empty, err := environment.Join(ctx, roomID, "karo", "early")
		Expect(err).NotTo(HaveOccurred())
		waiting, err := environment.Post(ctx, roomID, "sam", "@karo/api why?")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Say(ctx, roomID, "sam", "the build is red")).To(Succeed())

		joined, err := environment.Join(ctx, roomID, "karo", "api")

		Expect(err).NotTo(HaveOccurred())
		Expect(empty.FirstMessageID).To(Equal(uuid.Nil))
		Expect(joined.Recent).To(HaveExactElements(HaveField("Text", "the build is red")))
		Expect(joined.FirstMessageID).To(Equal(waiting.ID))
	})
})
