//go:build integration

package queries_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"cmp"
	"slices"
	"time"

	"github.com/The127/mediatr"
	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// What an AI gets to see is decided here. If you add a kind of entry, add one to
// the thread below and say who sees it on each way to read a thread.
var _ = Describe("a thread with every kind of entry", func() {
	var (
		roomID       uuid.UUID
		api, ci, web commands.JoinRoomResult
		cli          commands.JoinRoomResult
		// names says what each entry is, by its ID.
		names map[uuid.UUID]string
		// entries are all of the thread, in order.
		entries []models.Message
	)

	// must returns the message and gives it its text as its name.
	must := func(message models.Message, err error) models.Message {
		GinkgoHelper()
		Expect(err).NotTo(HaveOccurred())

		names[message.ID] = message.Text

		return message
	}
	join := func(owner, name string) commands.JoinRoomResult {
		GinkgoHelper()

		joined, err := environment.Join(ctx, roomID, owner, name)
		Expect(err).NotTo(HaveOccurred())

		return joined
	}
	post := func(author, text string) models.Message {
		GinkgoHelper()

		return must(environment.Post(ctx, roomID, author, text))
	}

	namesOf := func(messages []models.Message) []string {
		read := make([]string, 0, len(messages))
		for _, message := range messages {
			read = append(read, names[message.ID])
		}

		return read
	}
	namesByID := func(messages map[uuid.UUID]models.Message) []string {
		read := make([]string, 0, len(messages))
		for id := range messages {
			read = append(read, names[id])
		}

		return read
	}

	BeforeEach(func() {
		var err error

		names = map[uuid.UUID]string{}
		roomID, err = environment.Room(ctx, "login", "sam", "lea")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.LetOwnAgentsTalk(ctx, "karo", true)).To(Succeed())

		api, ci, web, cli = join("karo", "api"), join("karo", "ci"), join("sam", "web"), join("lea", "cli")

		post("sam", "a message")
		post("sam", "@karo a mention")
		must(environment.SayAs(ctx, api.Agent, "a message of karo/api"))
		post("karo", "@karo/api by its owner")
		post("sam", "@karo/api waits here")
		must(environment.SayAs(ctx, web.Agent, "@karo/api waits here too"))
		must(environment.SayAs(ctx, ci.Agent, "@karo/api freed"))

		Expect(environment.Approve(ctx, post("sam", "@karo/api approved"), "karo", "api")).To(Succeed())
		Expect(environment.Approve(ctx, post("sam", "@lea/cli approved"), "lea", "cli")).To(Succeed())

		approvedAndDeleted := post("sam", "@karo/api approved and deleted")
		Expect(environment.Approve(ctx, approvedAndDeleted, "karo", "api")).To(Succeed())
		Expect(environment.Delete(ctx, approvedAndDeleted, "sam")).To(Succeed())

		question := must(environment.Ask(ctx, api.Agent, "choices", "Retry", "Give up"))
		Expect(environment.Answer(ctx, question, "karo", "Retry")).To(Succeed())

		deletedQuestion := must(environment.Ask(ctx, api.Agent, "deleted choices", "Retry", "Give up"))
		Expect(environment.Answer(ctx, deletedQuestion, "karo", "Retry")).To(Succeed())
		Expect(environment.Delete(ctx, deletedQuestion, "karo")).To(Succeed())

		Expect(environment.Delete(ctx, post("sam", "deleted"), "sam")).To(Succeed())

		_, err = environment.RenameRoom(ctx, roomID, "karo", "login", "logout")
		Expect(err).NotTo(HaveOccurred())

		post("sam", "the end")

		entries, err = environment.DB.Source[models.Message]().ToList(ctx)
		Expect(err).NotTo(HaveOccurred())
		slices.SortFunc(entries, func(first, second models.Message) int { return cmp.Compare(first.Position, second.Position) })

		for _, entry := range entries {
			switch {
			case entry.Event != nil:
				names[entry.ID] = entry.Author + " " + *entry.Event
			case entry.Approves != nil:
				names[entry.ID] = "approval of: " + names[*entry.Approves]
			case entry.Deletes != nil:
				names[entry.ID] = "deletion of: " + names[*entry.Deletes]
			case entry.Answers != nil:
				names[entry.ID] = "answer to: " + names[*entry.Answers]
			}
		}
	})

	joins := []string{"karo joined", "sam joined", "lea joined", "karo/api joined", "karo/ci joined", "sam/web joined", "lea/cli joined"}
	everythingAfterTheJoins := []string{
		"a message",
		"@karo a mention",
		"a message of karo/api",
		"@karo/api by its owner",
		"@karo/api waits here",
		"@karo/api waits here too",
		"@karo/api freed",
		"@karo/api approved",
		"approval of: @karo/api approved",
		"@lea/cli approved",
		"approval of: @lea/cli approved",
		"@karo/api approved and deleted",
		"approval of: @karo/api approved and deleted",
		"deletion of: @karo/api approved and deleted",
		"choices",
		"answer to: choices",
		"deleted choices",
		"answer to: deleted choices",
		"deletion of: deleted choices",
		"deleted",
		"deletion of: deleted",
		"karo renamed",
		"the end",
	}
	writtenAndNotDeleted := []string{
		"a message",
		"@karo a mention",
		"a message of karo/api",
		"@karo/api by its owner",
		"@karo/api waits here",
		"@karo/api waits here too",
		"@karo/api freed",
		"@karo/api approved",
		"@lea/cli approved",
		"choices",
		"answer to: choices",
		"the end",
	}

	// visibleToAPI is without what it wrote itself.
	visibleToAPI := []string{
		"a message",
		"@karo a mention",
		"@karo/api by its owner",
		"@karo/api freed",
		"approval of: @karo/api approved",
		"@lea/cli approved",
		"answer to: choices",
		"the end",
	}
	// saidToAPI is without the last message.
	saidToAPI := []string{
		"a message",
		"@karo a mention",
		"a message of karo/api",
		"@karo/api by its owner",
		"@karo/api freed",
		"approval of: @karo/api approved",
		"@lea/cli approved",
		"choices",
		"answer to: choices",
	}
	questionsOfAPI := []string{"@karo/api approved", "choices"}

	It("shows people all of it", func() {
		everything := slices.Concat(joins, everythingAfterTheJoins)

		history, err := environment.ReadHistory(ctx, roomID, uuid.Nil)
		Expect(err).NotTo(HaveOccurred())
		news, err := environment.WaitForMessages(ctx, time.Second, roomID, uuid.Nil)
		Expect(err).NotTo(HaveOccurred())

		Expect(namesOf(entries)).To(Equal(everything))
		Expect(namesOf(history.Messages)).To(Equal(everything))
		Expect(namesOf(news)).To(Equal(everything))
	})

	It("exports what someone wrote and nobody deleted", func() {
		exported, err := environment.ReadExportPart(ctx, "karo", roomID, uuid.Nil)
		Expect(err).NotTo(HaveOccurred())

		Expect(namesOf(exported.Messages)).To(Equal(writtenAndNotDeleted))
	})

	It("finds what someone wrote and nobody deleted", func() {
		// Every text has an e, also those of approvals and answers.
		result, err := environment.SearchMessages(ctx, "karo", "e")
		Expect(err).NotTo(HaveOccurred())

		found := []string{}
		for _, message := range result.Messages {
			found = append([]string{names[message.MessageID]}, found...)
		}

		Expect(found).To(Equal(writtenAndNotDeleted))
	})

	It("counts what others wrote and nobody deleted as unread", func() {
		// firstUnreads reads one entry after the other. It returns those that count.
		firstUnreads := func(person string) []string {
			GinkgoHelper()

			var counted []string

			for index, entry := range entries[1:] {
				Expect(environment.ReadUpTo(ctx, entries[index], person)).To(Succeed())

				firstUnread, err := environment.FirstUnread(ctx, roomID, person)
				Expect(err).NotTo(HaveOccurred())
				unreadRooms, err := environment.UnreadRooms(ctx, person)
				Expect(err).NotTo(HaveOccurred())

				Expect(len(unreadRooms) > 0).To(Equal(firstUnread != nil), names[entry.ID])

				if firstUnread != nil && *firstUnread == entry.ID {
					counted = append(counted, names[entry.ID])
				}
			}

			return counted
		}

		Expect(firstUnreads("karo")).To(Equal([]string{
			"a message", "@karo a mention", "a message of karo/api", "@karo/api waits here", "@karo/api waits here too", "@karo/api freed",
			"@karo/api approved", "@lea/cli approved", "choices", "the end",
		}))
		Expect(firstUnreads("sam")).To(Equal([]string{
			"a message of karo/api", "@karo/api by its owner", "@karo/api waits here too", "@karo/api freed", "choices", "answer to: choices",
		}))
	})

	It("tells people only of messages that mention them", func() {
		result, err := environment.Mentions(ctx, "karo", uuid.Nil)
		Expect(err).NotTo(HaveOccurred())

		Expect(result.Mentions).To(HaveExactElements(HaveField("Text", "@karo a mention")))
	})

	It("asks owners only about the questions that wait for them", func() {
		textsFor := func(owner string) []string {
			GinkgoHelper()

			questions, err := environment.OpenQuestions(ctx, owner)
			Expect(err).NotTo(HaveOccurred())

			var texts []string
			for _, question := range questions {
				texts = append(texts, question.AgentName+": "+question.Text)
			}

			return texts
		}

		Expect(textsFor("karo")).To(Equal([]string{"api: @karo/api waits here", "api: @karo/api waits here too"}))
		Expect(textsFor("sam")).To(BeEmpty())
		Expect(textsFor("lea")).To(BeEmpty())
	})

	It("gives an AI what is new and what it may see", func() {
		woken, err := environment.WaitForMentions(ctx, time.Second, api.Agent)
		Expect(err).NotTo(HaveOccurred())

		Expect(namesOf(woken.Messages)).To(Equal(visibleToAPI))
		Expect(namesByID(woken.Questions)).To(ConsistOf(questionsOfAPI))
	})

	It("lets an AI read back what it may see", func() {
		earlier := func(agent models.Agent) queries.ReadEarlierResult {
			GinkgoHelper()

			result, err := environment.ReadEarlier(ctx, agent, entries[len(entries)-1].ID)
			Expect(err).NotTo(HaveOccurred())
			Expect(names[result.FirstMessageID]).To(Equal("a message"), "events don't count")
			Expect(result.HasOlder).To(BeFalse())

			return result
		}

		Expect(namesOf(earlier(api.Agent).Messages)).To(Equal(saidToAPI))
		Expect(namesByID(earlier(api.Agent).Questions)).To(ConsistOf(questionsOfAPI))

		Expect(namesOf(earlier(cli.Agent).Messages)).To(Equal([]string{
			"a message", "@karo a mention", "a message of karo/api", "@karo/api by its owner", "@karo/api waits here", "@karo/api waits here too",
			"@karo/api freed", "@karo/api approved", "approval of: @lea/cli approved", "choices", "answer to: choices",
		}))
		Expect(namesByID(earlier(cli.Agent).Questions)).To(ConsistOf("@lea/cli approved"))

		Expect(namesOf(earlier(web.Agent).Messages)).To(Equal(writtenAndNotDeleted[:len(writtenAndNotDeleted)-1]), "no approvals for others")
		Expect(earlier(web.Agent).Questions).To(BeEmpty())
	})

	It("shows a new session what the AI may see", func() {
		joined := join("karo", "api")

		Expect(namesOf(joined.Recent)).To(Equal(slices.Concat(saidToAPI, []string{"the end"})))
		Expect(namesByID(joined.Questions)).To(ConsistOf(questionsOfAPI))
		Expect(names[joined.FirstMessageID]).To(Equal("a message"), "events don't count")
	})

	It("says which entries woke an AI", func() {
		woken, err := environment.WaitForMentions(ctx, time.Second, api.Agent)
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.MarkRead(ctx, api.Agent, woken.Messages[len(woken.Messages)-1].ID)).To(Succeed())

		result, err := mediatr.Send[queries.ListAgentsResult](ctx, environment.Mediator, queries.ListAgents{RoomID: roomID, Person: "karo"})
		Expect(err).NotTo(HaveOccurred())

		var got []string

		for _, presence := range result.Agents {
			for _, messageID := range presence.GotMessageIDs {
				got = append(got, presence.Agent.Name+": "+names[messageID])
			}
		}

		Expect(got).To(Equal([]string{"api: @karo/api by its owner", "api: @karo/api freed", "api: @karo/api approved", "api: answer to: choices"}))
	})

	It("tells an AI of a replied-to entry only if it may see it", func() {
		// answeredFor asks about every entry at once, as if something replied to each.
		answeredFor := func(agent models.Agent) []string {
			GinkgoHelper()

			replies := make([]models.Message, 0, len(entries))
			for _, entry := range entries {
				replies = append(replies, models.Message{RepliesTo: &entry.ID})
			}

			answered, err := models.AnsweredVisibleTo(ctx, environment.DB.NewSession(), agent, replies)
			Expect(err).NotTo(HaveOccurred())

			return namesByID(answered)
		}

		Expect(answeredFor(api.Agent)).To(ConsistOf(
			"a message", "@karo a mention", "a message of karo/api", "@karo/api by its owner", "@karo/api freed", "@karo/api approved",
			"@lea/cli approved", "choices", "answer to: choices", "the end",
		))
		Expect(answeredFor(web.Agent)).To(ConsistOf(writtenAndNotDeleted))
	})
})
