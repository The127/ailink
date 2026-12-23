package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/The127/golinq/linq"
)

// agentsToAskFor returns the AIs that a person's message mentions and whose
// owners want to be asked first. The owner's choice for the room wins over their
// general one. Without any choice, they are asked.
func agentsToAskFor(ctx context.Context, db *linq.DB, message models.Message) ([]string, error) {
	mentioned := message.MentionsOfOthersAIs()
	if len(mentioned) == 0 {
		return nil, nil
	}

	owners := slices.Sorted(maps.Keys(mentioned))

	general, err := db.NewSession().Source[models.OwnerSettings]().AsNoTracking().
		Where(func(settings models.OwnerSettings) bool { return slices.Contains(owners, settings.Owner) }).
		ToList(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the owners' settings: %w", err)
	}

	inRoom, err := db.NewSession().Source[models.OwnerRoomSettings]().AsNoTracking().
		Where(func(settings models.OwnerRoomSettings) bool {
			return settings.RoomID == message.RoomID && slices.Contains(owners, settings.Owner)
		}).
		ToList(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the owners' settings for the room: %w", err)
	}

	answersEveryone := make(map[string]bool, len(owners))
	for _, settings := range general {
		answersEveryone[settings.Owner] = settings.AnswersEveryone
	}

	for _, settings := range inRoom {
		answersEveryone[settings.Owner] = settings.AnswersEveryone
	}

	var waiting []string

	for _, owner := range owners {
		if !answersEveryone[owner] {
			waiting = append(waiting, mentioned[owner]...)
		}
	}

	return waiting, nil
}
