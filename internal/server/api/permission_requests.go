package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"

	"github.com/The127/mediatr"
	"github.com/gofrs/uuid/v5"
)

// OfPermissionRequest is the input of a route for one permission request.
type OfPermissionRequest struct {
	RequestID uuid.UUID `path:"request"`
}

type askPermissionInput struct {
	AsAgent
	WithBody[wire.AskPermission]
}

type waitPermissionVerdictInput struct {
	AsAgent
	OfPermissionRequest
}

type answerPermissionRequestInput struct {
	AsUser
	OfPermissionRequest
	WithBody[wire.AnswerPermissionRequest]
}

func (apiServer server) listPermissionRequests(ctx context.Context, input *AsUser) ([]wire.PermissionRequest, error) {
	query := queries.ListPermissionRequests{Owner: input.Username}

	result, err := mediatr.Send[queries.ListPermissionRequestsResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return nil, err
	}

	return toWireList(result.Requests, toWirePermissionRequest), nil
}

func (apiServer server) answerPermissionRequest(ctx context.Context, input *answerPermissionRequestInput) error {
	command := commands.AnswerPermissionRequest{RequestID: input.RequestID, Owner: input.Username, Allow: input.Body.Verdict == wire.Allow}
	if _, err := mediatr.Send[commands.AnswerPermissionRequestResult](ctx, apiServer.config.Mediator, command); err != nil {
		return err
	}

	return nil
}

func (apiServer server) askPermission(ctx context.Context, input *askPermissionInput) (wire.AskedPermission, error) {
	command := commands.AskPermission{
		SessionID: input.Agent.SessionID, Tool: input.Body.Tool, Description: input.Body.Description,
		Arguments: input.Body.Arguments, ArgumentsComplete: input.Body.ArgumentsComplete,
	}

	result, err := mediatr.Send[commands.AskPermissionResult](ctx, apiServer.config.Mediator, command)
	if err != nil {
		return wire.AskedPermission{}, err
	}

	return wire.AskedPermission{ID: result.RequestID}, nil
}

func (apiServer server) waitPermissionVerdict(ctx context.Context, input *waitPermissionVerdictInput) (wire.PermissionVerdict, error) {
	// Asking for the verdict says that the session still waits for it.
	command := commands.KeepPermissionRequestOpen{SessionID: input.Agent.SessionID, RequestID: input.RequestID}
	if _, err := mediatr.Send[commands.KeepPermissionRequestOpenResult](ctx, apiServer.config.Mediator, command); err != nil {
		return wire.PermissionVerdict{}, err
	}

	query := queries.WaitPermissionVerdict{SessionID: input.Agent.SessionID, RoomID: input.Agent.RoomID, RequestID: input.RequestID}

	result, err := longPoll[queries.WaitPermissionVerdictResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return wire.PermissionVerdict{}, err
	}

	return wire.PermissionVerdict{Verdict: result.Verdict}, nil
}
