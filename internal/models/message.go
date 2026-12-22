package models

import (
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// Message is one entry in a room's thread.
type Message struct {
	// Position is counted up by the database and puts the messages in order. A
	// UUID can't, because two messages saved at once may sort the other way
	// round, and a reader would miss one. Nothing outside the database sees it.
	Position int
	ID       uuid.UUID
	RoomID   uuid.UUID
	// Room makes the database refuse a message for a room that isn't there.
	Room   linq.ManyToOne[Room]
	Author string
	Text   string
	SentAt time.Time
	// Approves is the question that this message lets through to the AI named
	// in ApprovesFor. Only an approval has the two.
	Approves    *uuid.UUID
	ApprovesFor *string
	// Event is set on what the server writes itself, when Author joins or leaves
	// the room. Nothing a person or an AI sends can set it, so an event can't be
	// faked, and it has no Text.
	Event *string
	// JoiningPerson is only set on the event that a person joined.
	JoiningPerson *string
}

// What an event says its author did.
const (
	Joined = "joined"
	Left   = "left"
)

// PersonJoin is what there is only one of for each room and person.
type PersonJoin struct {
	RoomID        uuid.UUID
	JoiningPerson *string
}

// Approval is what there is only one of for each question and AI.
type Approval struct {
	Approves    *uuid.UUID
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

// VisibleTo drops events, which nobody said, the AI's own messages and what
// other AIs ask of it. Those wait for the owner's approval.
func VisibleTo(agent Agent, thread []Message) []Message {
	return slices.DeleteFunc(slices.Clone(thread), func(m Message) bool {
		return m.Event != nil || m.Author == agent.FullName() || (IsAI(m.Author) && Mentions(m.Text, agent.FullName()))
	})
}

// Wakes reports whether one of the messages is a person asking the AI.
func Wakes(agent Agent, thread []Message) bool {
	return slices.ContainsFunc(thread, func(m Message) bool { return !IsAI(m.Author) && Mentions(m.Text, agent.FullName()) })
}
