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
	// Kind says which of the fields below the entry has.
	Kind   EntryKind
	RoomID uuid.UUID
	// Room makes the database refuse a message for a room that isn't there.
	Room   linq.ManyToOne[Room]
	Author string
	Text   string
	SentAt time.Time
	// WaitsFor names the AIs, separated by spaces, whose owners have to approve
	// this message of a person before their AI gets it. It is decided once, when
	// the message is posted, so a later change of the settings doesn't count for it.
	// An AI's message isn't noted there, because it waits for every other AI that it
	// mentions, except those in LetThroughTo.
	WaitsFor string
	// LetThroughTo names the AIs, separated by spaces, that get this message of
	// another AI without an approval, because the owner of both lets them talk to
	// each other. Like WaitsFor, it is decided once.
	LetThroughTo string
	// OverLimitFor names the AIs, separated by spaces, that this message of another
	// AI has to wait for, because the AIs of their owner had sent each other as many
	// messages in a row as the owner allows. Like WaitsFor, it is decided once.
	OverLimitFor string
	// Approves is the question that this message lets through to the AI named
	// in ApprovesFor. Only an approval has the two.
	Approves    *uuid.UUID
	ApprovesFor *string
	// Event is set on what the server writes itself, when Author joins or leaves
	// the room, starts to manage it or renames it. Nothing a person or an AI sends can
	// set it, so an event can't be faked, and it has no Text.
	Event *string
	// Deleted says that someone deleted what was written here. Text, WaitsFor,
	// LetThroughTo, OverLimitFor, Choices and Choice are empty then. The rest stays,
	// because readers count on Position.
	Deleted bool
	// Deletes is the message that this entry says was deleted. Readers only ask
	// for what is new, so they learn of a deletion from an entry of its own.
	Deletes *uuid.UUID
	// Choices is what an AI offers its owner to choose from, one in each line.
	Choices string
	// Answers is the question of an AI in which Author, its owner, picked Choice.
	// Only such an answer has the two.
	Answers *uuid.UUID
	Choice  string
	// RepliesTo is the message that this one answers. Read it with
	// AnsweredMessages or AnsweredVisibleTo, so that a deletion counts for it too.
	RepliesTo *uuid.UUID
}

// What an event says its author did.
const (
	Joined = "joined"
	Left   = "left"
	// Manages says that Author manages the room from now on, because whoever did
	// it before handed it over.
	Manages = "manages"
	// TookOver says that Author manages the room from now on, because whoever did it
	// before was away for too long.
	TookOver = "took-over"
	// Renamed says that Author gave the room another name. The names aren't kept,
	// because the old one can hold something that shouldn't be there.
	Renamed = "renamed"
)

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
// its owner has to approve. Another AI's message does, unless it was let through
// when it was posted. A person's does if the owner wanted to be asked then.
func (message Message) Asks(name string) bool {
	if IsAI(message.Author) {
		return message.Author != name && wire.Mentions(message.Text, name) && !slices.Contains(message.LetThroughToNames(), name)
	}

	return slices.Contains(message.WaitsForNames(), name)
}

// WaitsForNames is WaitsFor as a list.
func (message Message) WaitsForNames() []string { return strings.Fields(message.WaitsFor) }

// WaitFor notes which AIs have to wait for their owners' approval.
func (message *Message) WaitFor(names []string) { message.WaitsFor = strings.Join(names, " ") }

// LetThroughToNames is LetThroughTo as a list.
func (message Message) LetThroughToNames() []string { return strings.Fields(message.LetThroughTo) }

// LetThrough notes which AIs of the same owner get the message without an approval.
func (message *Message) LetThrough(names []string) { message.LetThroughTo = strings.Join(names, " ") }

// OverLimitForNames is OverLimitFor as a list.
func (message Message) OverLimitForNames() []string { return strings.Fields(message.OverLimitFor) }

// StopAtLimit notes which AIs of the same owner don't get the message without an
// approval, only because the owner's limit is reached.
func (message *Message) StopAtLimit(names []string) { message.OverLimitFor = strings.Join(names, " ") }

// AuthorsOwner is the owner of the AI that wrote the message. A person stands for
// themselves.
func (message Message) AuthorsOwner() string {
	owner, _, _ := strings.Cut(message.Author, "/")

	return owner
}

// MentionsOfOwnAIs returns the other AIs that an AI's message mentions and that
// have the same owner. Like for others' AIs, they don't have to be in the room.
func (message Message) MentionsOfOwnAIs() []string {
	if !IsAI(message.Author) {
		return nil
	}

	return slices.DeleteFunc(wire.MentionedIn(message.Text), func(name string) bool {
		owner, _, isAgent := strings.Cut(name, "/")

		return !isAgent || owner != message.AuthorsOwner() || name == message.Author
	})
}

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

// DeletableBy returns why the person may not delete the message, or nil if they
// may: they or one of their AIs wrote it. It goes by the author's name, so an AI
// that left the room counts too.
func (message Message) DeletableBy(username string) error {
	if message.AuthorsOwner() != username {
		return ErrNotYourMessage
	}

	// An answer only goes with its question.
	if message.Kind != WrittenEntry {
		return ErrNothingWritten
	}

	return nil
}

// Delete takes out what was written.
func (message *Message) Delete() {
	message.Text, message.Choices, message.Choice = "", "", ""
	message.WaitsFor, message.LetThroughTo, message.OverLimitFor = "", "", ""
	message.RepliesTo, message.Deleted = nil, true
}

// IsAI tells by the name: a person's username can't hold a slash.
func IsAI(author string) bool { return strings.Contains(author, "/") }

// ApprovesForAnother reports whether the message is an approval for an AI other
// than the one with that name.
func (message Message) ApprovesForAnother(name string) bool {
	return message.ApprovesFor != nil && *message.ApprovesFor != name
}

// VisibleTo is what the AI may see of the thread, without its own messages, which
// are nothing new to it.
func VisibleTo(agent Agent, thread []Message) []Message {
	return slices.DeleteFunc(ConversationOf(agent, thread), func(message Message) bool {
		return message.Author == agent.FullName()
	})
}

// ConversationOf is everything that the AI may see of the thread, with its own
// messages.
func ConversationOf(agent Agent, thread []Message) []Message {
	return slices.DeleteFunc(slices.Clone(thread), func(message Message) bool {
		return !message.VisibleToAgent(agent)
	})
}

// Wakes reports whether one of the messages is a person or another AI asking the
// AI, without having to wait for its owner.
func Wakes(agent Agent, thread []Message) bool {
	return slices.ContainsFunc(thread, func(message Message) bool {
		return message.Author != agent.FullName() && !message.Asks(agent.FullName()) && wire.Mentions(message.Text, agent.FullName())
	})
}
