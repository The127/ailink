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
	listeners map[uuid.UUID]map[chan struct{}]struct{} // by room, or by AI for its private chat
	lastHeard map[uuid.UUID]time.Time
}

// New returns a hub that reads the time from the clock.
func New(clock clock.Service) *Hub {
	return &Hub{
		clock:     clock,
		listeners: map[uuid.UUID]map[chan struct{}]struct{}{},
		lastHeard: map[uuid.UUID]time.Time{},
	}
}

// Listen returns a channel that gets a value after every Announce for the room.
// For the private chat of an AI, the AI takes the place of the room.
// Changes that come while the last one is still in the channel count as one. Call
// Listen before reading, so that a change in between is not missed, and
// stopListening when done.
func (hub *Hub) Listen(roomID uuid.UUID) (changed <-chan struct{}, stopListening func()) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	listener := make(chan struct{}, 1)

	if hub.listeners[roomID] == nil {
		hub.listeners[roomID] = map[chan struct{}]struct{}{}
	}

	hub.listeners[roomID][listener] = struct{}{}

	return listener, func() { hub.forgetListener(roomID, listener) }
}

func (hub *Hub) forgetListener(roomID uuid.UUID, listener chan struct{}) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	delete(hub.listeners[roomID], listener)

	if len(hub.listeners[roomID]) == 0 {
		delete(hub.listeners, roomID)
	}
}

// Announce wakes everyone who listens to the room.
func (hub *Hub) Announce(roomID uuid.UUID) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	for listener := range hub.listeners[roomID] {
		select {
		case listener <- struct{}{}:
		default:
			// It has not taken the last change yet, so it will read this one with it.
		}
	}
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
