//go:build integration

package commands_test

import (
	"ailink/internal/integrationtest"
	"ailink/internal/models"
	"errors"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("UseSession", func() {
	later := integrationtest.Start.Add(2 * time.Hour)

	It("refuses an unknown secret", func() {
		_, err := useSession("nope")

		Expect(err).To(MatchError(models.ErrNoSession))
	})

	It("renews with each refresh token once", func() {
		token := startSession("r")

		env.SetTime(later)
		Expect(useSession(token)).To(Equal("karo"))
		env.SetTime(later.Add(2 * time.Hour))
		Expect(useSession(token)).To(Equal("karo"))

		Expect(env.Provider.Renewed).To(Equal([]string{"r", "r+"}))
	})

	It("renews once for requests at the same time", func() {
		token := startSession("r")

		env.SetTime(later)

		var requests sync.WaitGroup

		for range 10 {
			requests.Go(func() {
				defer GinkgoRecover()

				Expect(useSession(token)).To(Equal("karo"))
			})
		}

		requests.Wait()
		Expect(env.Provider.Renewals()).To(Equal(1))
	})

	It("ends when the provider refuses", func() {
		token := startSession("r")

		env.SetTime(later)
		env.Provider.Err = models.ErrLoginRefused

		_, err := useSession(token)

		Expect(err).To(MatchError(models.ErrNoSession))
		env.SetTime(integrationtest.Start)

		_, err = useSession(token)
		Expect(err).To(MatchError(models.ErrNoSession))
	})

	It("keeps the session when the provider is out of reach", func() {
		token := startSession("r")

		env.SetTime(later)
		env.Provider.Err = errors.New("unreachable")
		_, err := useSession(token)
		Expect(err).To(HaveOccurred())

		env.Provider.Err = nil
		env.SetTime(later.Add(time.Minute))

		Expect(useSession(token)).To(Equal("karo"))
	})

	It("lets nobody through on an attempt that follows a failed one", func() {
		token := startSession("r")

		env.SetTime(later)
		env.Provider.Err = errors.New("unreachable")
		_, err := useSession(token)
		Expect(err).To(HaveOccurred())

		env.Provider.Err, env.Provider.Hold = nil, make(chan struct{})
		renewed := make(chan error)

		go func() {
			defer GinkgoRecover()

			_, err := useSession(token)
			renewed <- err
		}()

		Eventually(env.Provider.Renewals).WithTimeout(5 * time.Second).Should(Equal(2))

		_, err = useSession(token)
		Expect(err).To(HaveOccurred())
		close(env.Provider.Hold)
		Expect(<-renewed).NotTo(HaveOccurred())
		Expect(useSession(token)).To(Equal("karo"))
	})

	It("ends a session without a refresh token with the login", func() {
		token := startSession("")

		env.SetTime(later)

		_, err := useSession(token)

		Expect(err).To(MatchError(models.ErrNoSession))
	})

	It("ends every session after its lifetime", func() {
		token := startSession("r")

		env.SetTime(integrationtest.Start.Add(models.SessionLifetime))

		_, err := useSession(token)

		Expect(err).To(MatchError(models.ErrNoSession))
	})
})
