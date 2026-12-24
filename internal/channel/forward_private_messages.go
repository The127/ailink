package channel

import (
	"ailink/internal/wire"
	"context"
	"errors"
	"log"
	"time"

	"github.com/gofrs/uuid/v5"
)

// oldServerRetryDelay is longer, because a server without private chats doesn't
// get them before someone updates it.
const oldServerRetryDelay = time.Minute

// forwardPrivateMessages passes on what the owner writes to the session in private,
// until the session loses its access or joins another room. forwardMentions, which
// ends at the same time, tells the session why.
func (roomSession *session) forwardPrivateMessages(ctx context.Context, client roomClient, joined wire.Joined) {
	lastSeen := uuid.Nil

	for ctx.Err() == nil {
		newLastSeen, err := roomSession.forwardNewPrivateMessages(ctx, client, joined, lastSeen)

		switch {
		case errors.Is(err, errRemoved), errors.Is(err, errOwnerAway), ctx.Err() != nil:
			return
		case errors.Is(err, errNotFound):
			waitFor(ctx, oldServerRetryDelay)
		case err != nil:
			log.Printf("forwarding private messages: %v", err)
			waitBeforeRetry(ctx)
		default:
			lastSeen = newLastSeen
		}
	}
}

// forwardNewPrivateMessages is like forwardNewMentions. They stay in a notification
// of their own, so that the session can't take them for a part of the room.
func (roomSession *session) forwardNewPrivateMessages(ctx context.Context, client roomClient, joined wire.Joined, lastSeen uuid.UUID) (uuid.UUID, error) {
	messages, err := client.privateMessages(ctx, lastSeen)
	if err != nil {
		return lastSeen, err
	}

	if len(messages) == 0 {
		return lastSeen, nil
	}

	if err := roomSession.notify(ctx, privateNotificationText(messages, joined)); err != nil {
		return lastSeen, err
	}

	return messages[len(messages)-1].ID, nil
}
