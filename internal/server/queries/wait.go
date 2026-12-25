package queries

import (
	"ailink/internal/server/hub"
	"context"

	"github.com/gofrs/uuid/v5"
)

// waitUntilFound calls read again after every change in the room until it finds
// something, fails or the context is done.
func waitUntilFound[Result any](ctx context.Context, changes *hub.Hub, roomID uuid.UUID, read func() (result Result, found bool, err error)) (Result, error) {
	// Before the first read, so that a change during a read is not missed.
	changed, stopListening := changes.Listen(roomID)
	defer stopListening()

	return readUntilFound(ctx, changed, read)
}

// readUntilFound is waitUntilFound for someone who listens already.
func readUntilFound[Result any](ctx context.Context, changed <-chan struct{}, read func() (result Result, found bool, err error)) (Result, error) {
	for {
		result, found, err := read()
		if err != nil || found {
			return result, err
		}

		select {
		case <-changed:
		case <-ctx.Done():
			var nothing Result

			return nothing, ctx.Err()
		}
	}
}
