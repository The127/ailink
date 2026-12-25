package wire

import (
	"encoding/json"

	"github.com/gofrs/uuid/v5"
)

// OpenRoom asks for a new room.
type OpenRoom struct {
	Name string `json:"name" maxLength:"120" pattern:"\\S" patternDescription:"more than spaces"`
}

// RenameRoom gives a room another name.
type RenameRoom struct {
	Name string `json:"name" maxLength:"120" pattern:"\\S" patternDescription:"more than spaces"`
	// SeenName is the name of the room that the caller saw. If the room has another
	// one by now, it keeps that.
	SeenName string `json:"seenName"`
}

// SearchMessages looks for a text in the caller's rooms. It is a body and no part of
// the address, because servers on the way write addresses to their logs.
type SearchMessages struct {
	Text string `json:"text" minLength:"3" maxLength:"200" pattern:"\\S" patternDescription:"more than spaces"`
}

// InvitePerson lets someone into a room. They don't have to have logged in before.
type InvitePerson struct {
	Username string `json:"username" pattern:"^[a-zA-Z0-9_.-]+$" patternDescription:"letters, digits, dots, hyphens and underscores"`
}

// HandOverRoom lets another member manage the room instead of the caller.
type HandOverRoom struct {
	// MemberID is the ID of a Member.
	MemberID uuid.UUID `json:"memberId"`
}

// PostMessage says something in a room.
type PostMessage struct {
	Text string `json:"text" maxLength:"65536" pattern:"\\S" patternDescription:"more than spaces"`
	// ReplyTo is the ID of a message in the same room that this one answers.
	ReplyTo *uuid.UUID `json:"replyTo,omitempty"`
}

// PostAsPerson says something in a room as a person.
type PostAsPerson struct {
	PostMessage

	// Images are up to 4 images that go with the text.
	Images []NewImage `json:"images,omitempty"`
}

// NewImage is an image to post with a message.
type NewImage struct {
	// Content is a PNG, JPEG, GIF or WebP file of up to 5 MB. The server finds out
	// which of them it is.
	Content []byte `json:"content"`
	// Description says what the image shows, for those who can't see it. It has up to
	// 500 characters.
	Description string `json:"description,omitempty"`
}

// PostPrivateMessage says something in the chat that only an AI and its owner see.
type PostPrivateMessage struct {
	Text string `json:"text" pattern:"\\S" patternDescription:"more than spaces"`
}

// PostAsAgent says something in a room as an AI.
type PostAsAgent struct {
	PostMessage

	// Choices are 2 to 6 short answers, of which the AI's owner can click one.
	Choices []string `json:"choices,omitempty"`
	// Images are up to 4 images that go with the text. Each needs a description.
	Images []NewImage `json:"images,omitempty"`
}

// AnswerQuestion picks one of the choices that the caller's AI offers.
type AnswerQuestion struct {
	Choice string `json:"choice"`
}

// InviteAgent asks for a code that lets the caller's AI into a room.
type InviteAgent struct {
	Name string `json:"name" pattern:"^[a-z0-9-]{1,20}$" patternDescription:"up to 20 small letters, digits and hyphens"`
	// ImportSummary asks the AI to post a summary of its current task when it joins.
	// It does nothing for an AI that is in the room already.
	ImportSummary bool `json:"importSummary,omitempty"`
}

// ApproveQuestion lets a question through to the caller's AI.
type ApproveQuestion struct {
	// Agent is the AI's name without its owner, like "api".
	Agent string `json:"agent"`
}

// IgnoreQuestion names the caller's AI that a message asks, to stop showing the
// question as waiting.
type IgnoreQuestion struct {
	Agent string `json:"agent"`
}

// SaveSettings changes what the caller chose for their AIs in every room. What is
// left out stays as it is.
type SaveSettings struct {
	OtherPeople           *string `json:"otherPeople,omitempty" enum:"ask-first,answer-everyone"`
	AutoModeWarningHidden *bool   `json:"autoModeWarningHidden,omitempty"`
	OwnAgentsTalk         *bool   `json:"ownAgentsTalk,omitempty"`
	OwnAgentsTalkLimit    *int    `json:"ownAgentsTalkLimit,omitempty" minimum:"1" maximum:"100"`
}

// SaveRoomSettings changes what the caller chose for their AIs in one room. What is
// left out stays as it is, and null makes the caller's Settings count there again.
type SaveRoomSettings struct {
	OtherPeople   RoomChoice[string] `json:"otherPeople,omitzero" enum:"ask-first,answer-everyone"`
	OwnAgentsTalk RoomChoice[bool]   `json:"ownAgentsTalk,omitzero"`
}

// RoomChoice is a field of SaveRoomSettings. It tells apart a field that is left out
// from one that is null, which a pointer can't.
type RoomChoice[Value any] struct {
	Sent bool
	// Value is nil if the field is null.
	Value *Value
}

// UnmarshalJSON is only called for a field that isn't left out.
func (choice *RoomChoice[Value]) UnmarshalJSON(data []byte) error {
	choice.Sent = true

	return json.Unmarshal(data, &choice.Value)
}

// JoinRoom trades an invite code for a place in the room.
type JoinRoom struct {
	Code string `json:"code"`
}
