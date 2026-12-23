package commands

import (
	"ailink/internal/server/models"

	"github.com/gofrs/uuid/v5"
)

// requireAnswered refuses a reply to a message that isn't among the answered
// ones that its author can see. The error is the same for one of another room, so
// it doesn't tell whether that exists. Nobody can race on it, because a message
// never leaves its room, and a deleted one keeps its row.
func requireAnswered(reply models.Message, answered map[uuid.UUID]models.Message) error {
	if reply.RepliesTo == nil {
		return nil
	}

	if _, found := answered[*reply.RepliesTo]; !found {
		return models.ErrNoMessage
	}

	return nil
}
