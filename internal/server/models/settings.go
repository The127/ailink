package models

import (
	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// OwnerSettings is what a person chose for their AIs in every room. Someone who
// never chose has none, and is then asked first.
type OwnerSettings struct {
	ID    uuid.UUID
	Owner string
	// AnswersEveryone lets other people's messages through without asking the owner.
	AnswersEveryone bool
	// AutoModeWarningHidden stops the warning that a session of theirs is in auto mode.
	AutoModeWarningHidden bool
}

// OwnerRoomSettings is what a person chose for their AIs in one room. It wins
// over their OwnerSettings.
type OwnerRoomSettings struct {
	ID              uuid.UUID
	RoomID          uuid.UUID
	Room            linq.ManyToOne[Room]
	Owner           string
	AnswersEveryone bool
}

// OwnerRoomKey is what there is only one of for each room and person.
type OwnerRoomKey struct {
	RoomID uuid.UUID
	Owner  string
}
