package models

import (
	"slices"

	"github.com/The127/golinq/linq"
)

// EntryKind says what a Message is. It is stored, and the database refuses an entry
// whose fields don't fit its kind.
//
// To add a kind, name it here, add it to the lists below that it belongs to, and say
// in configureEntryKind which fields it has. A kind that is in no list is only shown to
// people, and never to an AI.
type EntryKind string

const (
	// WrittenEntry is what a person or an AI wrote.
	WrittenEntry EntryKind = "message"
	// AnswerEntry is the choice that a person made in a question of their AI. It has Answers and Choice.
	AnswerEntry EntryKind = "answer"
	// ApprovalEntry lets a question through to an AI. It has Approves and ApprovesFor.
	ApprovalEntry EntryKind = "approval"
	// EventEntry is what the server writes when something happens to the room. It has Event.
	EventEntry EntryKind = "event"
	// DeletionEntry says that a message was deleted. It has Deletes.
	DeletionEntry EntryKind = "deletion"
)

var (
	entryKinds = []EntryKind{WrittenEntry, AnswerEntry, ApprovalEntry, EventEntry, DeletionEntry}
	// writtenKinds are those that a person or an AI wrote, and not the server.
	writtenKinds = []EntryKind{WrittenEntry, AnswerEntry}
	// kindsForAIs are those that an AI may see. Which AI sees which entry is up to VisibleToAgent.
	kindsForAIs = []EntryKind{WrittenEntry, AnswerEntry, ApprovalEntry}
)

// configureEntryKind lets the database refuse an entry whose fields don't fit its
// kind. A field that only one kind has is set exactly in the entries of that kind.
func configureEntryKind(builder *linq.EntityBuilder[Message]) {
	builder.HasCheckConstraint("ck_messages_kind", func(message Message) bool {
		return slices.Contains(entryKinds, message.Kind) &&
			(message.Answers != nil) == (message.Kind == AnswerEntry) &&
			(message.Approves != nil) == (message.Kind == ApprovalEntry) &&
			(message.ApprovesFor != nil) == (message.Kind == ApprovalEntry) &&
			(message.Event != nil) == (message.Kind == EventEntry) &&
			(message.Deletes != nil) == (message.Kind == DeletionEntry) &&
			(message.Choice == "" || message.Kind == AnswerEntry) &&
			((message.Choices == "" && message.RepliesTo == nil) || message.Kind == WrittenEntry) &&
			(!message.Deleted || message.Kind == WrittenEntry || message.Kind == AnswerEntry) &&
			((message.Text == "" && message.WaitsFor == "" && message.LetThroughTo == "") ||
				(message.Kind != EventEntry && message.Kind != DeletionEntry))
	})
}

// IsWritten reports whether a person or an AI wrote the message, and not the server.
func (message Message) IsWritten() bool { return slices.Contains(writtenKinds, message.Kind) }

// IsWrittenAndThere reports whether someone wrote the message and it's still there.
// WrittenAndThere is the same for a query.
func (message Message) IsWrittenAndThere() bool { return message.IsWritten() && !message.Deleted }

// WrittenAndThere matches what someone wrote and nobody deleted.
func WrittenAndThere() linq.Predicate[Message] {
	return linq.NewPredicate(func(message Message) bool {
		return slices.Contains(writtenKinds, message.Kind) && !message.Deleted
	})
}

// isForAIs reports whether there is an AI that may see the message. ForAIs is the
// same for a query.
func (message Message) isForAIs() bool {
	return slices.Contains(kindsForAIs, message.Kind) && !message.Deleted
}

// ForAIs matches what some AI may see. It leaves out events and deletions, which
// nobody said, and what was deleted. Whether a certain AI may see a message depends
// on whole names in its text, which SQL can't find, so ask VisibleToAgent about each.
func ForAIs() linq.Predicate[Message] {
	return linq.NewPredicate(func(message Message) bool {
		return slices.Contains(kindsForAIs, message.Kind) && !message.Deleted
	})
}

// VisibleToAgent reports whether this AI may see the message. Besides what no AI may
// see, that leaves out approvals for other AIs and what waits for its owner's approval.
func (message Message) VisibleToAgent(agent Agent) bool {
	return message.isForAIs() && !message.ApprovesForAnother(agent.FullName()) && !message.Asks(agent.FullName())
}
