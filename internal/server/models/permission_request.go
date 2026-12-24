package models

import (
	"fmt"
	"strings"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

const (
	// permissionRequestLimit is how long the owner can answer in the browser. The
	// program doesn't learn of an answer in the terminal, so a request has to end by itself.
	permissionRequestLimit = 10 * time.Minute
	// permissionRequestSilence is how long after the session last asked for the
	// verdict the request still counts. It is a little longer than a long poll.
	permissionRequestSilence = 40 * time.Second
)

// These are the verdicts of an owner. A request without one has an empty verdict.
const (
	Allow = "allow"
	Deny  = "deny"
)

// PermissionRequest is a tool call that a session wants to make and that waits
// for the AI's owner. The owner can also answer it in the terminal.
//
// It belongs to the session and not to the AI, so a new session never gets the
// verdict of an old one. There is no foreign key to the session, because a
// session is deleted when it is replaced. A request whose session speaks for no
// AI counts as closed.
type PermissionRequest struct {
	ID        uuid.UUID
	SessionID uuid.UUID
	Tool      string
	// Description is what the AI says about the call.
	Description string
	// Arguments can hold secrets, so they are only here while the request is open.
	Arguments string
	// ArgumentsComplete says that nothing was left out of Arguments.
	ArgumentsComplete bool
	Verdict           string
	// AskedAt and LastHeardAt, when the session last asked for the verdict, are in Unix seconds.
	AskedAt     int64
	LastHeardAt int64
	Version     int
}

// OwnedPermissionRequest is an open request with the AI whose session asks.
type OwnedPermissionRequest struct {
	Request   PermissionRequest
	RoomID    uuid.UUID
	AgentName string
}

// PermissionRequestOpenAt matches the requests that can still get a verdict at
// now, or whose session can still fetch it.
func PermissionRequestOpenAt(now time.Time) linq.Predicate[PermissionRequest] {
	askedAfter, heardAfter := PermissionRequestLimits(now)

	return linq.NewPredicate(func(request PermissionRequest) bool {
		return request.AskedAt > askedAfter && request.LastHeardAt > heardAfter
	})
}

// PermissionRequestLimits are the last AskedAt and LastHeardAt with which a
// request is closed at now.
func PermissionRequestLimits(now time.Time) (askedAfter, heardAfter int64) {
	return now.Add(-permissionRequestLimit).Unix(), now.Add(-permissionRequestSilence).Unix()
}

// Answer stores the owner's verdict and takes out what the request was about. A
// call that the owner doesn't see all of can only be denied.
func (request *PermissionRequest) Answer(allow bool) error {
	if request.Verdict != "" {
		return ErrAnswered
	}

	if allow && !request.ArgumentsComplete {
		return ErrNotAllShown
	}

	request.Verdict = Deny
	if allow {
		request.Verdict = Allow
	}

	request.Tool, request.Description, request.Arguments = "", "", ""

	return nil
}

// WithHiddenShown writes characters that a browser wouldn't show, or that change
// how the ones around them show, as their number, like "<U+202E>".
func WithHiddenShown(text string) string {
	var shown strings.Builder

	for _, character := range text {
		if isHidden(character) {
			_, _ = fmt.Fprintf(&shown, "<U+%04X>", character)
		} else {
			_, _ = shown.WriteRune(character)
		}
	}

	return shown.String()
}

// WithHiddenShownInLines does the same, but keeps line breaks.
func WithHiddenShownInLines(text string) string {
	lines := strings.Split(text, "\n")
	for index, line := range lines {
		lines[index] = WithHiddenShown(line)
	}

	return strings.Join(lines, "\n")
}
