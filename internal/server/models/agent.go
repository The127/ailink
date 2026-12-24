package models

import (
	"errors"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// Agent is an AI in a room. It stays the same one when a new session takes over.
type Agent struct {
	ID     uuid.UUID
	RoomID uuid.UUID
	Room   linq.ManyToOne[Room]
	Owner  string
	Name   string
	// MemberID is the owner's place in the room. It makes the database refuse an
	// AI whose owner isn't in the room, and refuse to remove an owner without their AIs.
	MemberID uuid.UUID
	Member   linq.ManyToOne[RoomMember]
	// SessionID is the session that speaks for the AI now.
	SessionID uuid.UUID
	Session   linq.ManyToOne[AgentSession]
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

// AgentWithSession matches the AI that the session speaks for. There is none if
// the AI was removed or a new session took its place.
func AgentWithSession(sessionID uuid.UUID) linq.Predicate[Agent] {
	return linq.NewPredicate(func(agent Agent) bool { return agent.SessionID == sessionID })
}

// AgentReadError is what a handler returns if it needs an AI and reading it
// failed with err.
func AgentReadError(err error) error {
	if errors.Is(err, linq.ErrNotFound) {
		return ErrNoAgent
	}

	return fmt.Errorf("reading the AI: %w", err)
}
