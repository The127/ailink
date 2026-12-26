package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// letThroughToOwnAgents notes on an AI's message which AIs get it without an
// approval, because they have the same owner and the owner lets them talk. Every
// message that would go through is counted. After the owner's limit it notes instead
// that the message waits because of it.
//
// One statement counts, so AIs that post at the same moment each get a number of
// their own. The caller stores the message in the same transaction, so a message
// that isn't stored doesn't count. The transaction also reads the limit, so the
// owner can't change it before the message is counted.
func letThroughToOwnAgents(ctx context.Context, transaction *linq.DB, idGenerator uuid.Generator, message *models.Message) error {
	mentioned := message.MentionsOfOwnAIs()
	if len(mentioned) == 0 {
		return nil
	}

	owner := message.AuthorsOwner()

	counting, err := settingsInRoom(ctx, transaction, message.RoomID, []string{owner})
	if err != nil {
		return err
	}

	settings := counting[owner]
	if !settings.OwnAgentsTalk {
		return nil
	}

	id, err := newID(idGenerator, "the count of messages")
	if err != nil {
		return err
	}

	talk := &models.OwnerRoomTalk{ID: id, RoomID: message.RoomID, Owner: owner, SentInARow: 1}

	_, err = transaction.Source[models.OwnerRoomTalk]().Upsert(ctx, talk,
		func(stored models.OwnerRoomTalk) any {
			return models.OwnerRoomKey{RoomID: stored.RoomID, Owner: stored.Owner}
		},
		func(existing, _ models.OwnerRoomTalk) models.OwnerRoomTalk {
			return models.OwnerRoomTalk{SentInARow: existing.SentInARow + 1}
		})
	if err != nil {
		return fmt.Errorf("counting the messages between the owner's AIs: %w", err)
	}

	if talk.SentInARow > settings.OwnAgentsTalkLimit {
		message.StopAtLimit(mentioned)
	} else {
		message.LetThrough(mentioned)
	}

	return nil
}

// restartOwnAgentsTalk gives the person's AIs in the room their full number of
// messages again.
func restartOwnAgentsTalk(ctx context.Context, transaction *linq.DB, roomID uuid.UUID, owner string) error {
	_, err := transaction.Source[models.OwnerRoomTalk]().
		Where(func(stored models.OwnerRoomTalk) bool { return stored.RoomID == roomID && stored.Owner == owner }).
		ExecuteUpdate(ctx, func(models.OwnerRoomTalk) models.OwnerRoomTalk { return models.OwnerRoomTalk{SentInARow: 0} })
	if err != nil {
		return fmt.Errorf("restarting the count of messages between the owner's AIs: %w", err)
	}

	return nil
}
