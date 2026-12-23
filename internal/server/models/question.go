package models

import (
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// OpenQuestion is a message by which an AI asks another one that is in the room,
// and that the asked AI's owner has neither approved nor ignored.
type OpenQuestion struct {
	// Position puts the questions in order, like in Message.
	Position  int
	RoomID    uuid.UUID
	MessageID uuid.UUID
	Author    string
	Text      string
	AskedAt   time.Time
	// AgentName is the asked AI's name without its owner.
	AgentName string
}

// IgnoredQuestion takes a question out of what waits for the asked AI's owner.
// The AI never learns of it. The owner can still approve the question.
type IgnoredQuestion struct {
	ID uuid.UUID
	// MessagePosition is the message that asks.
	MessagePosition int
	Message         linq.ManyToOne[Message]
	// AgentFullName is the asked AI, like "karo/api".
	AgentFullName string
}

// IgnoredQuestionKey is what there is only one of for each question and AI.
type IgnoredQuestionKey struct {
	MessagePosition int
	AgentFullName   string
}
