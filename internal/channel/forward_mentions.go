package channel

import (
	"ailink/internal/wire"
	"context"
	"errors"
	"log"
	"time"

	"github.com/gofrs/uuid/v5"
)

const retryDelay = 2 * time.Second

// forwardMentions passes on what mentions the session, until it is removed,
// loses its access or joins another room.
func (roomSession *session) forwardMentions(ctx context.Context, client roomClient, joined wire.Joined) {
	lastSeen := uuid.Nil

	for ctx.Err() == nil {
		newLastSeen, err := roomSession.forwardNewMentions(ctx, client, joined, lastSeen)

		switch {
		case errors.Is(err, errRemoved):
			roomSession.tellLeft(ctx, removedText)
			return
		case errors.Is(err, errOwnerAway):
			roomSession.tellLeft(ctx, ownerAwayText)
			return
		case ctx.Err() != nil:
			return
		case err != nil:
			log.Printf("forwarding mentions: %v", err)
			waitBeforeRetry(ctx)
		default:
			lastSeen = newLastSeen
		}
	}
}

// forwardNewMentions waits for messages after lastSeen and returns the last one
// that the session got. After an error the caller asks for the same ones again.
func (roomSession *session) forwardNewMentions(ctx context.Context, client roomClient, joined wire.Joined, lastSeen uuid.UUID) (uuid.UUID, error) {
	messages, err := client.mentions(ctx, lastSeen)
	if err != nil {
		return lastSeen, err
	}

	if len(messages) == 0 {
		return lastSeen, nil
	}

	if err := roomSession.notify(ctx, notificationText(messages, joined)); err != nil {
		return lastSeen, err
	}

	return messages[len(messages)-1].ID, nil
}

// tellLeft tells the session why it isn't in the room anymore.
func (roomSession *session) tellLeft(ctx context.Context, reason string) {
	if err := roomSession.notify(ctx, reason); err != nil {
		log.Printf("telling the session that it left the room: %v", err)
	}
}

func waitBeforeRetry(ctx context.Context) { waitFor(ctx, retryDelay) }

func waitFor(ctx context.Context, delay time.Duration) {
	select {
	case <-time.After(delay):
	case <-ctx.Done():
	}
}
