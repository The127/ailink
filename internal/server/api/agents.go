package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"
	"regexp"

	"github.com/The127/mediatr"
	"github.com/gofrs/uuid/v5"
)

var agentNamePattern = regexp.MustCompile(`^[a-z0-9-]{1,20}$`)

type inviteAgentInput struct {
	OfRoom
	WithBody[wire.InviteAgent]
}

type removeAgentInput struct {
	OfRoom

	AgentID uuid.UUID `path:"agent"`
}

func (apiServer server) inviteAgent(ctx context.Context, input *inviteAgentInput) (wire.Invite, error) {
	username, err := usernameFrom(ctx)
	if err != nil {
		return wire.Invite{}, err
	}

	if !agentNamePattern.MatchString(input.Body.Name) {
		return wire.Invite{}, badRequest("name it with up to 20 small letters, digits and hyphens")
	}

	command := commands.InviteAgent{RoomID: input.RoomID, Owner: username, Name: input.Body.Name}

	result, err := mediatr.Send[commands.InviteAgentResult](ctx, apiServer.config.Mediator, command)
	if err != nil {
		return wire.Invite{}, err
	}

	return wire.Invite{Code: result.Code, ExpiresAt: result.ExpiresAt}, nil
}

func (apiServer server) listAgents(ctx context.Context, input *OfRoom) ([]wire.Agent, error) {
	query := queries.ListAgents{RoomID: input.RoomID}

	result, err := mediatr.Send[queries.ListAgentsResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return nil, err
	}

	return toWireList(result.Agents, toWireAgent), nil
}

func (apiServer server) removeAgent(ctx context.Context, input *removeAgentInput) (done, error) {
	username, err := usernameFrom(ctx)
	if err != nil {
		return done{}, err
	}

	command := commands.RemoveAgent{RoomID: input.RoomID, AgentID: input.AgentID, Owner: username}
	if _, err := mediatr.Send[commands.RemoveAgentResult](ctx, apiServer.config.Mediator, command); err != nil {
		return done{}, err
	}

	return done{}, nil
}
