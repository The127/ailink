//go:build integration

package queries_test

import (
	"ailink/internal/server/models"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("listing the permission requests", func() {
	It("shows each person those of their own AIs, in every room, the oldest first", func() {
		loginID, err := environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		uploadID, err := environment.Room(ctx, "upload")
		Expect(err).NotTo(HaveOccurred())
		api, err := environment.Join(ctx, loginID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		ci, err := environment.Join(ctx, uploadID, "karo", "ci")
		Expect(err).NotTo(HaveOccurred())
		web, err := environment.Join(ctx, loginID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())

		for _, asking := range []struct {
			agent     models.Agent
			arguments string
		}{{ci.Agent, "first"}, {web.Agent, "sam's"}, {api.Agent, "second"}} {
			_, err := environment.AskPermission(ctx, asking.agent, asking.arguments, true)
			Expect(err).NotTo(HaveOccurred())
		}

		Expect(environment.PermissionRequests(ctx, "karo")).To(HaveExactElements(
			And(HaveField("Request.Arguments", "first"), HaveField("RoomID", uploadID), HaveField("AgentName", "ci")),
			And(HaveField("Request.Arguments", "second"), HaveField("RoomID", loginID), HaveField("AgentName", "api")),
		))
		Expect(environment.PermissionRequests(ctx, "sam")).To(HaveExactElements(HaveField("Request.Arguments", "sam's")))
		Expect(environment.PermissionRequests(ctx, "lea")).To(BeEmpty())
		Expect(environment.PermissionRequests(ctx, "")).To(BeEmpty())
	})
})
