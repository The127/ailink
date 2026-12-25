package commands

import (
	"ailink/internal/server/models"
	"context"
	"maps"
	"slices"

	"github.com/The127/golinq/linq"
)

// agentsToAskFor returns the AIs that a person's message mentions and whose
// owners want to be asked first.
func agentsToAskFor(ctx context.Context, db *linq.DB, message models.Message) ([]string, error) {
	mentioned := message.MentionsOfOthersAIs()
	if len(mentioned) == 0 {
		return nil, nil
	}

	owners := slices.Sorted(maps.Keys(mentioned))

	settings, err := settingsInRoom(ctx, db, message.RoomID, owners)
	if err != nil {
		return nil, err
	}

	var waiting []string

	for _, owner := range owners {
		if !settings[owner].AnswersEveryone {
			waiting = append(waiting, mentioned[owner]...)
		}
	}

	return waiting, nil
}
