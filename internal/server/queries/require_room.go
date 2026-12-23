package queries

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

func requireRoom(ctx context.Context, db *linq.DB, roomID uuid.UUID) error {
	found, err := db.NewSession().Source[models.Room]().AsNoTracking().
		Where(func(storedRoom models.Room) bool { return storedRoom.ID == roomID }).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("reading the room: %w", err)
	}

	if !found {
		return models.ErrNoRoom
	}

	return nil
}
