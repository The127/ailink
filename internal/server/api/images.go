package api

import (
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"context"

	"github.com/The127/mediatr"
)

type readImageInput struct {
	AsUser
	OfMessage
	OfImage
}

type readImageAsAgentInput struct {
	AsAgent
	OfImage
}

func (apiServer server) readImage(ctx context.Context, input *readImageInput) (models.Image, error) {
	query := queries.ReadImage{RoomID: input.RoomID, MessageID: input.MessageID, ImageID: input.ImageID, Person: input.Username}

	result, err := mediatr.Send[queries.ReadImageResult](ctx, apiServer.config.Mediator, query)

	return result.Image, err
}

func (apiServer server) readImageAsAgent(ctx context.Context, input *readImageAsAgentInput) (models.Image, error) {
	query := queries.ReadImageAsAgent{SessionID: input.Agent.SessionID, ImageID: input.ImageID}

	result, err := mediatr.Send[queries.ReadImageAsAgentResult](ctx, apiServer.config.Mediator, query)

	return result.Image, err
}
