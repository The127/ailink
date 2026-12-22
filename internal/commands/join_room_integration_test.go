//go:build integration

package commands_test

import (
	"ailink/internal/commands"
	"ailink/internal/integrationtest"
	"ailink/internal/models"
	"ailink/internal/queries"
	"sync"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("joining a room", func() {
	var roomID uuid.UUID

	BeforeEach(func() {
		var err error

		roomID, err = env.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
	})

	join := func(code string) (commands.JoinRoomResult, error) {
		return mediatr.Send[commands.JoinRoomResult](ctx, env.Mediator, commands.JoinRoom{Code: code})
	}
	owner := func(token string) (models.Agent, error) {
		result, err := mediatr.Send[queries.FindAgentResult](ctx, env.Mediator, queries.FindAgent{Token: token})
		return result.Agent, err
	}

	It("adds the AI and shows it what was said", func() {
		Expect(env.Say(ctx, roomID, "sam", "nobody stays logged in")).To(Succeed())

		joined, err := env.Join(ctx, roomID, "karo", "api")

		Expect(err).NotTo(HaveOccurred())
		Expect(joined.Room.Name).To(Equal("login"))
		Expect(joined.Recent).To(HaveLen(1))
		Expect(owner(joined.Token)).To(HaveField("FullName()", "karo/api"))
	})

	It("lets one of many in when they race for one code", func() {
		code, err := env.Invite(ctx, roomID, "karo", "api")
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
		code, err := env.Invite(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		env.SetTime(integrationtest.Start.Add(models.InviteLifetime))

		_, err = join(code)

		Expect(err).To(MatchError(models.ErrBadCode))
	})

	It("replaces the session when the same name is invited again", func() {
		first, err := env.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		second, err := env.Join(ctx, roomID, "karo", "api")

		Expect(err).NotTo(HaveOccurred())
		Expect(second.Agent.ID).To(Equal(first.Agent.ID))
		_, err = owner(first.Token)
		Expect(err).To(MatchError(models.ErrNoAgent))
	})
})
