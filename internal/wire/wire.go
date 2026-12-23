// Package wire is what goes over HTTP between the server and its clients.
package wire

import (
	"time"

	"github.com/gofrs/uuid/v5"
)

// Room is one thread about one problem.
type Room struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	OpenedBy string    `json:"openedBy"`
	OpenedAt time.Time `json:"openedAt"`
	// ClosedBy and ClosedAt are only set while the room is closed.
	ClosedBy *string    `json:"closedBy,omitempty"`
	ClosedAt *time.Time `json:"closedAt,omitempty"`
}

// Message is one entry in a room's thread.
type Message struct {
	ID     uuid.UUID `json:"id"`
	Author string    `json:"author"`
	Text   string    `json:"text"`
	SentAt time.Time `json:"sentAt"`
	// Mentions names the people and AIs that Text addresses, like "sam" or "karo/api".
	Mentions []string `json:"mentions,omitempty"`
	// Event is "joined" or "left" on what the server writes when Author joins or
	// leaves the room. Such an entry has no Text.
	Event string `json:"event,omitempty" enum:"joined,left"`
	// Approval is set on the message by which an owner approves a question.
	Approval *Approval `json:"approval,omitempty"`
}

// Approval lets one AI's question through to another AI.
type Approval struct {
	MessageID uuid.UUID `json:"messageId"`
	Agent     string    `json:"agent"`
	// Question is only filled for the AI that may now answer it.
	Question *Question `json:"question,omitempty"`
}

// Question is what another AI asked.
type Question struct {
	From string `json:"from"`
	Text string `json:"text"`
}

// OpenQuestion is what another AI asked one of the caller's AIs, which doesn't
// get it before the caller approves it.
type OpenQuestion struct {
	RoomID    uuid.UUID `json:"roomId"`
	MessageID uuid.UUID `json:"messageId"`
	// Agent is the name of the AI that was asked, without its owner.
	Agent   string    `json:"agent"`
	From    string    `json:"from"`
	Text    string    `json:"text"`
	AskedAt time.Time `json:"askedAt"`
}

// Agent is an AI in a room.
type Agent struct {
	ID        uuid.UUID `json:"id"`
	Owner     string    `json:"owner"`
	Name      string    `json:"name"`
	Connected bool      `json:"connected"`
}

// Invite is a code for one AI session.
type Invite struct {
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// Joined is what a session gets for its invite code.
type Joined struct {
	Token string `json:"token"`
	// Name is how others mention the AI, like "karo/api".
	Name   string    `json:"name"`
	Owner  string    `json:"owner"`
	Room   Room      `json:"room"`
	Recent []Message `json:"recent"`
}

// Config tells the browser where and how to log in.
type Config struct {
	ClientID string `json:"clientId"`
	Issuer   string `json:"issuer"`
	Scopes   string `json:"scopes"`
}

// Me is the user who is logged in.
type Me struct {
	Username string `json:"username"`
}

// VersionHeader holds the version of the program that sends a request for an AI.
const VersionHeader = "Ailink-Version"

// Version is the version of the server.
type Version struct {
	Version string `json:"version"`
}
