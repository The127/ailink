// Package hub tells waiting requests that something changed, and remembers which
// sessions are listening. It holds nothing that has to survive a restart.
package hub

import (
	"maps"
	"sync"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
)

// connectedFor is how long after its last wait a session counts as connected. It is
// a little longer than a long poll.
const connectedFor = 40 * time.Second

// Hub is safe for concurrent use.
type Hub struct {
	clock clock.Service

	mutex     sync.Mutex
	changed   chan struct{}
	lastHeard map[uuid.UUID]time.Time
}

// New returns a hub that reads the time from the clock.
func New(clock clock.Service) *Hub {
	return &Hub{clock: clock, changed: make(chan struct{}), lastHeard: map[uuid.UUID]time.Time{}}
}

// Changed returns a channel that closes at the next Announce. Take it before
// reading, so that a change in between is not missed.
func (hub *Hub) Changed() <-chan struct{} {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	return hub.changed
}

// Announce wakes everyone who waits for a change.
func (hub *Hub) Announce() {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	close(hub.changed)
	hub.changed = make(chan struct{})
}

// Heard notes that the session is listening now.
func (hub *Hub) Heard(sessionID uuid.UUID) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	now := hub.clock.Now()
	// Every reconnect brings a new session, so the old ones would pile up.
	maps.DeleteFunc(hub.lastHeard, func(_ uuid.UUID, heard time.Time) bool { return !isRecent(heard, now) })
	hub.lastHeard[sessionID] = now
}

// Connected reports whether the session listened recently.
func (hub *Hub) Connected(sessionID uuid.UUID) bool {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	heard, found := hub.lastHeard[sessionID]

	return found && isRecent(heard, hub.clock.Now())
}

func isRecent(heard, now time.Time) bool { return now.Sub(heard) < connectedFor }
