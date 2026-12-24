package queries

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// readAsOwner runs read for the owner of the AI while they are in the room, in one
// transaction. For everyone else in the room there is no such AI, like for an ID
// that nobody has. For someone who isn't in it, there is no such room.
func readAsOwner(ctx context.Context, db *linq.DB, roomID, agentID uuid.UUID, owner string, read func(ctx context.Context, transaction *linq.DB, agent models.Agent) error) error {
	return readAsMember(ctx, db, roomID, owner, func(ctx context.Context, transaction *linq.DB) error {
		agent, err := transaction.NewSession().Source[models.Agent]().AsNoTracking().
			Where(models.AgentOfOwner(roomID, agentID, owner)).
			First(ctx)
		if err != nil {
			return models.AgentReadError(err)
		}

		return read(ctx, transaction, agent)
	})
}

// privatePositionOf is like positionOf, in the private chat of an AI.
func privatePositionOf(ctx context.Context, db *linq.DB, agentID, messageID uuid.UUID) (int, error) {
	message, err := db.NewSession().Source[models.PrivateMessage]().AsNoTracking().
		Where(models.PrivateMessageInChat(agentID, messageID)).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return 0, models.ErrNoMessage
	}

	if err != nil {
		return 0, fmt.Errorf("reading the private message: %w", err)
	}

	return message.Position, nil
}
