package commands

import (
	"ailink/internal/models"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/The127/go-clock"
	"github.com/The127/go-random"
	"github.com/The127/golinq/linq"
)

// InviteAgent makes a code that lets one session into a room as Owner/Name.
type InviteAgent struct {
	RoomID int
	Owner  string
	Name   string
}

// InviteAgentResult is the code.
type InviteAgentResult struct {
	Code      string
	ExpiresAt time.Time
}

// InviteAgentHandler handles InviteAgent.
type InviteAgentHandler struct {
	db     *linq.DB
	clock  clock.Service
	random random.Service
}

// NewInviteAgentHandler returns the handler.
func NewInviteAgentHandler(db *linq.DB, clock clock.Service, random random.Service) *InviteAgentHandler {
	return &InviteAgentHandler{db: db, clock: clock, random: random}
}

// Handle stores the invite.
func (h *InviteAgentHandler) Handle(ctx context.Context, command InviteAgent) (InviteAgentResult, error) {
	code := models.NewCode(h.random)
	expiresAt := h.clock.Now().Add(models.InviteLifetime)
	invite := &models.Invite{
		CodeHash: models.HashCode(code), RoomID: command.RoomID, Owner: command.Owner,
		AgentName: command.Name, ExpiresAt: expiresAt.Unix(),
	}

	err := insert(ctx, h.db, invite)
	if errors.Is(err, linq.ErrForeignKeyViolation) {
		return InviteAgentResult{}, models.ErrNoRoom
	}

	if err != nil {
		return InviteAgentResult{}, fmt.Errorf("storing the invite: %w", err)
	}

	return InviteAgentResult{Code: code, ExpiresAt: expiresAt}, nil
}
