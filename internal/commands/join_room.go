package commands

import (
	"ailink/internal/models"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/gofrs/uuid/v5"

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
	ids    uuid.Generator
}

// NewJoinRoomHandler returns the handler.
func NewJoinRoomHandler(db *linq.DB, clock clock.Service, random random.Service, ids uuid.Generator) *JoinRoomHandler {
	return &JoinRoomHandler{db: db, clock: clock, random: random, ids: ids}
}

// Handle uses up the code and adds the AI, in one save. The invite has a
// version, so of two callers with one code only one can save. The other one
// reads the invite again and finds it used.
func (h *JoinRoomHandler) Handle(ctx context.Context, command JoinRoom) (JoinRoomResult, error) {
	var (
		agent  *models.Agent
		room   *models.Room
		thread []models.Message
	)

	token := h.random.Text()

	id, err := h.ids.NewV7()
	if err != nil {
		return JoinRoomResult{}, fmt.Errorf("making an ID for the AI: %w", err)
	}

	err = saveWithRetry(ctx, h.db, func(session *linq.Session) error {
		invite, err := h.usableInvite(ctx, session, models.HashCode(command.Code))
		if err != nil {
			return err
		}

		room = invite.Room.Row

		if thread, err = recentThread(ctx, session, invite.RoomID); err != nil {
			return err
		}

		agent = &models.Agent{ID: id, RoomID: invite.RoomID, Owner: invite.Owner, Name: invite.AgentName, TokenHash: models.HashSecret(token)}

		if len(thread) > 0 {
			agent.LastReadPosition = thread[len(thread)-1].Position
		}

		invite.Used = true

		return addOrReplace(session, agent)
	})
	if err != nil {
		return JoinRoomResult{}, err
	}

	return JoinRoomResult{Agent: *agent, Token: token, Room: *room, Recent: models.VisibleTo(*agent, thread)}, nil
}

func (h *JoinRoomHandler) usableInvite(ctx context.Context, session *linq.Session, codeHash string) (*models.Invite, error) {
	invite, err := session.Source[models.Invite]().
		Where(func(i models.Invite) bool { return i.CodeHash == codeHash }).
		Include(func(i models.Invite) any { return i.Room }).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return nil, models.ErrBadCode
	}

	if err != nil {
		return nil, fmt.Errorf("reading the invite: %w", err)
	}

	if invite.Used || invite.ExpiresAt <= h.clock.Now().Unix() {
		return nil, models.ErrBadCode
	}

	return invite, nil
}

// recentThread is the end of the thread, the oldest message first.
func recentThread(ctx context.Context, session *linq.Session, roomID uuid.UUID) ([]models.Message, error) {
	newestFirst, err := session.Source[models.Message]().
		Where(func(m models.Message) bool { return m.RoomID == roomID }).
		OrderByDescending(func(m models.Message) any { return m.Position }).
		Take(recentMessages).
		ToList(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the thread: %w", err)
	}

	thread := make([]models.Message, 0, len(newestFirst))
	for _, message := range slices.Backward(newestFirst) {
		thread = append(thread, *message)
	}

	return thread, nil
}

// addOrReplace adds the AI. The same name in the same room is the same AI in a
// new session, so it only gets the new token.
func addOrReplace(session *linq.Session, agent *models.Agent) error {
	return session.Upsert(agent,
		func(a models.Agent) any { return models.AgentKey{RoomID: a.RoomID, Owner: a.Owner, Name: a.Name} },
		// An upsert doesn't raise the version by itself.
		func(existing, incoming models.Agent) models.Agent {
			return models.Agent{TokenHash: incoming.TokenHash, Version: existing.Version + 1}
		})
}
