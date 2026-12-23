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

type closeRoomInput struct {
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

func (apiServer server) closeRoom(ctx context.Context, input *closeRoomInput) (wire.Room, error) {
	command := commands.CloseRoom{RoomID: input.RoomID, ClosedBy: input.Username}

	result, err := mediatr.Send[commands.CloseRoomResult](ctx, apiServer.config.Mediator, command)
	if err != nil {
		return wire.Room{}, err
	}

	return toWireRoom(result.Room), nil
}

func (apiServer server) reopenRoom(ctx context.Context, input *OfRoom) (wire.Room, error) {
	result, err := mediatr.Send[commands.ReopenRoomResult](ctx, apiServer.config.Mediator, commands.ReopenRoom{RoomID: input.RoomID})
	if err != nil {
		return wire.Room{}, err
	}

	return toWireRoom(result.Room), nil
}
