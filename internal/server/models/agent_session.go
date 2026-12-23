package models

import "github.com/gofrs/uuid/v5"

// AgentSession is one run of an AI's program that joined a room. An AI has one
// at a time, and Agent.SessionID says which. When a new one takes its place, the
// old one is deleted, so whatever it still tries finds nothing.
type AgentSession struct {
	ID uuid.UUID
	// TokenHash belongs to the token that the session proves itself with.
	TokenHash string
	// LastReadPosition is how far the session has read the thread.
	LastReadPosition int
	Version          int
}
