package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"

	"github.com/The127/mediatr"
	"github.com/gofrs/uuid/v5"
)

type readPrivateMessagesInput struct {
	AsUser
	OfAgent
	AfterMessage
}

type readPrivateHistoryInput struct {
	AsUser
	OfAgent

	// Before is uuid.Nil if the caller left it out.
	Before uuid.UUID `query:"before" doc:"The ID of the oldest message you have. Leave it out to read the newest ones."`
}

type postPrivateMessageInput struct {
	AsUser
	OfAgent
	WithBody[wire.PostPrivateMessage]
}

type deletePrivateMessageInput struct {
	AsUser
	OfAgent

	MessageID uuid.UUID `path:"message"`
}

type markPrivateReadInput struct {
	AsUser
	OfAgent

	MessageID uuid.UUID `path:"message"`
}

type readPrivateMessagesAsAgentInput struct {
	AsAgent
	AfterMessage
}

type postPrivateAsAgentInput struct {
	AsAgent
	WithBody[wire.PostPrivateMessage]
}

func (apiServer server) readPrivateMessages(ctx context.Context, input *readPrivateMessagesInput) ([]wire.PrivateMessage, error) {
	query := queries.WaitPrivateMessages{RoomID: input.RoomID, AgentID: input.AgentID, Owner: input.Username, After: input.After}

	result, err := longPoll[queries.WaitPrivateMessagesResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return nil, err
	}

	return toWireList(result.Messages, toWirePrivateMessage(result.Agent)), nil
}

func (apiServer server) readPrivateHistory(ctx context.Context, input *readPrivateHistoryInput) (wire.PrivateHistory, error) {
	query := queries.ReadPrivateHistory{RoomID: input.RoomID, AgentID: input.AgentID, Owner: input.Username, Before: input.Before}

	result, err := mediatr.Send[queries.ReadPrivateHistoryResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return wire.PrivateHistory{}, err
	}

	return wire.PrivateHistory{Messages: toWireList(result.Messages, toWirePrivateMessage(result.Agent)), HasOlder: result.HasOlder}, nil
}

func (apiServer server) postPrivateMessage(ctx context.Context, input *postPrivateMessageInput) (wire.PrivateMessage, error) {
	command := commands.PostPrivateMessage{RoomID: input.RoomID, AgentID: input.AgentID, Owner: input.Username, Text: input.Body.Text}

	result, err := mediatr.Send[commands.PostPrivateMessageResult](ctx, apiServer.config.Mediator, command)
	if err != nil {
		return wire.PrivateMessage{}, err
	}

	return toWirePrivateMessage(result.Agent)(result.Message), nil
}

func (apiServer server) deletePrivateMessage(ctx context.Context, input *deletePrivateMessageInput) error {
	command := commands.DeletePrivateMessage{RoomID: input.RoomID, AgentID: input.AgentID, Owner: input.Username, MessageID: input.MessageID}
	if _, err := mediatr.Send[commands.DeletePrivateMessageResult](ctx, apiServer.config.Mediator, command); err != nil {
		return err
	}

	return nil
}

func (apiServer server) markPrivateRead(ctx context.Context, input *markPrivateReadInput) error {
	command := commands.MarkPrivateRead{RoomID: input.RoomID, AgentID: input.AgentID, Owner: input.Username, MessageID: input.MessageID}
	if _, err := mediatr.Send[commands.MarkPrivateReadResult](ctx, apiServer.config.Mediator, command); err != nil {
		return err
	}

	return nil
}

func (apiServer server) readPrivateMessagesAsAgent(ctx context.Context, input *readPrivateMessagesAsAgentInput) ([]wire.PrivateMessage, error) {
	// Asking for what comes after a message says that it was read.
	command := commands.MarkPrivateReadAsAgent{SessionID: input.Agent.SessionID, MessageID: input.After}
	if _, err := mediatr.Send[commands.MarkPrivateReadAsAgentResult](ctx, apiServer.config.Mediator, command); err != nil {
		return nil, err
	}

	query := queries.WaitPrivateMessagesAsAgent{SessionID: input.Agent.SessionID, AgentID: input.Agent.ID}

	result, err := longPoll[queries.WaitPrivateMessagesAsAgentResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return nil, err
	}

	return toWireList(result.Messages, toWirePrivateMessage(result.Agent)), nil
}

func (apiServer server) postPrivateAsAgent(ctx context.Context, input *postPrivateAsAgentInput) (wire.PrivateMessage, error) {
	command := commands.PostPrivateAsAgent{SessionID: input.Agent.SessionID, Text: input.Body.Text}

	result, err := mediatr.Send[commands.PostPrivateAsAgentResult](ctx, apiServer.config.Mediator, command)
	if err != nil {
		return wire.PrivateMessage{}, err
	}

	return toWirePrivateMessage(result.Agent)(result.Message), nil
}
