package models

import (
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// PrivateMessage is one entry in the chat that only an AI and its owner see. It
// has a table of its own, so that nothing that reads Message can return it.
type PrivateMessage struct {
	// Position puts the messages in order, like in Message.
	Position int
	ID       uuid.UUID
	AgentID  uuid.UUID
	// Agent makes the database refuse a message for an AI that was removed, and
	// the removal of an AI that still has messages.
	Agent linq.ManyToOne[Agent]
	// FromAgent says that the AI wrote the message, and otherwise its owner did.
	FromAgent bool
	Text      string
	SentAt    time.Time
	// Received says that the other one of the two has read the message, or that it
	// was deleted and there is nothing left to read. A deletion has it from the start.
	Received bool
	// Deleted says that the owner deleted what was written here. Text is empty then.
	// The rest stays, because readers count on Position.
	Deleted bool
	// Deletes is the message that this entry says was deleted, like in Message. Only
	// the owner gets the entry.
	Deletes *uuid.UUID
}

// Delete takes out what was written. Neither side has anything to read there
// anymore, so it doesn't wake the AI and isn't news for the owner.
func (message *PrivateMessage) Delete() {
	message.Text, message.Deleted, message.Received = "", true, true
}

// PrivateDeletion is the entry that tells the owner's open pages that the message
// was deleted.
func PrivateDeletion(id uuid.UUID, message PrivateMessage, deletedAt time.Time) *PrivateMessage {
	return &PrivateMessage{ID: id, AgentID: message.AgentID, SentAt: deletedAt, Received: true, Deletes: &message.ID}
}

// PositionInPrivateChat is what finds the messages of a private chat in their order.
type PositionInPrivateChat struct {
	AgentID  uuid.UUID
	Position int
}

// PrivateMessageInChat matches the message with that ID, if it is in the AI's
// private chat.
func PrivateMessageInChat(agentID, messageID uuid.UUID) linq.Predicate[PrivateMessage] {
	return linq.NewPredicate(func(message PrivateMessage) bool {
		return message.AgentID == agentID && message.ID == messageID
	})
}

// AgentOfOwner matches the AI with that ID, if it is in the room and belongs to
// the person.
func AgentOfOwner(roomID, agentID uuid.UUID, owner string) linq.Predicate[Agent] {
	return linq.NewPredicate(func(agent Agent) bool {
		return agent.ID == agentID && agent.RoomID == roomID && agent.Owner == owner
	})
}
