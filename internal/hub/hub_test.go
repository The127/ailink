package hub

import (
	"testing"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/stretchr/testify/assert"
)

func TestAnAIStopsCountingAsConnected(t *testing.T) {
	t.Parallel()

	// arrange
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	clk, setTime := clock.NewMockClock(now)
	h := New(clk)
	first, second := uuid.Must(uuid.NewV4()), uuid.Must(uuid.NewV4())
	h.Heard(first)

	// act
	before := h.Connected(first)

	setTime(now.Add(connectedFor))

	after := h.Connected(first)

	// assert
	assert.True(t, before)
	assert.False(t, after)
	assert.False(t, h.Connected(second))
}

func TestAnnounceWakesEveryoneWhoTookTheChannelBefore(t *testing.T) {
	t.Parallel()

	// arrange
	clk, _ := clock.NewMockClock(time.Time{})
	h := New(clk)
	first, second := h.Changed(), h.Changed()

	// act
	h.Announce()

	// assert
	<-first
	<-second
}
