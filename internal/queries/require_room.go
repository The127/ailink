// Package queries reads what is stored, one handler in each file.
package queries

import (
	"ailink/internal/models"
	"context"

	"github.com/The127/golinq/linq"
)

func requireRoom(ctx context.Context, db *linq.DB, roomID int) error {
	found, err := db.Source[models.Room]().Where(func(r models.Room) bool { return r.ID == roomID }).ToList(ctx)
	if err == nil && len(found) == 0 {
		return models.ErrNoRoom
	}

	return err
}
