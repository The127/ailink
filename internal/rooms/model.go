// Package rooms keeps the rooms, what is said in them and who is in them.
package rooms

import (
	"time"

	"github.com/The127/golinq/linq"
)

// Room is one thread about one problem.
type Room struct {
	ID       int
	Name     string
	OpenedBy string
	OpenedAt time.Time
}

// Message is one entry in a room's thread.
type Message struct {
	ID     int
	RoomID int
	// Room makes the database refuse a message for a room that isn't there.
	Room   linq.ManyToOne[Room]
	Author string
	Text   string
	SentAt time.Time
}

// Invite lets one AI session into one room, once.
type Invite struct {
	ID        int
	CodeHash  string
	RoomID    int
	Room      linq.ManyToOne[Room]
	Owner     string
	AgentName string
	// ExpiresAt is in Unix seconds, so that the database can compare it.
	ExpiresAt int64
	Used      bool
}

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
}

// FullName is how others mention the AI, like "karo/api".
func (a Agent) FullName() string { return a.Owner + "/" + a.Name }

type agentKey struct {
	RoomID int
	Owner  string
	Name   string
}

type agentConfiguration struct{}

func (agentConfiguration) Configure(builder *linq.EntityBuilder[Agent]) {
	builder.HasIndex(func(a Agent) any { return agentKey{RoomID: a.RoomID, Owner: a.Owner, Name: a.Name} }).IsUnique()
	builder.HasIndex(func(a Agent) any { return a.TokenHash }).IsUnique()
}

type inviteConfiguration struct{}

func (inviteConfiguration) Configure(builder *linq.EntityBuilder[Invite]) {
	builder.HasIndex(func(i Invite) any { return i.CodeHash }).IsUnique()
}

// ConfigureModel tells golinq what the database holds.
func ConfigureModel(db *linq.DB) error {
	db.Entity[Room]()
	db.Entity[Message]()
	if err := db.Apply(agentConfiguration{}); err != nil {
		return err
	}
	return db.Apply(inviteConfiguration{})
}
