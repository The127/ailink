package models

import "github.com/The127/golinq/linq"

// Agent is an AI session in a room.
type Agent struct {
	ID        int
	RoomID    int
	Room      linq.ManyToOne[Room]
	Owner     string
	Name      string
	TokenHash string
	// LastReadID is how far the session has read the thread.
	LastReadID int
	// PostCount goes up with every message, so that posting writes the row.
	PostCount int
	Version   int
}

// FullName is how others mention the AI, like "karo/api".
func (a Agent) FullName() string { return a.Owner + "/" + a.Name }

// AgentKey is what makes an AI the same one in a new session.
type AgentKey struct {
	RoomID int
	Owner  string
	Name   string
}
