package commands

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// ownAgentsToLetThrough returns the AIs that get an AI's message without an
// approval, because they have the same owner and the owner lets them talk. Every
// message that would go through is counted, and after the limit there are none.
//
// One statement counts, so AIs that post at the same moment each get a number of
// their own. The caller stores the message in the same transaction, so a message
// that isn't stored doesn't count.
func ownAgentsToLetThrough(ctx context.Context, transaction *linq.DB, idGenerator uuid.Generator, message models.Message) ([]string, error) {
	mentioned := message.MentionsOfOwnAIs()
	if len(mentioned) == 0 {
		return nil, nil
	}

	owner := message.AuthorsOwner()

	allowed, err := ownAgentsMayTalk(ctx, transaction, message.RoomID, owner)
	if err != nil || !allowed {
		return nil, err
	}

	id, err := newID(idGenerator, "the count of messages")
	if err != nil {
		return nil, err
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
		return nil, fmt.Errorf("counting the messages between the owner's AIs: %w", err)
	}

	if talk.SentInARow > models.OwnAgentsTalkLimit {
		return nil, nil
	}

	return mentioned, nil
}

// ownAgentsMayTalk reads what the owner chose. The choice for the room wins over
// the general one. Without any choice, they may not.
func ownAgentsMayTalk(ctx context.Context, db *linq.DB, roomID uuid.UUID, owner string) (bool, error) {
	inRoom, err := db.NewSession().Source[models.OwnerRoomTalk]().AsNoTracking().
		Where(func(stored models.OwnerRoomTalk) bool { return stored.RoomID == roomID && stored.Owner == owner }).
		First(ctx)
	if err != nil && !errors.Is(err, linq.ErrNotFound) {
		return false, fmt.Errorf("reading the owner's choice for the room: %w", err)
	}

	if err == nil && inRoom.Allowed != nil {
		return *inRoom.Allowed, nil
	}

	general, err := db.NewSession().Source[models.OwnerSettings]().AsNoTracking().
		Where(func(stored models.OwnerSettings) bool { return stored.Owner == owner }).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("reading the owner's settings: %w", err)
	}

	return general.OwnAgentsTalk, nil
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
