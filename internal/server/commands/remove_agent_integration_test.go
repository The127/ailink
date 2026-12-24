//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("removing an AI", func() {
	var (
		roomID uuid.UUID
		joined commands.JoinRoomResult
	)

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		joined, err = environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
	})

	It("works for its owner only", func() {
		Expect(environment.Remove(ctx, joined.Agent, "sam")).To(MatchError(models.ErrNoAgent))
		Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed())
		Expect(environment.Remove(ctx, joined.Agent, "karo")).To(MatchError(models.ErrNoAgent))
	})

	It("removes an AI that reads while it is removed", func() {
		Expect(environment.Say(ctx, roomID, "sam", "hi")).To(Succeed())
		messages := thread(roomID)

		environment.Meanwhile(func() {
			Expect(environment.MarkRead(ctx, joined.Agent, messages[0].ID)).To(Succeed())
		})

		Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed())

		_, err := environment.FindAgent(ctx, joined.Token)
		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	It("deletes the private chat, also from the files, and a new AI of that name gets none of it", func() {
		const secret = "hunter2-is-between-us"

		_, err := environment.SayPrivately(ctx, joined.Agent, "karo", secret)
		Expect(err).NotTo(HaveOccurred())
		_, err = environment.SayPrivatelyAs(ctx, joined.Agent, secret)
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed())

		Expect(storedPrivateMessages()).To(BeZero())

		expectInNoFile(secret)

		again, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		Expect(again.PrivateRecent).To(BeEmpty())
	})

	It("leaves the private chats of other AIs alone", func() {
		other, err := environment.Join(ctx, roomID, "karo", "web")
		Expect(err).NotTo(HaveOccurred())
		_, err = environment.SayPrivately(ctx, other.Agent, "karo", "stay")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed())

		Expect(privateTexts(other.Agent, "karo")).To(Equal([]string{"stay"}))
	})

	It("also deletes a private message that is written while the AI is removed", func() {
		environment.Meanwhile(func() {
			_, err := environment.SayPrivately(ctx, joined.Agent, "karo", "one more thing")
			Expect(err).NotTo(HaveOccurred())
		})

		Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed())

		Expect(storedPrivateMessages()).To(BeZero())
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"karo/api joined", "karo/api left"}))
	})

	It("records that the AI left, and that it joined again", func() {
		Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed())
		_, err := environment.Join(ctx, roomID, "karo", "api")

		Expect(err).NotTo(HaveOccurred())
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"karo/api joined", "karo/api left", "karo/api joined"}))
	})

	It("records one leave when the AI is removed many times at once", func() {
		errs := integrationtest.AtOnce(10, func(int) error {
			return environment.Remove(ctx, joined.Agent, "karo")
		})

		Expect(errs).To(integrationtest.HaveOneWinner(models.ErrNoAgent))
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"karo/api joined", "karo/api left"}))
	})

	It("records one leave when another removal gets in between reading and saving", func() {
		environment.Meanwhile(func() {
			Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed())
		})

		Expect(environment.Remove(ctx, joined.Agent, "karo")).To(MatchError(models.ErrNoAgent))
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"karo/api joined", "karo/api left"}))
	})
})
