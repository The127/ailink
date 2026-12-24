package models

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-random"
	"github.com/The127/golinq/linq"
)

// InviteLifetime is how long an invite code works.
const InviteLifetime = 10 * time.Minute

// codeLetters leaves out letters and digits that look alike.
const codeLetters = "ABCDEFGHJKMNPQRSTVWXYZ23456789"

// Invite lets one AI session into one room, once.
type Invite struct {
	ID        uuid.UUID
	CodeHash  string
	RoomID    uuid.UUID
	Room      linq.ManyToOne[Room]
	Owner     string
	AgentName string
	// MemberID is the owner's place in the room, like in Agent. When they leave,
	// their invites are deleted.
	MemberID uuid.UUID
	Member   linq.ManyToOne[RoomMember]
	// ExpiresAt is in Unix seconds.
	ExpiresAt int64
	Used      bool
	// ImportSummary is the owner's choice that the AI posts a summary of its current
	// task when it joins.
	ImportSummary bool
	Version       int
}

// NewCode returns a random code like "ABCD-EFGH".
func NewCode(random random.Service) string {
	code := make([]byte, 0, 8)
	for range 8 {
		code = append(code, codeLetters[random.IntN(len(codeLetters))])
	}

	return string(code[:4]) + "-" + string(code[4:])
}

// HashCode hashes a code however someone typed it.
func HashCode(code string) string {
	return HashSecret(strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(code)))
}

// HashSecret is what gets stored, so that a copy of the database lets nobody in.
func HashSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}
