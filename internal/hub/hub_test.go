package hub

import (
	"testing"
	"time"

	"github.com/The127/go-clock"
	"github.com/stretchr/testify/assert"
)

func TestAnAIStopsCountingAsConnected(t *testing.T) {
	t.Parallel()

	// arrange
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	clk, setTime := clock.NewMockClock(now)
	h := New(clk)
	h.Heard(1)

	// act
	before := h.Connected(1)

	setTime(now.Add(connectedFor))

	after := h.Connected(1)

	// assert
	assert.True(t, before)
	assert.False(t, after)
	assert.False(t, h.Connected(2))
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
