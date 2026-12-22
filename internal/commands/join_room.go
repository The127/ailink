package commands

import (
	"ailink/internal/hub"
	"ailink/internal/models"
	"context"
	"fmt"
	"slices"

	"github.com/The127/go-clock"
	"github.com/The127/go-random"
	"github.com/The127/golinq/linq"
)

// recentMessages is how much of the thread a new session is shown.
const recentMessages = 50

// JoinRoom uses up an invite code.
type JoinRoom struct {
	Code string
}

// JoinRoomResult is what the session gets for its code.
type JoinRoomResult struct {
	Agent models.Agent
	// Token is what the session proves itself with from now on.
	Token string
	Room  models.Room
	// Recent is what was said before it came.
	Recent []models.Message
}

// JoinRoomHandler handles JoinRoom.
type JoinRoomHandler struct {
	db     *linq.DB
	clock  clock.Service
	random random.Service
	hub    *hub.Hub
}

// NewJoinRoomHandler returns the handler.
func NewJoinRoomHandler(db *linq.DB, clock clock.Service, random random.Service, hub *hub.Hub) *JoinRoomHandler {
	return &JoinRoomHandler{db: db, clock: clock, random: random, hub: hub}
}

// Handle uses up the code and adds the AI, in one transaction.
func (h *JoinRoomHandler) Handle(ctx context.Context, command JoinRoom) (JoinRoomResult, error) {
	result := JoinRoomResult{Token: h.random.Text()}

	err := h.db.Transaction(ctx, func(ctx context.Context, tx *linq.DB) error {
		invite, err := h.useUp(ctx, tx, models.HashCode(command.Code))
		if err != nil {
			return err
		}

		rooms, err := tx.Source[models.Room]().Where(func(r models.Room) bool { return r.ID == invite.RoomID }).ToList(ctx)
		if err != nil || len(rooms) != 1 {
			return fmt.Errorf("reading the invite's room: %d rows: %w", len(rooms), err)
		}

		result.Room = rooms[0]

		thread, err := tx.Source[models.Message]().
			Where(func(m models.Message) bool { return m.RoomID == invite.RoomID }).
			OrderByDescending(func(m models.Message) any { return m.ID }).
			Take(recentMessages).
			ToList(ctx)
		if err != nil {
			return err
		}

		agent := models.Agent{
			RoomID: invite.RoomID, Owner: invite.Owner, Name: invite.AgentName,
			TokenHash: models.HashSecret(result.Token),
		}
		if len(thread) > 0 {
			agent.LastReadID = thread[0].ID
		}

		// The same name in the same room is the same AI in a new session.
		_, err = tx.Source[models.Agent]().Upsert(ctx, &agent,
			func(a models.Agent) any { return models.AgentKey{RoomID: a.RoomID, Owner: a.Owner, Name: a.Name} },
			func(_, incoming models.Agent) models.Agent { return models.Agent{TokenHash: incoming.TokenHash} })

		slices.Reverse(thread)
		result.Agent, result.Recent = agent, models.VisibleTo(agent, thread)

		return err
	})
	if err != nil {
		return JoinRoomResult{}, err
	}

	h.hub.Announce()

	return result, nil
}

// useUp marks the invite as used, in one statement, so that only one caller gets it.
func (h *JoinRoomHandler) useUp(ctx context.Context, tx *linq.DB, codeHash string) (models.Invite, error) {
	now := h.clock.Now().Unix()

	used, err := tx.Source[models.Invite]().
		Where(func(i models.Invite) bool { return i.CodeHash == codeHash && !i.Used && i.ExpiresAt > now }).
		ExecuteUpdate(ctx, func(models.Invite) models.Invite { return models.Invite{Used: true} })
	if err != nil {
		return models.Invite{}, err
	}

	if used != 1 {
		return models.Invite{}, models.ErrBadCode
	}

	found, err := tx.Source[models.Invite]().Where(func(i models.Invite) bool { return i.CodeHash == codeHash }).ToList(ctx)
	if err != nil || len(found) != 1 {
		return models.Invite{}, fmt.Errorf("reading the used invite: %d rows: %w", len(found), err)
	}

	return found[0], nil
}
