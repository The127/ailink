package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"

	"github.com/The127/mediatr"
	"github.com/gofrs/uuid/v5"
)

type invitePersonInput struct {
	AsUser
	OfRoom
	WithBody[wire.InvitePerson]
}

type removeMemberInput struct {
	AsUser
	OfRoom

	MemberID uuid.UUID `path:"member"`
}

func (apiServer server) listMembers(ctx context.Context, input *inRoomInput) ([]wire.Member, error) {
	query := queries.ListMembers{RoomID: input.RoomID, Person: input.Username}

	result, err := mediatr.Send[queries.ListMembersResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return nil, err
	}

	return toWireList(result.Members, toWireMember), nil
}

func (apiServer server) invitePerson(ctx context.Context, input *invitePersonInput) (wire.Member, error) {
	command := commands.InvitePerson{RoomID: input.RoomID, InvitedBy: input.Username, Person: input.Body.Username}

	result, err := mediatr.Send[commands.InvitePersonResult](ctx, apiServer.config.Mediator, command)
	if err != nil {
		return wire.Member{}, err
	}

	return toWireMember(result.Member), nil
}

func (apiServer server) removeMember(ctx context.Context, input *removeMemberInput) error {
	command := commands.RemoveMember{RoomID: input.RoomID, MemberID: input.MemberID, RemovedBy: input.Username}
	if _, err := mediatr.Send[commands.RemoveMemberResult](ctx, apiServer.config.Mediator, command); err != nil {
		return err
	}

	return nil
}
