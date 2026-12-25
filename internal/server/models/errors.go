package models

import (
	"errors"
	"fmt"
)

var (
	// ErrNoRoom says that there is no room with that ID, or that the person isn't in it.
	ErrNoRoom = errors.New("there is no such room")
	// ErrNoMember says that nobody in the room has that ID, or no longer.
	ErrNoMember = errors.New("there is no such person in the room")
	// ErrNotYourRoom says that someone who doesn't manage the room tried to remove
	// another person, to hand the room over or to delete it.
	ErrNotYourRoom = errors.New("only the person who manages the room can do that")
	// ErrManagerStays says that the person who manages the room can't leave it.
	ErrManagerStays = errors.New("the person who manages the room can't leave it before they hand it over")
	// ErrManagerNotAway says that nobody can take the room over.
	ErrManagerNotAway = errors.New("the person who manages the room hasn't been away for long enough")
	// ErrRenamedMeanwhile says that the room no longer has the name that the person saw.
	ErrRenamedMeanwhile = errors.New("the room has another name by now")
	// ErrBadCode says that an invite code is unknown, used or too old.
	ErrBadCode = errors.New("that code doesn't work, ask for a new one")
	// ErrNoMessage says that there is no message with that ID in the room.
	ErrNoMessage = errors.New("there is no such message in the room")
	// ErrNoImage says that there is no image with that ID, or none that the caller may see.
	ErrNoImage = errors.New("there is no such image")
	// ErrNoImageSpace says that a person can't store more images. What wraps it says how much they can.
	ErrNoImageSpace = errors.New("there is no space for these images")
	// ErrNoAgent says that the AI is not, or no longer, in a room.
	ErrNoAgent = errors.New("there is no such AI in the room")
	// ErrOwnerAway says that the AI lost its access, because its owner stayed away for too long.
	ErrOwnerAway = errors.New("this AI lost its access, because its owner hasn't used ailink in the browser for too long. Its owner can invite it again")
	// ErrNoQuestion says that a message doesn't wait for the approval of the AI's owner.
	ErrNoQuestion = errors.New("that message doesn't wait for your approval")
	// ErrApproved says that the question was approved before.
	ErrApproved = errors.New("that question is already approved")
	// ErrNoChoices says that a message offers nothing to choose from, or no longer.
	ErrNoChoices = errors.New("that message has nothing to choose from")
	// ErrNotOffered says that the message has choices, but not that one.
	ErrNotOffered = errors.New("that isn't one of the choices")
	// ErrNotYourAI says that the AI that asked belongs to someone else.
	ErrNotYourAI = errors.New("only the owner of the AI that asked can choose")
	// ErrAnswered says that someone chose before.
	ErrAnswered = errors.New("that question is already answered")
	// ErrBadOwnAgentsTalkLimit says that a person's AIs can't send each other that many messages.
	ErrBadOwnAgentsTalkLimit = fmt.Errorf("your AIs can send each other from %d to %d messages in a row", SmallestOwnAgentsTalkLimit, LargestOwnAgentsTalkLimit)
	// ErrNoSettingToChange says that a request names no setting that ailink knows.
	ErrNoSettingToChange = errors.New("the request doesn't say which setting to change")
	// ErrNoPermissionRequest says that the caller has no such request, or that it isn't open anymore.
	ErrNoPermissionRequest = errors.New("your AI doesn't wait for that permission here anymore")
	// ErrNotAllShown says that the owner can't allow a call that they don't see all of.
	ErrNotAllShown = errors.New("you don't see all of what your AI wants to do here, so you can only allow it in the terminal")
	// ErrDeleted says that the message was deleted before.
	ErrDeleted = errors.New("that message is already deleted")
	// ErrNotErased says that the message is deleted, but that the write-ahead log of
	// the database still holds its text and images.
	ErrNotErased = errors.New("the room doesn't show the message anymore, but the server's files hold it until the next deletion or restart")
	// ErrPrivateNotErased is the same for a private message.
	ErrPrivateNotErased = errors.New("the private chat doesn't show the message anymore, but the server's files hold it until the next deletion or restart")
	// ErrChatNotErased says that the AI is removed, but that the write-ahead log of
	// the database still holds its private chat or what it wanted to do.
	ErrChatNotErased = errors.New("the AI is gone, but the server's files may hold your private chat and what the AI wanted to do until the next deletion or restart")
	// ErrMemberChatsNotErased is the same for a member who was removed with their
	// AIs. Whoever removed them may not learn whether there was anything.
	ErrMemberChatsNotErased = errors.New("the person is gone, but the server's files may hold what they and their AIs wrote in private until the next deletion or restart")
	// ErrNotYourMessage says that neither the person nor one of their AIs wrote the message.
	ErrNotYourMessage = errors.New("you can only delete your own messages and those of your AIs")
	// ErrNothingWritten says that the server wrote the entry, so there is no text to delete.
	ErrNothingWritten = errors.New("only what someone wrote can be deleted")
)
