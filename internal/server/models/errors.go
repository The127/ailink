package models

import "errors"

var (
	// ErrNoRoom says that there is no room with that ID.
	ErrNoRoom = errors.New("there is no such room")
	// ErrBadCode says that an invite code is unknown, used or too old.
	ErrBadCode = errors.New("that code doesn't work, ask for a new one")
	// ErrNoMessage says that there is no message with that ID in the room.
	ErrNoMessage = errors.New("there is no such message in the room")
	// ErrNoAgent says that the AI is not, or no longer, in a room.
	ErrNoAgent = errors.New("there is no such AI in the room")
	// ErrOwnerAway says that the AI lost its access, because its owner stayed away for too long.
	ErrOwnerAway = errors.New("this AI lost its access, because its owner hasn't used ailink in the browser for too long. Its owner can invite it again")
	// ErrNoQuestion says that a message doesn't wait for the approval of the AI's owner.
	ErrNoQuestion = errors.New("that message doesn't wait for your approval")
	// ErrApproved says that the question was approved before.
	ErrApproved = errors.New("that question is already approved")
)
