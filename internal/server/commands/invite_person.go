package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// InvitePerson makes someone a member of a room. They don't have to have logged
// in before. The query CheckUsername tells whether they have.
type InvitePerson struct {
	RoomID    uuid.UUID
	InvitedBy string
	Person    string
}

// InvitePersonResult is the member, also if they were one before.
type InvitePersonResult struct {
	Member models.RoomMember
}

// InvitePersonHandler handles InvitePerson.
type InvitePersonHandler struct {
	db          *linq.DB
	clock       clock.Service
	idGenerator uuid.Generator
}

// NewInvitePersonHandler returns the handler.
func NewInvitePersonHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator) *InvitePersonHandler {
	return &InvitePersonHandler{db: db, clock: clock, idGenerator: idGenerator}
}

// Handle stores the member and that they joined, in one transaction, so nobody sees
// a member without the position of their event. The database
// ignores a second member of that name, so of two invites at once only one tells
// the room and is stored as who invited them, and both succeed.
func (handler *InvitePersonHandler) Handle(ctx context.Context, command InvitePerson) (InvitePersonResult, error) {
	id, err := newID(handler.idGenerator, "the member")
	if err != nil {
		return InvitePersonResult{}, err
	}

	member := &models.RoomMember{ID: id, RoomID: command.RoomID, Person: command.Person, InvitedBy: &command.InvitedBy, Version: 1}

	err = inRoomAsMember(ctx, handler.db, command.RoomID, command.InvitedBy, func(ctx context.Context, transaction *linq.DB) error {
		inserted, err := transaction.Source[models.RoomMember]().InsertIgnore(ctx, member,
			func(stored models.RoomMember) any {
				return models.PersonInRoom{RoomID: stored.RoomID, Person: stored.Person}
			})
		if err != nil {
			return fmt.Errorf("storing the member: %w", err)
		}

		if inserted == 0 {
			return nil
		}

		joined, err := insertEvent(ctx, transaction, handler.idGenerator, command.RoomID, command.Person, models.Joined, handler.clock.Now().UTC())
		if err != nil {
			return err
		}

		return storeJoinedPosition(ctx, transaction, member.ID, joined.Position)
	})
	if err != nil {
		return InvitePersonResult{}, err
	}

	return InvitePersonResult{Member: *member}, nil
}

func storeJoinedPosition(ctx context.Context, transaction *linq.DB, memberID uuid.UUID, joinedPosition int) error {
	_, err := transaction.Source[models.RoomMember]().
		Where(func(stored models.RoomMember) bool { return stored.ID == memberID }).
		ExecuteUpdate(ctx, func(models.RoomMember) models.RoomMember { return models.RoomMember{JoinedPosition: joinedPosition} })
	if err != nil {
		return fmt.Errorf("storing when the member joined: %w", err)
	}

	return nil
}
