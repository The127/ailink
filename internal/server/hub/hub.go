// Package hub tells waiting requests that something changed, and remembers which
// AIs are listening. It holds nothing that has to survive a restart.
package hub

import (
	"sync"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
)

// connectedFor is how long after its last wait an AI counts as connected. It is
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

// Heard notes that the AI is listening now.
func (hub *Hub) Heard(agentID uuid.UUID) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	hub.lastHeard[agentID] = hub.clock.Now()
}

// Connected reports whether the AI listened recently.
func (hub *Hub) Connected(agentID uuid.UUID) bool {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	heard, found := hub.lastHeard[agentID]

	return found && hub.clock.Now().Sub(heard) < connectedFor
}
