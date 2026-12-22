// Package wire is what goes over HTTP between the server and its clients.
package wire

import "time"

// Room is one thread about one problem.
type Room struct {
	ID       int       `json:"id"`
	Name     string    `json:"name"`
	OpenedBy string    `json:"openedBy"`
	OpenedAt time.Time `json:"openedAt"`
}

// Message is one entry in a room's thread.
type Message struct {
	ID     int       `json:"id"`
	Author string    `json:"author"`
	Text   string    `json:"text"`
	SentAt time.Time `json:"sentAt"`
}

// Agent is an AI in a room.
type Agent struct {
	ID        int    `json:"id"`
	Owner     string `json:"owner"`
	Name      string `json:"name"`
	Connected bool   `json:"connected"`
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
