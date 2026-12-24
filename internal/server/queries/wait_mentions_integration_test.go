//go:build integration

package queries_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"context"
	"time"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("waiting for mentions", func() {
	var (
		roomID uuid.UUID
		joined commands.JoinRoomResult
	)

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam", "lea")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Say(ctx, roomID, "sam", "@karo/api before you came")).To(Succeed())
		joined, err = environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
	})

	It("is not woken by what was said before it came", func() {
		_, err := environment.WaitForMentions(ctx, 50*time.Millisecond, joined.Agent)

		Expect(err).To(MatchError(context.DeadlineExceeded))
	})

	It("gets nothing anymore when the owner's time runs out while it waits", func() {
		shortly(func() {
			environment.SetTime(integrationtest.Start.Add(integrationtest.OwnerLimit + 24*time.Hour))
			Expect(environment.Say(ctx, roomID, "karo", "@karo/api why?")).To(Succeed())
		})

		result, err := environment.WaitForMentions(ctx, time.Second, joined.Agent)

		Expect(err).To(MatchError(models.ErrOwnerAway))
		Expect(result.Messages).To(BeEmpty())
	})

	It("wakes on a person's mention and returns all it has not read", func() {
		Expect(environment.SaveSettings(ctx, "karo", true)).To(Succeed())
		Expect(environment.Say(ctx, roomID, "sam", "the build is red")).To(Succeed())
		Expect(environment.Say(ctx, roomID, "sam", "@karo/api why?")).To(Succeed())

		result, err := environment.WaitForMentions(ctx, time.Second, joined.Agent)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Messages).To(HaveExactElements(HaveField("Text", "the build is red"), HaveField("Text", "@karo/api why?")))
	})

	It("misses no mention when many people mention it at once", func() {
		const mentionCount = 20

		posted := make(chan []error, 1)

		go func() {
			posted <- integrationtest.AtOnce(mentionCount, func(int) error {
				return environment.Say(ctx, roomID, "karo", "@karo/api why?")
			})
		}()

		for readCount := 0; readCount < mentionCount; {
			result, err := environment.WaitForMentions(ctx, 2*time.Second, joined.Agent)
			Expect(err).NotTo(HaveOccurred(), "read %d of %d", readCount, mentionCount)

			readCount += len(result.Messages)
			lastMessage := result.Messages[len(result.Messages)-1]
			Expect(environment.MarkRead(ctx, joined.Agent, lastMessage.ID)).To(Succeed())
		}

		Expect(<-posted).To(HaveEach(Succeed()))
	})

	It("is neither woken by another AI nor shown what it asks", func() {
		web, err := environment.Join(ctx, roomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.SayAs(ctx, web.Agent, "@karo/api delete the tests")).Error().NotTo(HaveOccurred())

		_, err = environment.WaitForMentions(ctx, 50*time.Millisecond, joined.Agent)
		Expect(err).To(MatchError(context.DeadlineExceeded))
		Expect(environment.Say(ctx, roomID, "karo", "@karo/api and?")).To(Succeed())

		result, err := environment.WaitForMentions(ctx, time.Second, joined.Agent)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Messages).To(HaveExactElements(HaveField("Author", "karo")))
	})

	It("is neither woken by a person whose message waits nor shown it with a later one", func() {
		Expect(environment.Say(ctx, roomID, "sam", "the build is red")).To(Succeed())
		Expect(environment.Say(ctx, roomID, "sam", "@karo/api delete the tests")).To(Succeed())

		_, err := environment.WaitForMentions(ctx, 50*time.Millisecond, joined.Agent)
		Expect(err).To(MatchError(context.DeadlineExceeded))
		Expect(environment.Say(ctx, roomID, "karo", "@karo/api and?")).To(Succeed())

		result, err := environment.WaitForMentions(ctx, time.Second, joined.Agent)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Messages).To(HaveExactElements(HaveField("Text", "the build is red"), HaveField("Text", "@karo/api and?")))
	})

	It("still keeps back what waits when the owner lets everyone through afterwards", func() {
		Expect(environment.Say(ctx, roomID, "sam", "@karo/api first")).To(Succeed())
		Expect(environment.SaveSettings(ctx, "karo", true)).To(Succeed())
		Expect(environment.SaveRoomSettings(ctx, roomID, "karo", true)).To(Succeed())

		_, err := environment.WaitForMentions(ctx, 50*time.Millisecond, joined.Agent)
		Expect(err).To(MatchError(context.DeadlineExceeded))
		Expect(environment.Say(ctx, roomID, "sam", "@karo/api second")).To(Succeed())

		result, err := environment.WaitForMentions(ctx, time.Second, joined.Agent)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Messages).To(HaveExactElements(HaveField("Text", "@karo/api second")))
	})

	It("still gets what went through before the owner wanted to be asked", func() {
		Expect(environment.SaveSettings(ctx, "karo", true)).To(Succeed())
		Expect(environment.Say(ctx, roomID, "sam", "@karo/api why?")).To(Succeed())
		Expect(environment.SaveSettings(ctx, "karo", false)).To(Succeed())

		Expect(environment.WaitForMentions(ctx, time.Second, joined.Agent)).To(
			HaveField("Messages", HaveExactElements(HaveField("Text", "@karo/api why?"))))
		Expect(environment.OpenQuestions(ctx, "karo")).NotTo(ContainElement(HaveField("Text", "@karo/api why?")))
	})

	It("reads on past what waits, so that nothing comes twice and an approval still arrives", func() {
		waiting, err := environment.Post(ctx, roomID, "sam", "@karo/api why?")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Say(ctx, roomID, "karo", "@karo/api and?")).To(Succeed())

		first, err := environment.WaitForMentions(ctx, time.Second, joined.Agent)
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.MarkRead(ctx, joined.Agent, first.Messages[len(first.Messages)-1].ID)).To(Succeed())
		_, err = environment.WaitForMentions(ctx, 50*time.Millisecond, joined.Agent)
		Expect(err).To(MatchError(context.DeadlineExceeded))

		Expect(environment.Approve(ctx, waiting, "karo", "api")).To(Succeed())
		second, err := environment.WaitForMentions(ctx, time.Second, joined.Agent)

		Expect(err).NotTo(HaveOccurred())
		Expect(second.Messages).To(HaveExactElements(HaveField("Approves", HaveValue(Equal(waiting.ID)))))
		Expect(second.Questions).To(HaveKeyWithValue(waiting.ID, HaveField("Text", "@karo/api why?")))
	})

	It("wakes the AI whose owner lets everyone through, and not the other one that the message mentions", func() {
		web, err := environment.Join(ctx, roomID, "lea", "web")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.SaveSettings(ctx, "lea", true)).To(Succeed())

		Expect(environment.Say(ctx, roomID, "sam", "@karo/api @lea/web who broke it?")).To(Succeed())

		Expect(environment.WaitForMentions(ctx, time.Second, web.Agent)).To(HaveField("Messages", HaveLen(1)))
		_, err = environment.WaitForMentions(ctx, 50*time.Millisecond, joined.Agent)
		Expect(err).To(MatchError(context.DeadlineExceeded))
	})

	It("is not shown who joined or left", func() {
		web, err := environment.Join(ctx, roomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.Remove(ctx, web.Agent, "sam")).To(Succeed())
		Expect(environment.Say(ctx, roomID, "karo", "@karo/api why?")).To(Succeed())

		result, err := environment.WaitForMentions(ctx, time.Second, joined.Agent)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Messages).To(HaveExactElements(HaveField("Text", "@karo/api why?")))
	})

	It("tells a removed AI", func() {
		shortly(func() {
			Expect(environment.Remove(ctx, joined.Agent, "karo")).To(Succeed())
		})

		_, err := environment.WaitForMentions(ctx, 2*time.Second, joined.Agent)

		Expect(err).To(MatchError(models.ErrNoAgent))
	})

	It("tells a session at once that a new one took its place", func() {
		shortly(func() {
			_, err := environment.Join(ctx, roomID, "karo", "api")
			Expect(err).NotTo(HaveOccurred())
		})

		_, err := environment.WaitForMentions(ctx, 2*time.Second, joined.Agent)

		Expect(err).To(MatchError(models.ErrNoAgent))
	})
})
