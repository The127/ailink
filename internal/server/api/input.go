package api

import (
	"ailink/internal/wire"
	"strings"

	"github.com/gofrs/uuid/v5"
)

// noInput is the input of a route that takes nothing but the login.
type noInput struct{}

// WithBody is the input of a route whose body is one of the requests in the wire
// package.
type WithBody[Body any] struct {
	Body Body
}

// OfRoom is the input of a route for one room.
type OfRoom struct {
	RoomID uuid.UUID `path:"room"`
}

// OfMessage is the input of a route for one message.
type OfMessage struct {
	OfRoom

	MessageID uuid.UUID `path:"message"`
}

// AfterMessage is uuid.Nil if the caller left it out.
type AfterMessage struct {
	After uuid.UUID `query:"after" doc:"The ID of the last message you have. Leave it out to read from the start."`
}

// readText reads the text of a message to post.
func readText(body wire.PostMessage) (string, error) {
	if strings.TrimSpace(body.Text) == "" {
		return "", badRequest("write something")
	}

	return body.Text, nil
}
