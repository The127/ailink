//go:build integration

package commands_test

import (
	"ailink/internal/server/models"
	"context"
	"time"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("asking for a permission", func() {
	var (
		roomID uuid.UUID
		api    models.Agent
	)

	BeforeEach(func() { roomID, api = roomWithAgent() })

	It("tells neither the room nor any AI", func() {
		before := happened(roomID)

		askPermission(api)

		Expect(happened(roomID)).To(Equal(before))

		_, err := environment.WaitForMentions(ctx, 50*time.Millisecond, api)
		Expect(err).To(MatchError(context.DeadlineExceeded))
	})

	It("shows characters that hide or reorder text", func() {
		_, err := environment.AskPermission(ctx, api, "rm\u202e -rf\u200b\n~", true)
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.PermissionRequests(ctx, "karo")).To(HaveExactElements(HaveField("Request.Arguments", "rm<U+202E> -rf<U+200B>\n~")))
	})

	It("is refused for a session that was replaced", func() {
		rejoin(roomID)

		_, err := environment.AskPermission(ctx, api, askedCommand, true)

		Expect(err).To(MatchError(models.ErrNoAgent))
		Expect(storedPermissionRequests()).To(BeEmpty())
	})

	It("stores nothing when the session is replaced or the AI removed in between", func() {
		for _, closeSession := range []func(){
			func() { rejoin(roomID) },
			func() { Expect(environment.Remove(ctx, api, "karo")).To(Succeed()) },
		} {
			environment.Meanwhile(closeSession)

			_, err := environment.AskPermission(ctx, api, askedCommand, true)

			Expect(err).To(MatchError(models.ErrNoAgent))
			Expect(storedPermissionRequests()).To(BeEmpty())
			expectInNoFile(askedSecret)

			api = rejoin(roomID)
		}
	})
})
