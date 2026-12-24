package models

import (
	"time"

	"github.com/gofrs/uuid/v5"
)

// Room is one thread about one problem.
type Room struct {
	ID       uuid.UUID
	Name     string
	OpenedBy string
	OpenedAt time.Time
	// ClosedBy and ClosedAt are nil while the room is open.
	ClosedBy *string
	ClosedAt *time.Time
	Version  int
}

// RefuseRemoval returns why the remover may not take the person out of the room,
// or nil if they may. Everyone can leave but the person who opened the room, so
// that someone can always remove others. OpenedBy never changes, so nobody can
// race on it.
func (room Room) RefuseRemoval(person, remover string) error {
	switch {
	case remover != room.OpenedBy && remover != person:
		return ErrNotYourRoom
	case person == room.OpenedBy:
		return ErrOpenerStays
	default:
		return nil
	}
}
