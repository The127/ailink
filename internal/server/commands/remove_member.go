package commands

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// RemoveMember takes a person out of a room. If it is their own membership, they leave.
type RemoveMember struct {
	RoomID    uuid.UUID
	MemberID  uuid.UUID
	RemovedBy string
}

// RemoveMemberResult is empty.
type RemoveMemberResult struct{}

// RemoveMemberHandler handles RemoveMember.
type RemoveMemberHandler struct {
	db          *linq.DB
	clock       clock.Service
	idGenerator uuid.Generator
}

// NewRemoveMemberHandler returns the handler.
func NewRemoveMemberHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator) *RemoveMemberHandler {
	return &RemoveMemberHandler{db: db, clock: clock, idGenerator: idGenerator}
}

// Handle removes the member with their AIs and invite codes, and records who
// left, in one save. If an AI joins or a code is made between reading and saving,
// the database refuses to remove the member without it, and this starts over. The
// AI used up a code to join, so that ends.
func (handler *RemoveMemberHandler) Handle(ctx context.Context, command RemoveMember) (RemoveMemberResult, error) {
	remove := func(session *linq.Session) error { return handler.remove(ctx, session, command) }

	err := saveWithRetry(ctx, handler.db, "removing the member", remove)
	for errors.Is(err, linq.ErrForeignKeyViolation) && ctx.Err() == nil {
		err = saveWithRetry(ctx, handler.db, "removing the member", remove)
	}

	if err != nil {
		return RemoveMemberResult{}, err
	}

	return RemoveMemberResult{}, nil
}

func (handler *RemoveMemberHandler) remove(ctx context.Context, session *linq.Session, command RemoveMember) error {
	if _, err := models.ReadMember(ctx, session, command.RoomID, command.RemovedBy); err != nil {
		return err
	}

	member, err := session.Source[models.RoomMember]().
		Where(func(stored models.RoomMember) bool {
			return stored.ID == command.MemberID && stored.RoomID == command.RoomID
		}).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return models.ErrNoMember
	}

	if err != nil {
		return fmt.Errorf("reading the member: %w", err)
	}

	room, err := readRoom(ctx, session, command.RoomID)
	if err != nil {
		return err
	}

	if err := room.RefuseRemoval(member.Person, command.RemovedBy); err != nil {
		return err
	}

	if err := handler.removeAgentsOf(ctx, session, member); err != nil {
		return err
	}

	if err := removeInvitesOf(ctx, session, member); err != nil {
		return err
	}

	if err := session.Remove(member); err != nil {
		return fmt.Errorf("removing the member: %w", err)
	}

	return addEvent(session, handler.idGenerator, member.RoomID, member.Person, models.Left, handler.clock.Now().UTC())
}

func (handler *RemoveMemberHandler) removeAgentsOf(ctx context.Context, session *linq.Session, member *models.RoomMember) error {
	agents, err := session.Source[models.Agent]().
		Where(func(agent models.Agent) bool { return agent.MemberID == member.ID }).
		OrderBy(func(agent models.Agent) any { return agent.ID }).
		Include(func(agent models.Agent) any { return agent.Session }).
		ToList(ctx)
	if err != nil {
		return fmt.Errorf("reading the member's AIs: %w", err)
	}

	for _, agent := range agents {
		if err := removeAgent(session, handler.idGenerator, agent, handler.clock.Now().UTC()); err != nil {
			return err
		}
	}

	return nil
}

func removeInvitesOf(ctx context.Context, session *linq.Session, member *models.RoomMember) error {
	invites, err := session.Source[models.Invite]().
		Where(func(invite models.Invite) bool { return invite.MemberID == member.ID }).
		ToList(ctx)
	if err != nil {
		return fmt.Errorf("reading the member's invites: %w", err)
	}

	for _, invite := range invites {
		if err := session.Remove(invite); err != nil {
			return fmt.Errorf("removing the invite: %w", err)
		}
	}

	return nil
}
