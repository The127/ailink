package commands

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// readRoom reads the room so that the session saves what the caller changes in it.
func readRoom(ctx context.Context, session *linq.Session, roomID uuid.UUID) (*models.Room, error) {
	room, err := session.Source[models.Room]().
		Where(func(storedRoom models.Room) bool { return storedRoom.ID == roomID }).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return nil, models.ErrNoRoom
	}

	if err != nil {
		return nil, fmt.Errorf("reading the room: %w", err)
	}

	return room, nil
}
