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

var _ = Describe("an AI looking at an image", func() {
	var (
		roomID uuid.UUID
		api    commands.JoinRoomResult
	)

	postImage := func(author, text string) (message models.Message, imageID uuid.UUID) {
		GinkgoHelper()

		written, err := environment.PostImages(ctx, roomID, author, text, commands.NewImage{Content: integrationtest.Picture(text)})
		Expect(err).NotTo(HaveOccurred())

		return written.Message, written.Images[written.Message.ID][0].ID
	}

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam", "lea")
		Expect(err).NotTo(HaveOccurred())
		api, err = environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
	})

	It("gets one of a message that wakes it, and one from before it joined", func() {
		message, imageID := postImage("karo", "@karo/api look")

		woken, err := environment.WaitForMentions(ctx, time.Second, api.Agent)
		Expect(err).NotTo(HaveOccurred())
		Expect(woken.Images).To(HaveKeyWithValue(message.ID, HaveExactElements(HaveField("ID", imageID))))

		cli, err := environment.Join(ctx, roomID, "karo", "cli")
		Expect(err).NotTo(HaveOccurred())
		Expect(cli.Images).To(HaveKey(message.ID))

		for _, agent := range []models.Agent{api.Agent, cli.Agent} {
			Expect(environment.ReadImageAs(ctx, agent, imageID)).To(HaveField("Content", integrationtest.Picture("@karo/api look")))
		}
	})

	It("gets one of a question only after its owner approved it", func() {
		question, imageID := postImage("sam", "@karo/api look")
		mine, err := environment.Post(ctx, roomID, "karo", "@karo/api and?")
		Expect(err).NotTo(HaveOccurred())

		_, err = environment.ReadImageAs(ctx, api.Agent, imageID)
		Expect(err).To(MatchError(models.ErrNoImage))
		waiting, err := environment.WaitForMentions(ctx, time.Second, api.Agent)
		Expect(err).NotTo(HaveOccurred())
		Expect(waiting.Images).To(BeEmpty())

		earlier, err := environment.ReadEarlier(ctx, api.Agent, mine.ID)
		Expect(err).NotTo(HaveOccurred())
		Expect(earlier.Images).To(BeEmpty())

		Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed())

		woken, err := environment.WaitForMentions(ctx, time.Second, api.Agent)
		Expect(err).NotTo(HaveOccurred())
		Expect(woken.Images).To(HaveKeyWithValue(question.ID, HaveExactElements(HaveField("ID", imageID))))
		Expect(environment.ReadImageAs(ctx, api.Agent, imageID)).To(HaveField("Content", Not(BeEmpty())))
	})

	It("gets one of another AI only when it gets the message", func() {
		web, err := environment.Join(ctx, roomID, "lea", "web")
		Expect(err).NotTo(HaveOccurred())
		posted, err := environment.PostImagesAs(ctx, web.Agent, "@karo/api look",
			commands.NewImage{Content: integrationtest.Picture("shown"), Description: "the dialog"})
		Expect(err).NotTo(HaveOccurred())

		question := posted.Message
		shown := posted.Images[question.ID]

		last, err := environment.Post(ctx, roomID, "karo", "@karo/api and?")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.ReadImageAs(ctx, api.Agent, shown[0].ID)).Error().To(MatchError(models.ErrNoImage))
		Expect(environment.WaitForMentions(ctx, time.Second, api.Agent)).To(HaveField("Images", BeEmpty()))
		Expect(environment.ReadEarlier(ctx, api.Agent, last.ID)).To(HaveField("Images", BeEmpty()))
		Expect(environment.Join(ctx, roomID, "karo", "cli")).To(HaveField("Images", HaveKeyWithValue(question.ID, shown)))

		open, err := environment.OpenQuestions(ctx, "karo")
		Expect(err).NotTo(HaveOccurred())
		Expect(open).To(HaveExactElements(HaveField("MessageID", question.ID)))

		Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed())

		Expect(environment.WaitForMentions(ctx, time.Second, api.Agent)).To(HaveField("Images", HaveKeyWithValue(question.ID, shown)))
		Expect(environment.ReadImageAs(ctx, api.Agent, shown[0].ID)).To(HaveField("Content", integrationtest.Picture("shown")))
	})

	It("gets its own, and none of an AI in another room", func() {
		image := commands.NewImage{Content: integrationtest.Picture("shown"), Description: "the dialog"}
		posted, err := environment.PostImagesAs(ctx, api.Agent, "look", image)
		Expect(err).NotTo(HaveOccurred())

		otherRoomID, err := environment.Room(ctx, "other")
		Expect(err).NotTo(HaveOccurred())
		elsewhere, err := environment.Join(ctx, otherRoomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		imageID := posted.Images[posted.Message.ID][0].ID
		Expect(environment.ReadImageAs(ctx, api.Agent, imageID)).To(HaveField("Content", image.Content))
		Expect(environment.ReadImageAs(ctx, elsewhere.Agent, imageID)).Error().To(MatchError(models.ErrNoImage))
	})

	It("gets one of a question that waits for another owner", func() {
		_, err := environment.Join(ctx, roomID, "lea", "web")
		Expect(err).NotTo(HaveOccurred())

		_, imageID := postImage("sam", "@lea/web look")

		Expect(environment.ReadImageAs(ctx, api.Agent, imageID)).To(HaveField("ContentType", "image/png"))
	})

	It("gets none of another room, of a deleted message, or that isn't there", func() {
		otherRoomID, err := environment.Room(ctx, "other")
		Expect(err).NotTo(HaveOccurred())
		elsewhere, err := environment.PostImages(ctx, otherRoomID, "karo", "look", commands.NewImage{Content: integrationtest.Picture("x")})
		Expect(err).NotTo(HaveOccurred())

		deleted, deletedImageID := postImage("karo", "look")
		Expect(environment.Delete(ctx, deleted, "karo")).To(Succeed())

		for _, imageID := range []uuid.UUID{elsewhere.Images[elsewhere.Message.ID][0].ID, deletedImageID, uuid.Must(uuid.NewV7())} {
			_, err := environment.ReadImageAs(ctx, api.Agent, imageID)
			Expect(err).To(MatchError(models.ErrNoImage))
		}
	})

	It("gets none after its owner was removed from the room", func() {
		web, err := environment.Join(ctx, roomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())
		sam, err := environment.Member(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())

		_, imageID := postImage("sam", "@sam/web look")
		Expect(environment.ReadImageAs(ctx, web.Agent, imageID)).Error().NotTo(HaveOccurred())

		Expect(environment.RemoveMember(ctx, sam, "karo")).To(Succeed())

		Expect(environment.ReadImageAs(ctx, web.Agent, imageID)).Error().To(MatchError(models.ErrNoAgent))
	})

	It("gets none after it was removed", func() {
		_, imageID := postImage("karo", "look")

		Expect(environment.Remove(ctx, api.Agent, "karo")).To(Succeed())

		_, err := environment.ReadImageAs(ctx, api.Agent, imageID)

		Expect(err).To(MatchError(models.ErrNoAgent))
	})
})
