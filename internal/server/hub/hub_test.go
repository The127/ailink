package hub

import (
	"testing"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/stretchr/testify/assert"
)

func TestASessionStopsCountingAsConnected(t *testing.T) {
	t.Parallel()

	// arrange
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	mockClock, setTime := clock.NewMockClock(now)
	hub := New(mockClock)
	first, second := uuid.Must(uuid.NewV4()), uuid.Must(uuid.NewV4())
	hub.Heard(first)

	// act
	before := hub.Connected(first)

	setTime(now.Add(connectedFor))

	after := hub.Connected(first)

	// assert
	assert.True(t, before)
	assert.False(t, after)
	assert.False(t, hub.Connected(second))
}

func TestAnnounceWakesEveryoneWhoListensToTheRoom(t *testing.T) {
	t.Parallel()

	// arrange
	hub := New(clock.NewSystemClock())
	roomID := uuid.Must(uuid.NewV4())
	first, stopFirst := hub.Listen(roomID)
	second, stopSecond := hub.Listen(roomID)

	defer stopFirst()
	defer stopSecond()

	// act
	hub.Announce(roomID)

	// assert
	assert.Len(t, first, 1)
	assert.Len(t, second, 1)
}

func TestAnnounceDoesNotWakeWhoListensToAnotherRoom(t *testing.T) {
	t.Parallel()

	// arrange
	hub := New(clock.NewSystemClock())
	changed, stopListening := hub.Listen(uuid.Must(uuid.NewV4()))

	defer stopListening()

	// act
	hub.Announce(uuid.Must(uuid.NewV4()))

	// assert
	assert.Empty(t, changed)
}

func TestAnnounceDoesNotWaitForAListenerThatIsBusy(t *testing.T) {
	t.Parallel()

	// arrange
	hub := New(clock.NewSystemClock())
	roomID := uuid.Must(uuid.NewV4())
	changed, stopListening := hub.Listen(roomID)

	defer stopListening()

	// act
	hub.Announce(roomID)
	hub.Announce(roomID)

	// assert
	assert.Len(t, changed, 1)
}

func TestARoomIsForgottenWhenItsLastListenerStops(t *testing.T) {
	t.Parallel()

	// arrange
	hub := New(clock.NewSystemClock())
	roomID := uuid.Must(uuid.NewV4())
	_, stopFirst := hub.Listen(roomID)
	second, stopSecond := hub.Listen(roomID)

	// act
	stopFirst()
	hub.Announce(roomID)

	roomsWithOneLeft := len(hub.listeners)

	stopSecond()

	// assert
	assert.Len(t, second, 1)
	assert.Equal(t, 1, roomsWithOneLeft)
	assert.Empty(t, hub.listeners)
}

func TestASessionThatStoppedListeningIsForgotten(t *testing.T) {
	t.Parallel()

	// arrange
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	mockClock, setTime := clock.NewMockClock(now)
	hub := New(mockClock)
	hub.Heard(uuid.Must(uuid.NewV4()))
	setTime(now.Add(connectedFor))

	// act
	hub.Heard(uuid.Must(uuid.NewV4()))

	// assert
	assert.Len(t, hub.lastHeard, 1)
}
