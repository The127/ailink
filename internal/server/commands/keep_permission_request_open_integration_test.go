//go:build integration

package commands_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("keeping a permission request open", func() {
	var api models.Agent

	BeforeEach(func() { _, api = roomWithAgent() })

	It("changes nothing but the time", func() {
		requestID := askPermission(api)

		environment.SetTime(integrationtest.Start.Add(30 * time.Second))

		Expect(environment.KeepPermissionRequestOpen(ctx, api, requestID)).To(Succeed())

		Expect(storedPermissionRequests()).To(HaveExactElements(And(
			HaveField("Arguments", askedCommand), HaveField("AskedAt", integrationtest.Start.Unix()),
			HaveField("LastHeardAt", integrationtest.Start.Add(30*time.Second).Unix()),
		)))
	})

	It("keeps the verdict while the session asks for it", func() {
		requestID := askPermission(api)

		errs := integrationtest.AtOnce(20, func(index int) error {
			if index == 7 {
				return environment.AnswerPermission(ctx, requestID, "karo", false)
			}

			return environment.KeepPermissionRequestOpen(ctx, api, requestID)
		})

		Expect(errs).To(HaveEach(Succeed()))
		Expect(environment.WaitForVerdict(ctx, time.Second, api, requestID)).To(Equal(models.Deny))
	})
})
