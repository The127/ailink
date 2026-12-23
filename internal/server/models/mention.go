package models

import (
	"ailink/internal/wire"

	"github.com/gofrs/uuid/v5"
)

// Mention is a message that addresses a person, in any room.
type Mention struct {
	// Position puts the mentions in order, like in Message.
	Position  int
	RoomID    uuid.UUID
	RoomName  string
	MessageID uuid.UUID
	Author    string
	Text      string
}

// Addresses reports whether the message really mentions the person, and not only
// someone whose name starts the same.
func (mention Mention) Addresses(username string) bool { return wire.Mentions(mention.Text, username) }
