package server

import (
	"ailink/internal/server/commands"
	"context"
	"log"
	"time"

	"github.com/The127/mediatr"
)

// eraseInterval is how long a closed permission request can stay in the files.
const eraseInterval = time.Minute

// eraseRegularly erases closed permission requests now and after every interval,
// until ctx is done.
func eraseRegularly(ctx context.Context, mediator mediatr.Mediator, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		_, err := mediatr.Send[commands.EraseClosedPermissionRequestsResult](ctx, mediator, commands.EraseClosedPermissionRequests{})
		if err != nil && ctx.Err() == nil {
			log.Print(err)
		}

		select {
		case <-ticker.C:
		case <-ctx.Done():
			return
		}
	}
}
