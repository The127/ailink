package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"
	"strings"

	"github.com/The127/mediatr"
)

type openRoomInput struct {
	AsUser
	WithBody[wire.OpenRoom]
}

type renameRoomInput struct {
	AsUser
	OfRoom
	WithBody[wire.RenameRoom]
}

// inRoomInput is the input of a route that needs nothing but the room and who asks.
type inRoomInput struct {
	AsUser
	OfRoom
}

func (apiServer server) listRooms(ctx context.Context, input *AsUser) ([]wire.Room, error) {
	result, err := mediatr.Send[queries.ListRoomsResult](ctx, apiServer.config.Mediator, queries.ListRooms{Person: input.Username})
	if err != nil {
		return nil, err
	}

	return toWireList(result.Rooms, toWireRoomForPerson), nil
}

func (apiServer server) openRoom(ctx context.Context, input *openRoomInput) (wire.Room, error) {
	command := commands.OpenRoom{Name: strings.TrimSpace(input.Body.Name), OpenedBy: input.Username}

	result, err := mediatr.Send[commands.OpenRoomResult](ctx, apiServer.config.Mediator, command)
	if err != nil {
		return wire.Room{}, err
	}

	return toWireRoom(result.Room), nil
}

func (apiServer server) renameRoom(ctx context.Context, input *renameRoomInput) (wire.Room, error) {
	command := commands.RenameRoom{
		RoomID: input.RoomID, SeenName: input.Body.SeenName, NewName: strings.TrimSpace(input.Body.Name), RenamedBy: input.Username,
	}

	result, err := mediatr.Send[commands.RenameRoomResult](ctx, apiServer.config.Mediator, command)
	if err != nil {
		return wire.Room{}, err
	}

	return toWireRoom(result.Room), nil
}

func (apiServer server) closeRoom(ctx context.Context, input *inRoomInput) (wire.Room, error) {
	command := commands.CloseRoom{RoomID: input.RoomID, ClosedBy: input.Username}

	result, err := mediatr.Send[commands.CloseRoomResult](ctx, apiServer.config.Mediator, command)
	if err != nil {
		return wire.Room{}, err
	}

	return toWireRoom(result.Room), nil
}

func (apiServer server) reopenRoom(ctx context.Context, input *inRoomInput) (wire.Room, error) {
	result, err := mediatr.Send[commands.ReopenRoomResult](ctx, apiServer.config.Mediator, commands.ReopenRoom{RoomID: input.RoomID, ReopenedBy: input.Username})
	if err != nil {
		return wire.Room{}, err
	}

	return toWireRoom(result.Room), nil
}

func (apiServer server) deleteRoom(ctx context.Context, input *inRoomInput) error {
	command := commands.DeleteRoom{RoomID: input.RoomID, DeletedBy: input.Username}
	if _, err := mediatr.Send[commands.DeleteRoomResult](ctx, apiServer.config.Mediator, command); err != nil {
		return err
	}

	return nil
}
