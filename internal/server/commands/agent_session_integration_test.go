//go:build integration

package commands_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("an AI whose session is replaced, removed and used at once", func() {
	It("answers every request properly and leaves no session behind", func() {
		roomID, err := environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		joined, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Say(ctx, roomID, "karo", "@karo/api hi")).To(Succeed())
		messages := thread(roomID)
		questionID := messages[len(messages)-1].ID

		errs := integrationtest.AtOnce(60, func(index int) error {
			switch index % 6 {
			case 0:
				_, err := environment.Join(ctx, roomID, "karo", "api")
				return err
			case 1:
				return environment.Remove(ctx, joined.Agent, "karo")
			case 2:
				_, err := environment.SayAs(ctx, joined.Agent, "on it")
				return err
			case 3:
				return environment.MarkRead(ctx, joined.Agent, questionID)
			case 4:
				_, err := environment.FindAgent(ctx, joined.Token)
				return err
			default:
				_, err := environment.WaitForMentions(ctx, 5*time.Second, joined.Agent)
				return err
			}
		})

		// Only being gone is a proper reason to refuse.
		Expect(errs).To(HaveEach(Or(Succeed(), MatchError(models.ErrNoAgent))))

		agents, err := environment.DB.NewSession().Source[models.Agent]().AsNoTracking().ToList(ctx)
		Expect(err).NotTo(HaveOccurred())
		sessions, err := environment.DB.NewSession().Source[models.AgentSession]().AsNoTracking().ToList(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(sessions).To(HaveLen(len(agents)))
	})
})
