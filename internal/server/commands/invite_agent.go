package commands

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/go-random"
	"github.com/The127/golinq/linq"
)

// InviteAgent makes a code that lets one session into a room as Owner/Name.
type InviteAgent struct {
	RoomID uuid.UUID
	Owner  string
	Name   string
	// ImportSummary asks the AI for a summary of its current task when it joins.
	ImportSummary bool
}

// InviteAgentResult is the code.
type InviteAgentResult struct {
	Code      string
	ExpiresAt time.Time
}

// InviteAgentHandler handles InviteAgent.
type InviteAgentHandler struct {
	db          *linq.DB
	clock       clock.Service
	random      random.Service
	idGenerator uuid.Generator
}

// NewInviteAgentHandler returns the handler.
func NewInviteAgentHandler(db *linq.DB, clock clock.Service, random random.Service, idGenerator uuid.Generator) *InviteAgentHandler {
	return &InviteAgentHandler{db: db, clock: clock, random: random, idGenerator: idGenerator}
}

// Handle stores the invite. The database refuses it if the owner is removed from
// the room before that.
func (handler *InviteAgentHandler) Handle(ctx context.Context, command InviteAgent) (InviteAgentResult, error) {
	code := models.NewCode(handler.random)
	expiresAt := handler.clock.Now().UTC().Add(models.InviteLifetime)

	id, err := newID(handler.idGenerator, "the invite")
	if err != nil {
		return InviteAgentResult{}, err
	}

	member, err := models.ReadMember(ctx, handler.db.NewSession(), command.RoomID, command.Owner)
	if err != nil {
		return InviteAgentResult{}, err
	}

	invite := &models.Invite{
		ID:       id,
		CodeHash: models.HashCode(code), RoomID: command.RoomID, Owner: command.Owner, MemberID: member.ID,
		AgentName: command.Name, ExpiresAt: expiresAt.Unix(), ImportSummary: command.ImportSummary,
	}

	err = insert(ctx, handler.db, invite)
	if errors.Is(err, linq.ErrForeignKeyViolation) {
		return InviteAgentResult{}, models.ErrNoRoom
	}

	if err != nil {
		return InviteAgentResult{}, fmt.Errorf("storing the invite: %w", err)
	}

	return InviteAgentResult{Code: code, ExpiresAt: expiresAt}, nil
}
