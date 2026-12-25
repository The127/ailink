package models

import "github.com/gofrs/uuid/v5"

// PrivateNews is what one of a person's own AIs wrote to them in private that they
// haven't read. Only that person may learn of it.
type PrivateNews struct {
	RoomID  uuid.UUID
	AgentID uuid.UUID
	// UnreadCount is never 0.
	UnreadCount int
}
