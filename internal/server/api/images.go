package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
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

// ownImageInput is the input of a route for an image of the caller. It has no room,
// because the caller may have left it.
type ownImageInput struct {
	AsUser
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

func (apiServer server) listOwnImages(ctx context.Context, input *AsUser) (wire.OwnImages, error) {
	result, err := mediatr.Send[queries.ListOwnImagesResult](ctx, apiServer.config.Mediator, queries.ListOwnImages{Person: input.Username})
	if err != nil {
		return wire.OwnImages{}, err
	}

	return wire.OwnImages{
		UsedBytes: result.UsedBytes, SpaceBytes: result.SpaceBytes, Images: toWireList(result.Images, toWireOwnImage), HasMore: result.HasMore,
	}, nil
}

func (apiServer server) readOwnImage(ctx context.Context, input *ownImageInput) (models.Image, error) {
	query := queries.ReadOwnImage{ImageID: input.ImageID, Person: input.Username}

	result, err := mediatr.Send[queries.ReadOwnImageResult](ctx, apiServer.config.Mediator, query)

	return result.Image, err
}

func (apiServer server) deleteOwnImage(ctx context.Context, input *ownImageInput) error {
	command := commands.DeleteOwnImage{ImageID: input.ImageID, Person: input.Username}
	if _, err := mediatr.Send[commands.DeleteOwnImageResult](ctx, apiServer.config.Mediator, command); err != nil {
		return err
	}

	return nil
}
