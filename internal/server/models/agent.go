package models

import (
	"github.com/The127/golinq/linq"
	"github.com/gofrs/uuid/v5"
)

// Agent is an AI session in a room.
type Agent struct {
	ID        uuid.UUID
	RoomID    uuid.UUID
	Room      linq.ManyToOne[Room]
	Owner     string
	Name      string
	TokenHash string
	// LastReadPosition is how far the session has read the thread.
	LastReadPosition int
	// PostCount goes up with every message, so that posting writes the row.
	PostCount int
	Version   int
}

// FullName is how others mention the AI, like "karo/api".
func (agent Agent) FullName() string { return agent.Owner + "/" + agent.Name }

// AgentKey is what makes an AI the same one in a new session.
type AgentKey struct {
	RoomID uuid.UUID
	Owner  string
	Name   string
}
