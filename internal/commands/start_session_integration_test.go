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

func startSession(refreshToken string) string {
	GinkgoHelper()

	result, err := mediatr.Send[commands.StartSessionResult](ctx, env.Mediator, commands.StartSession{Login: models.Login{
		Username: "karo", IDToken: "id", RefreshToken: refreshToken, ValidUntil: integrationtest.Start.Add(time.Hour),
	}})
	Expect(err).NotTo(HaveOccurred())

	return result.Token
}

func useSession(token string) (string, error) {
	result, err := mediatr.Send[commands.UseSessionResult](ctx, env.Mediator, commands.UseSession{Token: token})
	return result.Username, err
}

var _ = Describe("StartSession", func() {
	It("gives a secret that names its user", func() {
		token := startSession("r")

		Expect(useSession(token)).To(Equal("karo"))
	})

	It("drops the sessions that are over", func() {
		old := startSession("r")

		env.SetTime(integrationtest.Start.Add(models.SessionLifetime))

		startSession("r")

		env.SetTime(integrationtest.Start)

		_, err := useSession(old)
		Expect(err).To(MatchError(models.ErrNoSession))
	})
})
