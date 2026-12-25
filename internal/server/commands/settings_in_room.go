package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"
	"slices"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// settingsInRoom reads what counts in the room for the AIs of each of the owners.
func settingsInRoom(ctx context.Context, db *linq.DB, roomID uuid.UUID, owners []string) (map[string]models.OwnerSettings, error) {
	general, err := db.NewSession().Source[models.OwnerSettings]().AsNoTracking().
		Where(func(settings models.OwnerSettings) bool { return slices.Contains(owners, settings.Owner) }).
		ToList(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the owners' settings: %w", err)
	}

	inRoom, err := db.NewSession().Source[models.OwnerRoomSettings]().AsNoTracking().
		Where(func(settings models.OwnerRoomSettings) bool {
			return settings.RoomID == roomID && slices.Contains(owners, settings.Owner)
		}).
		ToList(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the owners' settings for the room: %w", err)
	}

	counting := make(map[string]models.OwnerSettings, len(owners))
	for _, owner := range owners {
		counting[owner] = *models.NewOwnerSettings(uuid.Nil, owner)
	}

	for _, settings := range general {
		counting[settings.Owner] = settings
	}

	for _, settings := range inRoom {
		counting[settings.Owner] = counting[settings.Owner].InRoom(settings)
	}

	return counting, nil
}
