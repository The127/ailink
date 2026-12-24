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

	eraseDeleted func(ctx context.Context) error
}

// NewRemoveMemberHandler returns the handler. eraseDeleted removes from the files
// what the database still keeps of deleted rows.
func NewRemoveMemberHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator, eraseDeleted func(ctx context.Context) error) *RemoveMemberHandler {
	return &RemoveMemberHandler{db: db, clock: clock, idGenerator: idGenerator, eraseDeleted: eraseDeleted}
}

// Handle removes the member with their AIs, the private chats and permission
// requests of those and invite codes, and records who left, in one save. If an AI joins, or a code is made or a
// private message written between reading and saving, the database refuses to remove
// the member without it, and this starts over. The AI used up a code to join, so
// that ends.
//
// If the room is passed on in between, the versions of the two members show it, and
// this starts over too. Nobody is removed by someone who doesn't manage the room
// anymore, and a room never loses the person who manages it.
//
// It erases what was deleted whenever an AI went too. If it did that only for an AI
// with a private chat or a permission request, a failure would tell whoever removes
// the member of it.
func (handler *RemoveMemberHandler) Handle(ctx context.Context, command RemoveMember) (RemoveMemberResult, error) {
	var hadAgents bool

	remove := func(session *linq.Session) error {
		var err error

		hadAgents, err = handler.remove(ctx, session, command)

		return err
	}

	err := saveWithRetry(ctx, handler.db, "removing the member", remove)
	for errors.Is(err, linq.ErrForeignKeyViolation) && ctx.Err() == nil {
		err = saveWithRetry(ctx, handler.db, "removing the member", remove)
	}

	if err != nil {
		return RemoveMemberResult{}, err
	}

	if !hadAgents {
		return RemoveMemberResult{}, nil
	}

	// The member is removed now, so a caller who leaves must not stop the rest.
	if err := handler.eraseDeleted(context.WithoutCancel(ctx)); err != nil {
		return RemoveMemberResult{}, fmt.Errorf("%w: %w", models.ErrMemberChatsNotErased, err)
	}

	return RemoveMemberResult{}, nil
}

func (handler *RemoveMemberHandler) remove(ctx context.Context, session *linq.Session, command RemoveMember) (hadAgents bool, err error) {
	remover, err := models.ReadMember(ctx, session, command.RoomID, command.RemovedBy)
	if err != nil {
		return false, err
	}

	member, err := session.Source[models.RoomMember]().
		Where(func(stored models.RoomMember) bool {
			return stored.ID == command.MemberID && stored.RoomID == command.RoomID
		}).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return false, models.ErrNoMember
	}

	if err != nil {
		return false, fmt.Errorf("reading the member: %w", err)
	}

	if err := remover.RefuseRemovalOf(*member); err != nil {
		return false, err
	}

	// Removing the member checks their version already.
	if remover.ID != member.ID {
		if err := session.RaiseVersion(remover); err != nil {
			return false, fmt.Errorf("raising the version of the membership: %w", err)
		}
	}

	if hadAgents, err = handler.removeAgentsOf(ctx, session, member); err != nil {
		return false, err
	}

	if err := removeInvitesOf(ctx, session, member); err != nil {
		return false, err
	}

	if err := session.Remove(member); err != nil {
		return false, fmt.Errorf("removing the member: %w", err)
	}

	return hadAgents, addEvent(session, handler.idGenerator, member.RoomID, member.Person, models.Left, handler.clock.Now().UTC())
}

func (handler *RemoveMemberHandler) removeAgentsOf(ctx context.Context, session *linq.Session, member *models.RoomMember) (hadAgents bool, err error) {
	agents, err := session.Source[models.Agent]().
		Where(func(agent models.Agent) bool { return agent.MemberID == member.ID }).
		OrderBy(func(agent models.Agent) any { return agent.ID }).
		Include(func(agent models.Agent) any { return agent.Session }).
		ToList(ctx)
	if err != nil {
		return false, fmt.Errorf("reading the member's AIs: %w", err)
	}

	for _, agent := range agents {
		if _, err := removeAgent(ctx, session, handler.idGenerator, agent, handler.clock.Now().UTC()); err != nil {
			return false, err
		}
	}

	return len(agents) > 0, nil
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
