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

		eraseRegularly[commands.EraseClosedPermissionRequestsResult](ctx, mediator, commands.EraseClosedPermissionRequests{}, time.Minute, nil)

		// assert
		assert.Equal(t, 3, erased)
	})
}

func TestDeletedRoomsAreErasedAtOnceWhenOneIsDeletedAndNotOnlyAfterTheInterval(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		// arrange
		start := time.Now()

		var erasedAfter []time.Duration

		mediator := mediatr.NewMediator()
		mediatr.RegisterHandler(mediator, func(context.Context, commands.EraseDeletedRooms) (commands.EraseDeletedRoomsResult, error) {
			erasedAfter = append(erasedAfter, time.Since(start))

			return commands.EraseDeletedRoomsResult{}, nil
		})

		roomDeleted := make(chan struct{}, 1)

		time.AfterFunc(10*time.Second, func() { roomDeleted <- struct{}{} })

		// act
		ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
		defer cancel()

		eraseRegularly[commands.EraseDeletedRoomsResult](ctx, mediator, commands.EraseDeletedRooms{}, time.Minute, roomDeleted)

		// assert
		assert.Equal(t, []time.Duration{0, 10 * time.Second, time.Minute}, erasedAfter)
	})
}
