package channel

import (
	"ailink/internal/wire"
	"context"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// session is one Claude Code session and the room it is in.
type session struct {
	// These are set before the first tool call and never change.
	codex      *codexInbox
	ctx        context.Context
	version    string
	baseURL    string
	connection mcp.Connection
	// warning asks the session to tell its user something about this program. It can be empty.
	warning string

	// Claude Code can call tools at the same time, so mutex guards what follows.
	mutex sync.Mutex
	// room is nil until the session joins one.
	room *joinedRoom
	// modeSeen says that a hook has reported the permission mode.
	modeSeen bool
}

// joinedRoom is the room that a session is in.
type joinedRoom struct {
	client roomClient
	joined wire.Joined
	// listening is done when the session leaves the room.
	listening context.Context
	// stopListening ends the wait for mentions, because the session joins another room.
	stopListening context.CancelFunc
}

// enterRoom replaces the room that the session was in before.
func (roomSession *session) enterRoom(joined wire.Joined) {
	listening, stopListening := context.WithCancel(roomSession.ctx)
	room := &joinedRoom{
		client:        roomClient{version: roomSession.version, baseURL: roomSession.baseURL, token: joined.Token},
		joined:        joined,
		listening:     listening,
		stopListening: stopListening,
	}

	roomSession.mutex.Lock()
	previousRoom := roomSession.room

	roomSession.room = room
	if roomSession.codex != nil {
		roomSession.codex.reset(listening)
	}

	roomSession.mutex.Unlock()

	if previousRoom != nil {
		previousRoom.stopListening()
	}

	go roomSession.forwardMentions(listening, room.client, joined)
	go roomSession.forwardPrivateMessages(listening, room.client, joined)
}

// currentRoom is nil when the session is in no room.
func (roomSession *session) currentRoom() *joinedRoom {
	roomSession.mutex.Lock()
	defer roomSession.mutex.Unlock()

	return roomSession.room
}

func (roomSession *session) rememberModeSeen() {
	roomSession.mutex.Lock()
	defer roomSession.mutex.Unlock()

	roomSession.modeSeen = true
}

func (roomSession *session) hasSeenMode() bool {
	roomSession.mutex.Lock()
	defer roomSession.mutex.Unlock()

	return roomSession.modeSeen
}
