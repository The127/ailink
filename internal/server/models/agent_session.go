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
	// LastReadAt is when LastReadPosition last moved, in Unix seconds. It is 0
	// for a session that has read nothing yet.
	LastReadAt int64
	// AnsweredPosition is what LastReadPosition was when the AI last wrote in the
	// room, or when the session joined. What the session got after it still waits
	// for an answer.
	AnsweredPosition int
	// Ended says that the owner was away for too long and came back. The token
	// stays useless then, because the AI has to be invited again.
	Ended   bool
	Version int
}
