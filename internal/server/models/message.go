package models

import (
	"ailink/internal/wire"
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
	// WaitsFor names the AIs, separated by spaces, whose owners have to approve
	// this message of a person before their AI gets it. It is decided once, when
	// the message is posted, so a later change of the settings doesn't count for it.
	// An AI's message always waits, so it isn't noted there.
	WaitsFor string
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

// MessageInRoom matches the message with that ID, if it is in the room.
func MessageInRoom(roomID, messageID uuid.UUID) linq.Predicate[Message] {
	return linq.NewPredicate(func(message Message) bool {
		return message.RoomID == roomID && message.ID == messageID
	})
}

// Asks reports whether the message asks something of the AI with that name that
// its owner has to approve. Another AI's message always does. A person's does if
// the owner wanted to be asked when it was posted.
func (message Message) Asks(name string) bool {
	if IsAI(message.Author) {
		return message.Author != name && wire.Mentions(message.Text, name)
	}

	return slices.Contains(message.WaitsForNames(), name)
}

// WaitsForNames is WaitsFor as a list.
func (message Message) WaitsForNames() []string { return strings.Fields(message.WaitsFor) }

// WaitFor notes which AIs have to wait for their owners' approval.
func (message *Message) WaitFor(names []string) { message.WaitsFor = strings.Join(names, " ") }

// MentionsOfOthersAIs returns the AIs that the message mentions and that don't
// belong to its author, by owner. They don't have to be in the room, because an
// AI that joins later would read the message too.
func (message Message) MentionsOfOthersAIs() map[string][]string {
	namesByOwner := map[string][]string{}

	for _, name := range wire.MentionedIn(message.Text) {
		if owner, _, isAgent := strings.Cut(name, "/"); isAgent && owner != message.Author {
			namesByOwner[owner] = append(namesByOwner[owner], name)
		}
	}

	return namesByOwner
}

// IsAI tells by the name: a person's username can't hold a slash.
func IsAI(author string) bool { return strings.Contains(author, "/") }

// ApprovesForAnother reports whether the message is an approval for an AI other
// than the one with that name.
func (message Message) ApprovesForAnother(name string) bool {
	return message.ApprovesFor != nil && *message.ApprovesFor != name
}

// VisibleTo drops events, which nobody said, the AI's own messages, approvals
// for other AIs and what waits for its owner's approval.
func VisibleTo(agent Agent, thread []Message) []Message {
	return slices.DeleteFunc(slices.Clone(thread), func(message Message) bool {
		return message.Event != nil || message.Author == agent.FullName() ||
			message.ApprovesForAnother(agent.FullName()) || message.Asks(agent.FullName())
	})
}

// Wakes reports whether one of the messages is a person asking the AI, without
// having to wait for its owner.
func Wakes(agent Agent, thread []Message) bool {
	return slices.ContainsFunc(thread, func(message Message) bool {
		return !IsAI(message.Author) && !message.Asks(agent.FullName()) && wire.Mentions(message.Text, agent.FullName())
	})
}
