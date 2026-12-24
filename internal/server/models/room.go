package models

import (
	"time"

	"github.com/gofrs/uuid/v5"
)

// Room is one thread about one problem.
type Room struct {
	ID   uuid.UUID
	Name string
	// OpenedBy never changes. RoomMember.Manages says who manages the room now.
	OpenedBy string
	OpenedAt time.Time
	// ClosedBy and ClosedAt are nil while the room is open.
	ClosedBy *string
	ClosedAt *time.Time
	Version  int
}
