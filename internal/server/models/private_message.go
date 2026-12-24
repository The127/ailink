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
	// Received says that the other one of the two has read the message.
	Received bool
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
