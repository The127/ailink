// Package queries reads what is stored, one handler in each file.
package queries

import (
	"ailink/internal/server/models"
	"context"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

func requireRoom(ctx context.Context, db *linq.DB, roomID uuid.UUID) error {
	found, err := db.NewSession().Source[models.Room]().AsNoTracking().
		Where(func(room models.Room) bool { return room.ID == roomID }).
		Exists(ctx)
	if err == nil && !found {
		return models.ErrNoRoom
	}

	return err
}
