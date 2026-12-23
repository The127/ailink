package queries

import (
	"ailink/internal/server/hub"
	"context"
	"errors"
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/The127/go-clock"
)

func TestWaitingEndsAtOnceIfThereIsSomething(t *testing.T) {
	t.Parallel()

	// arrange
	changes, roomID := hub.New(clock.NewSystemClock()), uuid.Must(uuid.NewV4())

	// act
	result, err := waitUntilFound(t.Context(), changes, roomID, func() (string, bool, error) { return "hi", true, nil })

	// assert
	require.NoError(t, err)
	assert.Equal(t, "hi", result)
}

func TestWaitingReadsAgainAfterAChange(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		// arrange
		changes, roomID := hub.New(clock.NewSystemClock()), uuid.Must(uuid.NewV4())

		var stored atomic.Bool

		go func() {
			time.Sleep(time.Second)

			stored.Store(true)
			changes.Announce(roomID)
		}()

		// act
		result, err := waitUntilFound(t.Context(), changes, roomID, func() (string, bool, error) { return "hi", stored.Load(), nil })

		// assert
		require.NoError(t, err)
		assert.Equal(t, "hi", result)
	})
}

func TestWaitingDoesNotMissAChangeDuringTheRead(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		// arrange
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()

		changes, roomID := hub.New(clock.NewSystemClock()), uuid.Must(uuid.NewV4())
		reads := 0

		// act
		result, err := waitUntilFound(ctx, changes, roomID, func() (string, bool, error) {
			reads++
			if reads == 1 {
				changes.Announce(roomID)

				return "", false, nil
			}

			return "hi", true, nil
		})

		// assert
		require.NoError(t, err)
		assert.Equal(t, "hi", result)
	})
}

func TestWaitingMissesNoChangeThatComesAtTheSameTime(t *testing.T) {
	t.Parallel()

	// arrange
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	changes, roomID := hub.New(clock.NewSystemClock()), uuid.Must(uuid.NewV4())

	for range 2000 {
		var stored atomic.Bool

		go func() {
			stored.Store(true)
			changes.Announce(roomID)
		}()

		// act
		_, err := waitUntilFound(ctx, changes, roomID, func() (string, bool, error) {
			found := stored.Load()
			// Lets the change in between reading and waiting more often.
			runtime.Gosched()

			return "hi", found, nil
		})

		// assert
		require.NoError(t, err)
	}
}

func TestWaitingEndsWithTheContext(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		// arrange
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()

		changes, roomID := hub.New(clock.NewSystemClock()), uuid.Must(uuid.NewV4())

		// act
		result, err := waitUntilFound(ctx, changes, roomID, func() (string, bool, error) { return "not yet", false, nil })

		// assert
		require.ErrorIs(t, err, context.DeadlineExceeded)
		assert.Empty(t, result)
	})
}

func TestWaitingEndsIfTheReadFails(t *testing.T) {
	t.Parallel()

	// arrange
	changes, roomID := hub.New(clock.NewSystemClock()), uuid.Must(uuid.NewV4())
	failure := errors.New("the disk is gone")

	// act
	_, err := waitUntilFound(t.Context(), changes, roomID, func() (string, bool, error) { return "", false, failure })

	// assert
	require.ErrorIs(t, err, failure)
}
