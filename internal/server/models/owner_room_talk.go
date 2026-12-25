package models

import (
	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// OwnerRoomTalk counts what a person's AIs send each other in one room, for
// OwnerSettings.OwnAgentsTalkLimit. It is no setting.
type OwnerRoomTalk struct {
	ID     uuid.UUID
	RoomID uuid.UUID
	Room   linq.ManyToOne[Room]
	Owner  string
	// SentInARow counts the messages since the person last wrote in the room. Those
	// that came after the limit count too.
	SentInARow int
}
