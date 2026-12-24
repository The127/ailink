package wire

import (
	"time"

	"github.com/gofrs/uuid/v5"
)

// What an owner can answer when their AI wants to use a tool. The words are the
// ones of Claude Code.
const (
	Allow = "allow"
	Deny  = "deny"
)

// AskPermission asks the AI's owner whether its session may use a tool.
type AskPermission struct {
	Tool string `json:"tool" minLength:"1"`
	// Description is what the AI says about the call. It can be wrong.
	Description string `json:"description"`
	// Arguments is what the tool gets.
	Arguments string `json:"arguments"`
	// ArgumentsComplete says that nothing was left out of Arguments. Without that
	// the owner can only deny.
	ArgumentsComplete bool `json:"argumentsComplete"`
}

// AskedPermission names the request, to ask for the verdict.
type AskedPermission struct {
	ID uuid.UUID `json:"id"`
}

// PermissionVerdict is what the owner answered. It is empty while they haven't.
type PermissionVerdict struct {
	Verdict string `json:"verdict,omitempty" enum:"allow,deny"`
}

// AnswerPermissionRequest allows or denies one call of the caller's AI.
type AnswerPermissionRequest struct {
	Verdict string `json:"verdict" enum:"allow,deny"`
}

// PermissionRequest is what one of the caller's AIs wants to do.
type PermissionRequest struct {
	ID     uuid.UUID `json:"id"`
	RoomID uuid.UUID `json:"roomId"`
	// Agent is the AI's name without its owner.
	Agent string `json:"agent"`
	Tool  string `json:"tool"`
	// Description is what the AI says about the call. It can be wrong.
	Description string `json:"description"`
	Arguments   string `json:"arguments"`
	// ArgumentsComplete is false if something was left out of Arguments. Then the
	// caller can only deny.
	ArgumentsComplete bool      `json:"argumentsComplete"`
	AskedAt           time.Time `json:"askedAt"`
}
