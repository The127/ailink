package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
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

type checkUsernameInput struct {
	AsUser

	Checked string `query:"username" required:"true" pattern:"^[a-zA-Z0-9_.-]+$" patternDescription:"letters, digits, dots, hyphens and underscores"`
}

type removeMemberInput struct {
	AsUser
	OfRoom

	MemberID uuid.UUID `path:"member"`
}

type handOverRoomInput struct {
	AsUser
	OfRoom
	WithBody[wire.HandOverRoom]
}

func (apiServer server) listMembers(ctx context.Context, input *inRoomInput) ([]wire.Member, error) {
	query := queries.ListMembers{RoomID: input.RoomID, Person: input.Username}

	result, err := mediatr.Send[queries.ListMembersResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return nil, err
	}

	return toWireList(result.Members, func(member models.RoomMember) wire.Member {
		wireMember := toWireMember(member)
		wireMember.Away = member.Manages && result.ManagerAway

		return wireMember
	}), nil
}

func (apiServer server) suggestPeople(ctx context.Context, input *inRoomInput) ([]wire.SuggestedPerson, error) {
	query := queries.SuggestPeople{RoomID: input.RoomID, Person: input.Username}

	result, err := mediatr.Send[queries.SuggestPeopleResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return nil, err
	}

	return toWireList(result.People, func(username string) wire.SuggestedPerson {
		return wire.SuggestedPerson{Username: username}
	}), nil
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

func (apiServer server) handOverRoom(ctx context.Context, input *handOverRoomInput) error {
	command := commands.HandOverRoom{RoomID: input.RoomID, MemberID: input.Body.MemberID, HandedOverBy: input.Username}
	if _, err := mediatr.Send[commands.HandOverRoomResult](ctx, apiServer.config.Mediator, command); err != nil {
		return err
	}

	return nil
}

func (apiServer server) takeOverRoom(ctx context.Context, input *inRoomInput) error {
	command := commands.TakeOverRoom{RoomID: input.RoomID, Person: input.Username}
	if _, err := mediatr.Send[commands.TakeOverRoomResult](ctx, apiServer.config.Mediator, command); err != nil {
		return err
	}

	return nil
}

func (apiServer server) checkUsername(ctx context.Context, input *checkUsernameInput) (wire.UsernameCheck, error) {
	result, err := mediatr.Send[queries.CheckUsernameResult](ctx, apiServer.config.Mediator, queries.CheckUsername{Username: input.Checked})
	if err != nil {
		return wire.UsernameCheck{}, err
	}

	return wire.UsernameCheck{HasUsedAilink: result.HasUsedAilink}, nil
}
