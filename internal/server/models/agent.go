package models

import (
	"errors"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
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

// AgentWithKey matches the AI with that key.
func AgentWithKey(key AgentKey) linq.Predicate[Agent] {
	return linq.NewPredicate(func(agent Agent) bool {
		return agent.RoomID == key.RoomID && agent.Owner == key.Owner && agent.Name == key.Name
	})
}

// AgentWithTokenHash matches the AI whose session has that token.
func AgentWithTokenHash(tokenHash string) linq.Predicate[Agent] {
	return linq.NewPredicate(func(agent Agent) bool { return agent.TokenHash == tokenHash })
}

// AgentReadError is what a handler returns if it needs an AI and reading it
// failed with err.
func AgentReadError(err error) error {
	if errors.Is(err, linq.ErrNotFound) {
		return ErrNoAgent
	}

	return fmt.Errorf("reading the AI: %w", err)
}
