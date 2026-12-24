package server

import (
	"ailink/internal/server/commands"
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/The127/mediatr"
	"github.com/stretchr/testify/assert"
)

func TestClosedPermissionRequestsAreErasedAtOnceAndThenEveryMinuteUntilTheServerStops(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		// arrange
		erased := 0
		mediator := mediatr.NewMediator()
		mediatr.RegisterHandler(mediator, func(context.Context, commands.EraseClosedPermissionRequests) (commands.EraseClosedPermissionRequestsResult, error) {
			erased++

			return commands.EraseClosedPermissionRequestsResult{}, nil
		})

		// act
		ctx, cancel := context.WithTimeout(t.Context(), 150*time.Second)
		defer cancel()

		eraseRegularly(ctx, mediator, time.Minute)

		// assert
		assert.Equal(t, 3, erased)
	})
}
