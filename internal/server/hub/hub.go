// Package hub tells waiting requests that something changed, and remembers what
// changed for each person and which sessions are listening. It holds nothing that has to survive a restart.
package hub

import (
	"maps"
	"strconv"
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
	// startedAt tells the marks of this hub from those of the one before a restart.
	startedAt string
	onConnect func(sessionID uuid.UUID)

	mutex     sync.Mutex
	listeners map[topic]map[chan struct{}]struct{}
	lastHeard map[uuid.UUID]time.Time
	changes   map[string]*changesFor // by person
}

// topic is what someone listens to: a room, an AI for its private chat, or a person
// for everything that concerns them. Only one of the two is set.
type topic struct {
	roomID uuid.UUID
	person string
}

// New returns a hub that reads the time from the clock.
func New(clock clock.Service) *Hub {
	return &Hub{
		clock:     clock,
		startedAt: strconv.FormatInt(clock.Now().UnixNano(), 36),
		onConnect: func(uuid.UUID) {},
		listeners: map[topic]map[chan struct{}]struct{}{},
		lastHeard: map[uuid.UUID]time.Time{},
		changes:   map[string]*changesFor{},
	}
}

// OnConnect sets what happens when a session starts to count as connected. Set it
// before anything else uses the hub.
func (hub *Hub) OnConnect(connected func(sessionID uuid.UUID)) { hub.onConnect = connected }

// Listen returns a channel that gets a value after every Announce for the room.
// For the private chat of an AI, the AI takes the place of the room.
// Changes that come while the last one is still in the channel count as one. Call
// Listen before reading, so that a change in between is not missed, and
// stopListening when done.
func (hub *Hub) Listen(roomID uuid.UUID) (changed <-chan struct{}, stopListening func()) {
	return hub.listen(topic{roomID: roomID})
}

func (hub *Hub) listen(topic topic) (changed <-chan struct{}, stopListening func()) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	listener := make(chan struct{}, 1)

	if hub.listeners[topic] == nil {
		hub.listeners[topic] = map[chan struct{}]struct{}{}
	}

	hub.listeners[topic][listener] = struct{}{}

	return listener, func() { hub.forgetListener(topic, listener) }
}

func (hub *Hub) forgetListener(topic topic, listener chan struct{}) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	delete(hub.listeners[topic], listener)

	if len(hub.listeners[topic]) == 0 {
		delete(hub.listeners, topic)
	}
}

// Announce wakes everyone who listens to the room.
func (hub *Hub) Announce(roomID uuid.UUID) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	hub.wake(topic{roomID: roomID})
}

// wake needs the mutex.
func (hub *Hub) wake(topic topic) {
	for listener := range hub.listeners[topic] {
		select {
		case listener <- struct{}{}:
		default:
			// It has not taken the last change yet, so it will read this one with it.
		}
	}
}

// Heard notes that the session is listening now.
func (hub *Hub) Heard(sessionID uuid.UUID) {
	// After the mutex is free again, because it can use the hub.
	if wasConnected := hub.noteHeard(sessionID); !wasConnected {
		hub.onConnect(sessionID)
	}
}

func (hub *Hub) noteHeard(sessionID uuid.UUID) (wasConnected bool) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	now := hub.clock.Now()
	heard, found := hub.lastHeard[sessionID]
	wasConnected = found && isRecent(heard, now)
	// Every reconnect brings a new session, so the old ones would pile up.
	maps.DeleteFunc(hub.lastHeard, func(_ uuid.UUID, heard time.Time) bool { return !isRecent(heard, now) })
	hub.lastHeard[sessionID] = now

	return wasConnected
}

// Connected reports whether the session listened recently.
func (hub *Hub) Connected(sessionID uuid.UUID) bool {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	heard, found := hub.lastHeard[sessionID]

	return found && isRecent(heard, hub.clock.Now())
}

func isRecent(heard, now time.Time) bool { return now.Sub(heard) < connectedFor }
