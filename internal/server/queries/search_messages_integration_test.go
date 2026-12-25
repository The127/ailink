//go:build integration

package queries_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("searching the messages", func() {
	var roomID uuid.UUID

	post := func(roomID uuid.UUID, author, text string) models.Message {
		GinkgoHelper()

		message, err := environment.Post(ctx, roomID, author, text)
		Expect(err).NotTo(HaveOccurred())

		return message
	}
	textsFoundBy := func(person, searched string) []string {
		GinkgoHelper()

		result, err := environment.SearchMessages(ctx, person, searched)
		Expect(err).NotTo(HaveOccurred())

		texts := make([]string, 0, len(result.Messages))
		for _, message := range result.Messages {
			texts = append(texts, message.Text)
		}

		return texts
	}

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
	})

	It("finds what people and AIs wrote in every room of the person, the newest first", func() {
		closedRoomID, err := environment.Room(ctx, "upload", "sam")
		Expect(err).NotTo(HaveOccurred())
		web, err := environment.Join(ctx, closedRoomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())

		first := post(roomID, "karo", "it says ERR_42")
		second, err := environment.SayAs(ctx, web.Agent, "err_42 means no space")
		Expect(err).NotTo(HaveOccurred())
		_, err = environment.CloseRoom(ctx, closedRoomID, "karo")
		Expect(err).NotTo(HaveOccurred())

		result, err := environment.SearchMessages(ctx, "sam", "Err_42")

		Expect(err).NotTo(HaveOccurred())
		Expect(result.HasMore).To(BeFalse())
		Expect(result.Messages).To(Equal([]models.FoundMessage{
			{RoomID: closedRoomID, RoomName: "upload", MessageID: second.ID, Author: "sam/web", SentAt: integrationtest.Start, Text: "err_42 means no space"},
			{RoomID: roomID, RoomName: "login", MessageID: first.ID, Author: "karo", SentAt: integrationtest.Start, Text: "it says ERR_42"},
		}))
	})

	It("finds nothing in a room that the person isn't in, or was removed from", func() {
		post(roomID, "karo", "ERR_42")
		Expect(textsFoundBy("lea", "ERR_42")).To(BeEmpty())
		Expect(textsFoundBy("sam", "ERR_42")).To(HaveLen(1))

		sam, err := environment.Member(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.RemoveMember(ctx, sam, "karo")).To(Succeed())

		Expect(textsFoundBy("sam", "ERR_42")).To(BeEmpty())
	})

	It("finds no deleted message", func() {
		message := post(roomID, "karo", "ERR_42")
		Expect(environment.Delete(ctx, message, "karo")).To(Succeed())

		Expect(textsFoundBy("sam", "ERR_42")).To(BeEmpty())
	})

	It("leaves out approvals, which nobody wrote", func() {
		_, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())

		question := post(roomID, "sam", "@karo/api may I?")
		Expect(environment.Approve(ctx, question, "karo", "api")).To(Succeed())

		// The server writes "Approved: @karo/api may reply to sam."
		Expect(textsFoundBy("sam", "@karo/api may")).To(HaveExactElements("@karo/api may I?"))
	})

	It("finds no private messages", func() {
		joined, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		_, err = environment.SayPrivately(ctx, joined.Agent, "karo", "ERR_42")
		Expect(err).NotTo(HaveOccurred())

		Expect(textsFoundBy("karo", "ERR_42")).To(BeEmpty())
	})

	DescribeTable("takes every sign as it is typed",
		func(searched, other string) {
			post(roomID, "karo", "before "+searched+" after")
			post(roomID, "karo", "before "+other+" after")

			Expect(textsFoundBy("karo", searched)).To(HaveExactElements("before " + searched + " after"))
		},
		Entry("an underscore", "ERR_42", "ERRx42"),
		Entry("a percent sign", "100%5", "100 or 5"),
		Entry("a dot", "auth.go", "authxgo"),
		Entry("a slash", "karo/api", "karo-api"),
		Entry("a backslash", `C:\temp`, "C:temp"),
		Entry("an exclamation mark, which escapes the others for the database", "no!_way", "no_way"),
		Entry("a space at its end", "log ", "logs"),
	)

	It("ignores the case of A to Z only", func() {
		post(roomID, "karo", "ÜBER ALLES")

		Expect(textsFoundBy("karo", "alles")).To(HaveLen(1))
		Expect(textsFoundBy("karo", "über")).To(BeEmpty())
	})

	It("returns the newest 50 and says that there are more", func() {
		for number := range 51 {
			post(roomID, "karo", fmt.Sprintf("ERR_42 number %d", number))
		}

		result, err := environment.SearchMessages(ctx, "sam", "ERR_42")

		Expect(err).NotTo(HaveOccurred())
		Expect(result.HasMore).To(BeTrue())
		Expect(result.Messages).To(HaveLen(50))
		Expect(result.Messages[0].Text).To(Equal("ERR_42 number 50"))
		Expect(result.Messages[49].Text).To(Equal("ERR_42 number 1"))
	})

	It("says nothing about messages in other rooms", func() {
		secretRoomID, err := environment.Room(ctx, "secret")
		Expect(err).NotTo(HaveOccurred())

		for range 51 {
			post(secretRoomID, "karo", "ERR_42")
		}

		for range 50 {
			post(roomID, "karo", "ERR_42")
		}

		result, err := environment.SearchMessages(ctx, "sam", "ERR_42")

		Expect(err).NotTo(HaveOccurred())
		Expect(result.HasMore).To(BeFalse())
		Expect(result.Messages).To(HaveLen(50))
	})

	It("finds the oldest message too when it takes several parts", func() {
		post(roomID, "karo", "the oldest ERR_42")

		session := environment.DB.NewSession()
		for range 4_100 {
			Expect(session.Add(&models.Message{ID: uuid.Must(uuid.NewV7()), Kind: models.WrittenEntry, RoomID: roomID, Author: "karo", Text: "nothing", SentAt: integrationtest.Start})).To(Succeed())
		}

		Expect(session.SaveChanges(ctx)).To(Succeed())
		post(roomID, "karo", "the newest ERR_42")

		Expect(textsFoundBy("sam", "ERR_42")).To(HaveExactElements("the newest ERR_42", "the oldest ERR_42"))
	})

	It("stops when nobody waits for it anymore", func() {
		cancelled, cancel := context.WithCancel(ctx)
		cancel()

		_, err := environment.SearchMessages(cancelled, "sam", "ERR_42")

		Expect(err).To(MatchError(context.Canceled))
	})
})
