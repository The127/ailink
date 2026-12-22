// Package models holds what ailink stores and the rules about it.
package models

import "errors"

var (
	// ErrNoRoom says that there is no room with that ID.
	ErrNoRoom = errors.New("there is no such room")
	// ErrBadCode says that an invite code is unknown, used or too old.
	ErrBadCode = errors.New("that code doesn't work, ask for a new one")
	// ErrNoAgent says that the AI is not, or no longer, in a room.
	ErrNoAgent = errors.New("there is no such AI in the room")
)
