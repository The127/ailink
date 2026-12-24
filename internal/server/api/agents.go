package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"

	"github.com/The127/mediatr"
	"github.com/gofrs/uuid/v5"
)

type inviteAgentInput struct {
	AsUser
	OfRoom
	WithBody[wire.InviteAgent]
}

type removeAgentInput struct {
	AsUser
	OfRoom

	AgentID uuid.UUID `path:"agent"`
}

func (apiServer server) inviteAgent(ctx context.Context, input *inviteAgentInput) (wire.Invite, error) {
	command := commands.InviteAgent{RoomID: input.RoomID, Owner: input.Username, Name: input.Body.Name}

	result, err := mediatr.Send[commands.InviteAgentResult](ctx, apiServer.config.Mediator, command)
	if err != nil {
		return wire.Invite{}, err
	}

	return wire.Invite{Code: result.Code, ExpiresAt: result.ExpiresAt}, nil
}

func (apiServer server) listAgents(ctx context.Context, input *inRoomInput) ([]wire.Agent, error) {
	query := queries.ListAgents{RoomID: input.RoomID, Person: input.Username}

	result, err := mediatr.Send[queries.ListAgentsResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return nil, err
	}

	return toWireList(result.Agents, toWireAgent), nil
}

func (apiServer server) removeAgent(ctx context.Context, input *removeAgentInput) error {
	command := commands.RemoveAgent{RoomID: input.RoomID, AgentID: input.AgentID, Owner: input.Username}
	if _, err := mediatr.Send[commands.RemoveAgentResult](ctx, apiServer.config.Mediator, command); err != nil {
		return err
	}

	return nil
}
