//go:build integration

package queries_test

import (
	"ailink/internal/server/models"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("listing what is new in private", func() {
	var (
		loginID, uploadID uuid.UUID
		api, web, samsWeb models.Agent
	)

	join := func(roomID uuid.UUID, owner, name string) models.Agent {
		GinkgoHelper()

		joined, err := environment.Join(ctx, roomID, owner, name)
		Expect(err).NotTo(HaveOccurred())

		return joined.Agent
	}
	write := func(agent models.Agent) models.PrivateMessage {
		GinkgoHelper()

		message, err := environment.SayPrivatelyAs(ctx, agent, "@sam @karo/web between us")
		Expect(err).NotTo(HaveOccurred())

		return message
	}

	BeforeEach(func() {
		var err error

		loginID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		uploadID, err = environment.Room(ctx, "upload", "sam")
		Expect(err).NotTo(HaveOccurred())

		api, web, samsWeb = join(loginID, "karo", "api"), join(uploadID, "karo", "web"), join(loginID, "sam", "web")
	})

	It("has one entry with the newest message for each of the person's AIs, in every room", func() {
		write(api)
		fromWeb := write(web)
		fromAPI := write(api)

		Expect(environment.PrivateNews(ctx, "karo")).To(HaveExactElements(
			models.PrivateNews{RoomID: uploadID, RoomName: "upload", AgentID: web.ID, AgentName: "web", UnreadCount: 1, NewestMessageID: fromWeb.ID},
			models.PrivateNews{RoomID: loginID, RoomName: "login", AgentID: api.ID, AgentName: "api", UnreadCount: 2, NewestMessageID: fromAPI.ID},
		))
	})

	It("tells no other member and no AI, also not the owner's other AIs", func() {
		write(api)

		for _, other := range []string{"sam", "lea", api.FullName(), web.FullName(), samsWeb.FullName(), ""} {
			Expect(environment.PrivateNews(ctx, other)).To(BeEmpty(), other)
		}
	})

	It("leaves out what the owner wrote, has read or deleted", func() {
		_, err := environment.SayPrivately(ctx, api, "karo", "are you there?")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.PrivateNews(ctx, "karo")).To(BeEmpty())

		read := write(api)
		Expect(environment.MarkPrivateRead(ctx, api, "karo", read.ID)).To(Succeed())
		Expect(environment.PrivateNews(ctx, "karo")).To(BeEmpty())

		deleted := write(api)

		Expect(environment.PrivateNews(ctx, "karo")).To(HaveLen(1))

		Expect(environment.DeletePrivately(ctx, api, "karo", deleted.ID)).To(Succeed())
		Expect(environment.PrivateNews(ctx, "karo")).To(BeEmpty())
	})

	It("has nothing of a room that the owner left", func() {
		write(samsWeb)
		Expect(environment.PrivateNews(ctx, "sam")).To(HaveLen(1))

		sam, err := environment.Member(ctx, loginID, "sam")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.RemoveMember(ctx, sam, "sam")).To(Succeed())

		Expect(environment.PrivateNews(ctx, "sam")).To(BeEmpty())
	})
})
