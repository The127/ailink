//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"time"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("an AI posting", func() {
	var (
		roomID uuid.UUID
		joined commands.JoinRoomResult
	)

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login")
		Expect(err).NotTo(HaveOccurred())
		joined, err = environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
	})

	post := func() (models.Message, error) {
		return environment.SayAs(ctx, joined.Agent, "on it")
	}

	It("signs the message with the AI's full name", func() {
		Expect(post()).To(HaveField("Author", "karo/api"))
	})

	It("keeps what its session reads while it posts", func() {
		first, err := environment.Post(ctx, roomID, "karo", "@karo/api why?")
		Expect(err).NotTo(HaveOccurred())
		second, err := environment.Post(ctx, roomID, "karo", "@karo/api and since when?")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.MarkRead(ctx, joined.Agent, first.ID)).To(Succeed())

		environment.Meanwhile(func() {
			Expect(environment.MarkRead(ctx, joined.Agent, second.ID)).To(Succeed())
		})

		Expect(post()).Error().NotTo(HaveOccurred())

		Expect(environment.FindAgent(ctx, joined.Token)).To(HaveField("Session.Row", SatisfyAll(
			HaveField("LastReadPosition", second.Position),
			HaveField("AnsweredPosition", second.Position),
		)))
	})

	It("is refused once the AI was removed", func() {
		Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed())

		_, err := post()

		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	It("is refused when its owner is away, also if its token was checked before", func() {
		environment.SetTime(integrationtest.Start.Add(integrationtest.OwnerLimit + 24*time.Hour))

		_, err := post()

		Expect(err).To(MatchError(models.ErrOwnerAway))
		Expect(happened(roomID)).To(Equal([]string{"karo/api joined"}))
	})

	It("is refused when the AI is removed while it posts", func() {
		environment.Meanwhile(func() {
			Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed())
		})

		_, err := post()

		Expect(err).To(MatchError(models.ErrNoAgent))
		Expect(environment.Say(ctx, roomID, "sam", "anyone?")).To(Succeed())
		Expect(happened(roomID)).To(Equal([]string{"karo/api joined", "karo/api left", "sam joined", "sam: anyone?"}))
	})

	It("is refused when a new session takes its place while it posts", func() {
		environment.Meanwhile(func() {
			_, err := environment.Join(ctx, roomID, "karo", "api")
			Expect(err).NotTo(HaveOccurred())
		})

		_, err := post()

		Expect(err).To(MatchError(models.ErrNoAgent))
		Expect(happened(roomID)).To(Equal([]string{"karo/api joined"}))
	})

	It("keeps every message when the AI posts many at once", func() {
		errs := integrationtest.AtOnce(20, func(int) error {
			_, err := post()
			return err
		})

		Expect(errs).To(HaveEach(Succeed()))

		lines := happened(roomID)
		Expect(lines).To(HaveLen(21))
		Expect(lines[0]).To(Equal("karo/api joined"))
		Expect(lines[1:]).To(HaveEach("karo/api: on it"))
	})
})
