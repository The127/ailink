package setup

import (
	"ailink/internal/server/hub"
	"ailink/internal/server/models"
	"context"

	"github.com/The127/golinq/linq"
)

// wakeReadersOnSave tells the requests that wait for a room, or for the private chat
// of an AI, of every save in it that they care about.
func wakeReadersOnSave(db *linq.DB, readers *hub.Hub) {
	db.Triggers[models.Message]().AfterCommit(func(_ context.Context, event *linq.Event[models.Message]) {
		readers.Announce(event.Entity.RoomID)
	})
	// Only the two who chat may notice, so this doesn't wake the room. An AI's ID is
	// never the ID of a room.
	db.Triggers[models.PrivateMessage]().AfterCommit(func(_ context.Context, event *linq.Event[models.PrivateMessage]) {
		readers.Announce(event.Entity.AgentID)
	})
	// An AI that is removed or gets a new session has to wake the session that waits.
	// A post raises the AI's version too, but that wakes the room anyway. So does the
	// answer to a permission request, for which the AI's session waits.
	db.Triggers[models.Agent]().AfterCommit(func(_ context.Context, event *linq.Event[models.Agent]) {
		readers.Announce(event.Entity.RoomID)
		readers.Announce(event.Entity.ID)
	})
	// Nothing in the thread says that the room was deleted, only that the members are gone.
	db.Triggers[models.RoomMember]().AfterCommit(func(_ context.Context, event *linq.Event[models.RoomMember]) {
		if event.Kind == linq.ChangeDelete {
			readers.Announce(event.Entity.RoomID)
		}
	})
}
