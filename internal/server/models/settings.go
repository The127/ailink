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
	// OwnAgentsTalk lets the person's AIs reach each other without asking the person.
	OwnAgentsTalk bool
	// OwnAgentsTalkLimit is how many messages the person's AIs can send each other
	// in a row in a room. Then the next one waits until the person writes there.
	OwnAgentsTalkLimit int
}

// NewOwnerSettings returns the settings of someone who never chose.
func NewOwnerSettings(id uuid.UUID, owner string) *OwnerSettings {
	return &OwnerSettings{ID: id, Owner: owner, OwnAgentsTalkLimit: DefaultOwnAgentsTalkLimit}
}

// OwnerRoomSettings is what a person chose for their AIs in one room. A choice
// that is nil isn't made there, and then the one in their OwnerSettings counts.
type OwnerRoomSettings struct {
	ID              uuid.UUID
	RoomID          uuid.UUID
	Room            linq.ManyToOne[Room]
	Owner           string
	AnswersEveryone *bool
	OwnAgentsTalk   *bool
}

// InRoom works out what counts in a room where the person chose inRoom.
func (settings OwnerSettings) InRoom(inRoom OwnerRoomSettings) OwnerSettings {
	settings.AnswersEveryone = ChosenOr(inRoom.AnswersEveryone, settings.AnswersEveryone)
	settings.OwnAgentsTalk = ChosenOr(inRoom.OwnAgentsTalk, settings.OwnAgentsTalk)

	return settings
}

// ChosenOr returns what is chosen, or the other one if that is nil.
func ChosenOr[Choice any](chosen *Choice, other Choice) Choice {
	if chosen != nil {
		return *chosen
	}

	return other
}

// RoomChoiceChange is a change to one choice in OwnerRoomSettings. The zero value
// changes nothing.
type RoomChoiceChange[Choice any] struct {
	Changes bool
	// To is nil to make the choice in OwnerSettings count in the room again.
	To *Choice
}

// Over returns what the choice is after the change.
func (change RoomChoiceChange[Choice]) Over(stored *Choice) *Choice {
	if change.Changes {
		return change.To
	}

	return stored
}

// These are the numbers that OwnerSettings.OwnAgentsTalkLimit can have. Without a
// largest one, two AIs could keep answering each other and use up the person's
// quota or money.
const (
	SmallestOwnAgentsTalkLimit = 1
	DefaultOwnAgentsTalkLimit  = 10
	LargestOwnAgentsTalkLimit  = 100
)

// OwnerRoomKey is what there is only one of for each room and person.
type OwnerRoomKey struct {
	RoomID uuid.UUID
	Owner  string
}
