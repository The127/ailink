//go:build integration

package commands_test

import (
	"ailink/internal/commands"
	"ailink/internal/integrationtest"
	"ailink/internal/models"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/The127/mediatr"
)

func endSession(token string) (commands.EndSessionResult, error) {
	return mediatr.Send[commands.EndSessionResult](ctx, env.Mediator, commands.EndSession{Token: token})
}

var _ = Describe("EndSession", func() {
	It("logs out and gives the refresh token back", func() {
		token := startSession("r")

		ended, err := endSession(token)

		Expect(err).NotTo(HaveOccurred())
		Expect(ended.IDToken).To(Equal("id"))
		Expect(env.Provider.Revoked).To(Equal([]string{"r"}))

		_, err = useSession(token)
		Expect(err).To(MatchError(models.ErrNoSession))
	})

	It("doesn't fail for someone who is logged out", func() {
		_, err := endSession("nope")

		Expect(err).NotTo(HaveOccurred())
	})

	It("wins over a renewal that is under way", func() {
		token := startSession("r")

		env.SetTime(integrationtest.Start.Add(2 * time.Hour))
		env.Provider.Hold = make(chan struct{})
		used := make(chan error)

		go func() {
			defer GinkgoRecover()

			_, err := useSession(token)
			used <- err
		}()

		Eventually(env.Provider.Renewals).WithTimeout(5 * time.Second).Should(Equal(1))

		_, err := endSession(token)
		Expect(err).NotTo(HaveOccurred())
		close(env.Provider.Hold)

		Expect(<-used).To(MatchError(models.ErrNoSession))
		Expect(env.Provider.Revoked).To(ContainElement("r+"))
	})
})
