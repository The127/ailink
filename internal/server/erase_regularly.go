package server

import (
	"context"
	"log"
	"time"

	"github.com/The127/mediatr"
)

// eraseInterval is how long a closed permission request can stay in the files, and
// how long the server waits before it tries again to erase a deleted room.
const eraseInterval = time.Minute

// eraseRegularly sends the command now, after every interval and whenever soon gets
// a value, until ctx is done.
func eraseRegularly[Result any](ctx context.Context, mediator mediatr.Mediator, command any, interval time.Duration, soon <-chan struct{}) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		if _, err := mediatr.Send[Result](ctx, mediator, command); err != nil && ctx.Err() == nil {
			log.Print(err)
		}

		select {
		case <-ticker.C:
		case <-soon:
		case <-ctx.Done():
			return
		}
	}
}
