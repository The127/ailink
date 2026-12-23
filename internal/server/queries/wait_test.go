package queries

import (
	"ailink/internal/server/hub"
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/The127/go-clock"
)

func TestWaitingEndsAtOnceIfThereIsSomething(t *testing.T) {
	t.Parallel()

	// arrange
	changes := hub.New(clock.NewSystemClock())

	// act
	result, err := waitUntilFound(t.Context(), changes, func() (string, bool, error) { return "hi", true, nil })

	// assert
	require.NoError(t, err)
	assert.Equal(t, "hi", result)
}

func TestWaitingReadsAgainAfterAChange(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		// arrange
		changes := hub.New(clock.NewSystemClock())

		var stored atomic.Bool

		go func() {
			time.Sleep(time.Second)

			stored.Store(true)
			changes.Announce()
		}()

		// act
		result, err := waitUntilFound(t.Context(), changes, func() (string, bool, error) { return "hi", stored.Load(), nil })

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

		changes := hub.New(clock.NewSystemClock())
		reads := 0

		// act
		result, err := waitUntilFound(ctx, changes, func() (string, bool, error) {
			reads++
			if reads == 1 {
				changes.Announce()

				return "", false, nil
			}

			return "hi", true, nil
		})

		// assert
		require.NoError(t, err)
		assert.Equal(t, "hi", result)
	})
}

func TestWaitingEndsWithTheContext(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		// arrange
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()

		changes := hub.New(clock.NewSystemClock())

		// act
		result, err := waitUntilFound(ctx, changes, func() (string, bool, error) { return "not yet", false, nil })

		// assert
		require.ErrorIs(t, err, context.DeadlineExceeded)
		assert.Empty(t, result)
	})
}

func TestWaitingEndsIfTheReadFails(t *testing.T) {
	t.Parallel()

	// arrange
	changes := hub.New(clock.NewSystemClock())
	failure := errors.New("the disk is gone")

	// act
	_, err := waitUntilFound(t.Context(), changes, func() (string, bool, error) { return "", false, failure })

	// assert
	require.ErrorIs(t, err, failure)
}
