//go:build integration

package commands_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"context"
	"time"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("answering a permission request", func() {
	var (
		roomID uuid.UUID
		api    models.Agent
	)

	BeforeEach(func() { roomID, api = roomWithAgent() })

	DescribeTable("gives the verdict to the session that asked",
		func(allow bool, want string) {
			requestID := askPermission(api)

			Expect(environment.AnswerPermission(ctx, requestID, "karo", allow)).To(Succeed())

			Expect(environment.WaitForVerdict(ctx, time.Second, api, requestID)).To(Equal(want))
			Expect(environment.PermissionRequests(ctx, "karo")).To(BeEmpty())
		},
		Entry("when it is allowed", true, models.Allow),
		Entry("when it is denied", false, models.Deny),
	)

	It("erases what was asked, also from the files", func() {
		requestID := askPermission(api)

		Expect(environment.AnswerPermission(ctx, requestID, "karo", true)).To(Succeed())

		Expect(storedPermissionRequests()).To(HaveExactElements(And(HaveField("Tool", ""), HaveField("Description", ""), HaveField("Arguments", ""))))
		expectInNoFile(askedSecret)
	})

	DescribeTable("is only the owner's to do",
		func(person string) {
			requestID := askPermission(api)

			Expect(environment.AnswerPermission(ctx, requestID, person, true)).To(MatchError(models.ErrNoPermissionRequest))

			Expect(environment.PermissionRequests(ctx, "karo")).To(HaveLen(1))
			expectNoVerdict(api, requestID, context.DeadlineExceeded)
		},
		Entry("not another person's", "sam"),
		Entry("not someone's whose name starts the same", "kar"),
		Entry("not someone's whose letters differ in case", "Karo"),
		Entry("not the AI's", "karo/api"),
		Entry("not nobody's", ""),
	)

	It("only denies what doesn't show in full", func() {
		requestID, err := environment.AskPermission(ctx, api, "a ⋯ 9 code points elided ⋯ b", false)
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.AnswerPermission(ctx, requestID, "karo", true)).To(MatchError(models.ErrNotAllShown))
		expectNoVerdict(api, requestID, context.DeadlineExceeded)

		Expect(environment.AnswerPermission(ctx, requestID, "karo", false)).To(Succeed())
		Expect(environment.WaitForVerdict(ctx, time.Second, api, requestID)).To(Equal(models.Deny))
	})

	It("answers one request and leaves the others", func() {
		first, second := askPermission(api), askPermission(api)

		Expect(environment.AnswerPermission(ctx, first, "karo", true)).To(Succeed())

		Expect(environment.PermissionRequests(ctx, "karo")).To(HaveExactElements(HaveField("Request.ID", second)))
		expectNoVerdict(api, second, context.DeadlineExceeded)
	})

	It("is refused after 10 minutes, although the session still waits", func() {
		requestID := askPermission(api)

		for waited := 30 * time.Second; waited < 10*time.Minute; waited += 30 * time.Second {
			environment.SetTime(integrationtest.Start.Add(waited))
			Expect(environment.KeepPermissionRequestOpen(ctx, api, requestID)).To(Succeed())
		}

		Expect(environment.PermissionRequests(ctx, "karo")).To(HaveLen(1))
		environment.SetTime(integrationtest.Start.Add(10 * time.Minute))

		Expect(environment.AnswerPermission(ctx, requestID, "karo", true)).To(MatchError(models.ErrNoPermissionRequest))
		Expect(environment.KeepPermissionRequestOpen(ctx, api, requestID)).To(MatchError(models.ErrNoPermissionRequest))
		Expect(environment.PermissionRequests(ctx, "karo")).To(BeEmpty())
		expectNoVerdict(api, requestID, models.ErrNoPermissionRequest)
	})

	It("is refused once the session stopped waiting, and stays refused", func() {
		requestID := askPermission(api)

		environment.SetTime(integrationtest.Start.Add(40 * time.Second))

		Expect(environment.AnswerPermission(ctx, requestID, "karo", true)).To(MatchError(models.ErrNoPermissionRequest))
		Expect(environment.KeepPermissionRequestOpen(ctx, api, requestID)).To(MatchError(models.ErrNoPermissionRequest))
		Expect(environment.PermissionRequests(ctx, "karo")).To(BeEmpty())
	})

	It("is refused after the AI was removed", func() {
		requestID := askPermission(api)
		Expect(environment.Remove(ctx, api, "karo")).To(Succeed())

		Expect(environment.AnswerPermission(ctx, requestID, "karo", true)).To(MatchError(models.ErrNoPermissionRequest))
	})

	It("never reaches a session that takes over, before or after the verdict", func() {
		answered, open := askPermission(api), askPermission(api)
		Expect(environment.AnswerPermission(ctx, answered, "karo", true)).To(Succeed())

		again := rejoin(roomID)

		Expect(environment.AnswerPermission(ctx, open, "karo", true)).To(MatchError(models.ErrNoPermissionRequest))
		Expect(environment.PermissionRequests(ctx, "karo")).To(BeEmpty())

		for _, requestID := range []uuid.UUID{answered, open} {
			expectNoVerdict(again, requestID, models.ErrNoPermissionRequest)
			expectNoVerdict(api, requestID, models.ErrNoAgent)
			Expect(environment.KeepPermissionRequestOpen(ctx, again, requestID)).To(MatchError(models.ErrNoPermissionRequest))
		}
	})

	Describe("at the same time", func() {
		It("gets one answer, also with different verdicts", func() {
			for range 10 {
				requestID := askPermission(api)

				errs := integrationtest.AtOnce(10, func(index int) error {
					return environment.AnswerPermission(ctx, requestID, "karo", index%2 == 0)
				})

				Expect(errs).To(integrationtest.HaveOneWinner(models.ErrAnswered))

				want := models.Deny

				for index, err := range errs {
					if err == nil && index%2 == 0 {
						want = models.Allow
					}
				}

				Expect(environment.WaitForVerdict(ctx, time.Second, api, requestID)).To(Equal(want))
			}
		})

		It("keeps the first verdict when a second one gets in between", func() {
			requestID := askPermission(api)

			environment.Meanwhile(func() {
				Expect(environment.AnswerPermission(ctx, requestID, "karo", false)).To(Succeed())
			})

			Expect(environment.AnswerPermission(ctx, requestID, "karo", true)).To(MatchError(models.ErrAnswered))
			Expect(environment.WaitForVerdict(ctx, time.Second, api, requestID)).To(Equal(models.Deny))
		})

		It("isn't allowed when the session is replaced in between", func() {
			requestID := askPermission(api)

			environment.Meanwhile(func() { rejoin(roomID) })

			Expect(environment.AnswerPermission(ctx, requestID, "karo", true)).To(MatchError(models.ErrNoPermissionRequest))
			Expect(storedPermissionRequests()).To(HaveExactElements(HaveField("Verdict", "")))
		})

		It("isn't allowed when the AI is removed in between", func() {
			requestID := askPermission(api)

			environment.Meanwhile(func() { Expect(environment.Remove(ctx, api, "karo")).To(Succeed()) })

			Expect(environment.AnswerPermission(ctx, requestID, "karo", true)).To(MatchError(models.ErrNoPermissionRequest))
			Expect(storedPermissionRequests()).To(BeEmpty())
		})
	})
})
