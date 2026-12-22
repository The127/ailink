package models

import (
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/The127/golinq/linq"
)

// Message is one entry in a room's thread.
type Message struct {
	ID     int
	RoomID int
	// Room makes the database refuse a message for a room that isn't there.
	Room   linq.ManyToOne[Room]
	Author string
	Text   string
	SentAt time.Time
	// Approves is the question that this message lets through to the AI named
	// in ApprovesFor. Only an approval has the two.
	Approves    *int
	ApprovesFor *string
}

// Approval is what there is only one of for each question and AI.
type Approval struct {
	Approves    *int
	ApprovesFor *string
}

// Asks reports whether the message is another AI asking the AI with that name,
// which its owner has to approve.
func (m Message) Asks(name string) bool {
	return IsAI(m.Author) && m.Author != name && Mentions(m.Text, name)
}

// Mentions reports whether the text addresses the name with an @.
func Mentions(text, name string) bool {
	return regexp.MustCompile(`(^|\s)@` + regexp.QuoteMeta(name) + `($|[^\w/-])`).MatchString(text)
}

// IsAI tells by the name: a person's username can't hold a slash.
func IsAI(author string) bool { return strings.Contains(author, "/") }

// VisibleTo drops the AI's own messages and what other AIs ask of it. Those wait
// for the owner's approval.
func VisibleTo(agent Agent, thread []Message) []Message {
	return slices.DeleteFunc(slices.Clone(thread), func(m Message) bool {
		return m.Author == agent.FullName() || (IsAI(m.Author) && Mentions(m.Text, agent.FullName()))
	})
}

// Wakes reports whether one of the messages is a person asking the AI.
func Wakes(agent Agent, thread []Message) bool {
	return slices.ContainsFunc(thread, func(m Message) bool { return !IsAI(m.Author) && Mentions(m.Text, agent.FullName()) })
}
