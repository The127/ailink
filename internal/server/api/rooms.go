package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"
	"strings"
	"unicode/utf8"

	"github.com/The127/mediatr"
)

const maxRoomNameRunes = 120

func (apiServer server) listRooms(ctx context.Context, _ *noInput) ([]wire.Room, error) {
	result, err := mediatr.Send[queries.ListRoomsResult](ctx, apiServer.config.Mediator, queries.ListRooms{})
	if err != nil {
		return nil, err
	}

	return toWireList(result.Rooms, toWireRoom), nil
}

func (apiServer server) openRoom(ctx context.Context, input *WithBody[wire.OpenRoom]) (wire.Room, error) {
	username, err := usernameFrom(ctx)
	if err != nil {
		return wire.Room{}, err
	}

	name := strings.TrimSpace(input.Body.Name)
	if name == "" || utf8.RuneCountInString(name) > maxRoomNameRunes {
		return wire.Room{}, badRequest("give the room a name of up to 120 characters")
	}

	command := commands.OpenRoom{Name: name, OpenedBy: username}

	result, err := mediatr.Send[commands.OpenRoomResult](ctx, apiServer.config.Mediator, command)
	if err != nil {
		return wire.Room{}, err
	}

	return toWireRoom(result.Room), nil
}

func (apiServer server) closeRoom(ctx context.Context, input *OfRoom) (wire.Room, error) {
	username, err := usernameFrom(ctx)
	if err != nil {
		return wire.Room{}, err
	}

	command := commands.CloseRoom{RoomID: input.RoomID, ClosedBy: username}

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
