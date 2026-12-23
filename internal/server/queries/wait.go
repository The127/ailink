package queries

import (
	"ailink/internal/server/hub"
	"context"
)

// waitUntilFound calls read again after every change until it finds something,
// fails or the context is done.
func waitUntilFound[Result any](ctx context.Context, changes *hub.Hub, read func() (result Result, found bool, err error)) (Result, error) {
	for {
		// Taken before reading, so that a change during the read is not missed.
		changed := changes.Changed()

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
