package api

import (
	"ailink/internal/server/models"
	"context"

	"github.com/gofrs/uuid/v5"
)

// noInput is the input of a route that takes nothing.
type noInput struct{}

// callerInput is an input that says who calls. Huma has Resolve for this, but it
// leaves out the one of an embedded struct when the input has a Resolve too. The
// caller would be empty then.
type callerInput interface {
	readCaller(ctx context.Context) error
}

// These inputs are embedded in others. Huma leaves out an embedded struct
// without a capital letter, and its fields would stay empty.

// AsUser is part of the input of a route that has to know who is logged in.
type AsUser struct {
	Username string
}

// readCaller takes the user that authenticateUser let through, and nothing that
// the request says.
func (user *AsUser) readCaller(ctx context.Context) error {
	username, found := ctx.Value(usernameKey{}).(string)
	if !found {
		return errNoUser
	}

	user.Username = username

	return nil
}

// AsAgent is part of the input of a route that an AI calls.
type AsAgent struct {
	Agent models.Agent
}

// readCaller takes the AI that authenticateAgent let through.
func (caller *AsAgent) readCaller(ctx context.Context) error {
	agent, found := ctx.Value(agentKey{}).(models.Agent)
	if !found {
		return errNoAgent
	}

	caller.Agent = agent

	return nil
}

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

// OfImage is part of the input of a route for one image.
type OfImage struct {
	ImageID uuid.UUID `path:"image"`
}

// OfAgent is the input of a route for one AI in a room.
type OfAgent struct {
	OfRoom

	AgentID uuid.UUID `path:"agent"`
}

// AfterMessage is uuid.Nil if the caller left it out.
type AfterMessage struct {
	After uuid.UUID `query:"after" doc:"The ID of the last message you have. Leave it out to read from the start."`
}
