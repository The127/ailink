//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"context"
	"errors"
	"time"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("erasing the closed permission requests", func() {
	var (
		roomID uuid.UUID
		api    models.Agent
	)

	BeforeEach(func() { roomID, api = roomWithAgent() })

	DescribeTable("takes out what nobody can answer anymore, also from the files",
		func(closeRequest func()) {
			askPermission(api)
			closeRequest()

			Expect(environment.EraseClosedPermissionRequests(ctx)).To(Succeed())

			Expect(storedPermissionRequests()).To(BeEmpty())
			expectInNoFile(askedSecret)
		},
		Entry("when the session stopped waiting", func() { environment.SetTime(integrationtest.Start.Add(40 * time.Second)) }),
		Entry("when the session is replaced", func() { rejoin(roomID) }),
	)

	It("keeps those that are open, and a verdict that the session hasn't fetched", func() {
		open, answered := askPermission(api), askPermission(api)
		Expect(environment.AnswerPermission(ctx, answered, "karo", true)).To(Succeed())

		Expect(environment.EraseClosedPermissionRequests(ctx)).To(Succeed())

		Expect(environment.PermissionRequests(ctx, "karo")).To(HaveExactElements(HaveField("Request.ID", open)))
		Expect(environment.WaitForVerdict(ctx, time.Second, api, answered)).To(Equal(models.Allow))
	})

	It("tries the files again after another program held them up", func() {
		held := true
		handler := commands.NewEraseClosedPermissionRequestsHandler(environment.DB, environment.Clock, func(context.Context) error {
			if held {
				return errors.New("another program is reading the database")
			}

			return nil
		})

		askPermission(api)
		rejoin(roomID)

		_, err := handler.Handle(ctx, commands.EraseClosedPermissionRequests{})
		Expect(err).To(MatchError(ContainSubstring("another program is reading the database")))
		Expect(storedPermissionRequests()).To(BeEmpty())

		_, err = handler.Handle(ctx, commands.EraseClosedPermissionRequests{})
		Expect(err).To(HaveOccurred(), "nothing is left to delete, but the files still hold it")

		held = false
		_, err = handler.Handle(ctx, commands.EraseClosedPermissionRequests{})
		Expect(err).NotTo(HaveOccurred())
	})
})
