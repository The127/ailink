// Package rooms keeps the rooms and what is said in them.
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

// ConfigureModel tells golinq what the database holds.
func ConfigureModel(db *linq.DB) error {
	db.Entity[Room]()
	db.Entity[Message]()
	return nil
}
