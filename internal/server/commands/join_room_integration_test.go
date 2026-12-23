//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"context"
	"sync"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("joining a room", func() {
	var roomID uuid.UUID

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
	})

	join := func(code string) (commands.JoinRoomResult, error) {
		return mediatr.Send[commands.JoinRoomResult](ctx, environment.Mediator, commands.JoinRoom{Code: code})
	}
	owner := func(token string) (models.Agent, error) {
		result, err := mediatr.Send[queries.FindAgentResult](ctx, environment.Mediator, queries.FindAgent{Token: token})
		return result.Agent, err
	}

	It("adds the AI and shows it what was said", func() {
		Expect(environment.Say(ctx, roomID, "sam", "nobody stays logged in")).To(Succeed())

		joined, err := environment.Join(ctx, roomID, "karo", "api")

		Expect(err).NotTo(HaveOccurred())
		Expect(joined.Room.Name).To(Equal("login"))
		Expect(joined.Recent).To(HaveLen(1))
		Expect(owner(joined.Token)).To(HaveField("FullName()", "karo/api"))
	})

	It("lets one of many in when they race for one code", func() {
		code, err := environment.Invite(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		results := make(chan error, 10)

		var joins sync.WaitGroup
		for range 10 {
			joins.Go(func() {
				_, err := join(code)
				results <- err
			})
		}

		joins.Wait()
		close(results)

		wins := 0

		for err := range results {
			if err == nil {
				wins++
				continue
			}

			Expect(err).To(MatchError(models.ErrBadCode))
		}

		Expect(wins).To(Equal(1))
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
		_, err = owner(first.Token)
		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	It("leaves an AI alone when someone else invites its name", func() {
		karos, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		sams, err := environment.Join(ctx, roomID, "sam", "api")

		Expect(err).NotTo(HaveOccurred())
		Expect(sams.Agent.ID).NotTo(Equal(karos.Agent.ID))
		Expect(owner(karos.Token)).To(HaveField("FullName()", "karo/api"))
		Expect(owner(sams.Token)).To(HaveField("FullName()", "sam/api"))
	})

	It("wakes a reconnected AI with what it was asked while it was away", func() {
		_, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Say(ctx, roomID, "sam", "@karo/api are you back?")).To(Succeed())

		again, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		waiting, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()

		result, err := mediatr.Send[queries.WaitMentionsResult](waiting, environment.Mediator, queries.WaitMentions{Agent: again.Agent})

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Messages).To(ConsistOf(HaveField("Text", "@karo/api are you back?")))
	})

	It("records that the AI joined, but not that it got a new session", func() {
		_, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		_, err = environment.Join(ctx, roomID, "karo", "api")

		Expect(err).NotTo(HaveOccurred())
		Expect(happened(roomID)).To(Equal([]string{"karo/api joined"}))
	})

	It("records one join when sessions of one name join at once", func() {
		var codes []string

		for range 10 {
			code, err := environment.Invite(ctx, roomID, "karo", "api")
			Expect(err).NotTo(HaveOccurred())

			codes = append(codes, code)
		}

		var joins sync.WaitGroup
		for _, code := range codes {
			joins.Go(func() {
				defer GinkgoRecover()

				_, err := join(code)
				Expect(err).NotTo(HaveOccurred())
			})
		}

		joins.Wait()

		Expect(happened(roomID)).To(Equal([]string{"karo/api joined"}))
	})

	It("records one join when another session gets in between reading and saving", func() {
		first, err := environment.Invite(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		second, err := environment.Invite(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		raced := false

		environment.DB.OnSaving(func(context.Context, *linq.SaveContext) error {
			if !raced {
				raced = true

				_, err := join(second)
				Expect(err).NotTo(HaveOccurred())
			}

			return nil
		})

		joined, err := join(first)

		Expect(err).NotTo(HaveOccurred())
		Expect(owner(joined.Token)).To(HaveField("FullName()", "karo/api"))
		Expect(happened(roomID)).To(Equal([]string{"karo/api joined"}))
	})

	It("shows the AI the last 50 messages and no events", func() {
		for range 50 {
			Expect(environment.Say(ctx, roomID, "sam", "x")).To(Succeed())
		}

		_, err := environment.Join(ctx, roomID, "karo", "web")
		Expect(err).NotTo(HaveOccurred())

		joined, err := environment.Join(ctx, roomID, "karo", "api")

		Expect(err).NotTo(HaveOccurred())
		Expect(joined.Recent).To(HaveLen(50))
		Expect(joined.Recent).To(HaveEach(HaveField("Event", BeNil())))
	})
})
