//go:build integration

package queries_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"time"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("waiting for a verdict", func() {
	var (
		roomID    uuid.UUID
		api       commands.JoinRoomResult
		requestID uuid.UUID
	)

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		api, err = environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		requestID, err = environment.AskPermission(ctx, api.Agent, "ls", true)
		Expect(err).NotTo(HaveOccurred())
	})

	It("ends as soon as the owner answers", func() {
		shortly(func() { Expect(environment.AnswerPermission(ctx, requestID, "karo", true)).To(Succeed()) })

		Expect(environment.WaitForVerdict(ctx, 5*time.Second, api.Agent, requestID)).To(Equal(models.Allow))
	})

	It("ends without a verdict as soon as the session is replaced", func() {
		shortly(func() {
			_, err := environment.Join(ctx, roomID, "karo", "api")
			Expect(err).NotTo(HaveOccurred())
		})

		_, err := environment.WaitForVerdict(ctx, 5*time.Second, api.Agent, requestID)

		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	It("ends without a verdict as soon as the owner leaves the room", func() {
		web, err := environment.Join(ctx, roomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())
		requestID, err := environment.AskPermission(ctx, web.Agent, "ls", true)
		Expect(err).NotTo(HaveOccurred())
		sam, err := environment.Member(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())

		shortly(func() { Expect(environment.RemoveMember(ctx, sam, "sam")).To(Succeed()) })

		_, err = environment.WaitForVerdict(ctx, 5*time.Second, web.Agent, requestID)

		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	It("finds only the requests of that session", func() {
		ownOther, err := environment.Join(ctx, roomID, "karo", "ci")
		Expect(err).NotTo(HaveOccurred())
		others, err := environment.Join(ctx, roomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.AnswerPermission(ctx, requestID, "karo", true)).To(Succeed())

		for _, agent := range []models.Agent{ownOther.Agent, others.Agent} {
			_, err := environment.WaitForVerdict(ctx, time.Second, agent, requestID)

			Expect(err).To(MatchError(models.ErrNoPermissionRequest))
			Expect(environment.KeepPermissionRequestOpen(ctx, agent, requestID)).To(MatchError(models.ErrNoPermissionRequest))
		}
	})

	It("gives no verdict to an AI whose owner stayed away", func() {
		environment.SetTime(integrationtest.Start.Add(integrationtest.OwnerLimit + 48*time.Hour))

		_, err := environment.WaitForVerdict(ctx, time.Second, api.Agent, requestID)

		Expect(err).To(MatchError(models.ErrOwnerAway))
	})
})
