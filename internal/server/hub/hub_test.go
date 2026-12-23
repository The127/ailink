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

func TestAnnounceWakesEveryoneWhoTookTheChannelBefore(t *testing.T) {
	t.Parallel()

	// arrange
	mockClock, _ := clock.NewMockClock(time.Time{})
	hub := New(mockClock)
	first, second := hub.Changed(), hub.Changed()

	// act
	hub.Announce()

	// assert
	<-first
	<-second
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
