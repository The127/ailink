package models

import "github.com/gofrs/uuid/v5"

// PrivateNews is what one of a person's own AIs wrote to them in private that they
// haven't read. Only that person may learn of it.
type PrivateNews struct {
	RoomID    uuid.UUID
	RoomName  string
	AgentID   uuid.UUID
	AgentName string
	// UnreadCount is never 0.
	UnreadCount int
	// NewestMessageID is the last one that the person hasn't read.
	NewestMessageID uuid.UUID
}
