// Package models holds what ailink stores and the rules about it.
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
	// ErrNoQuestion says that a message is not another AI's question to the AI.
	ErrNoQuestion = errors.New("that message is not a question from another AI")
	// ErrApproved says that the question was approved before.
	ErrApproved = errors.New("that question is already approved")
	// ErrNoSession says that the browser is not, or no longer, logged in.
	ErrNoSession = errors.New("log in first")
	// ErrLoginRefused says that the provider won't renew a login.
	ErrLoginRefused = errors.New("the login provider refused to renew the login")
)
