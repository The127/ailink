package setup

import (
	"ailink/internal/server/hub"
	"ailink/internal/server/models"
	"context"

	"github.com/The127/golinq/linq"
)

// wakeReadersOnSave tells the requests that wait for a room of every save in it that
// they care about.
func wakeReadersOnSave(db *linq.DB, readers *hub.Hub) {
	db.Triggers[models.Message]().AfterCommit(func(_ context.Context, event *linq.Event[models.Message]) {
		readers.Announce(event.Entity.RoomID)
	})
	// An AI that is removed or gets a new session has to wake the session that waits.
	// A post raises the AI's version too, but that wakes the room anyway.
	db.Triggers[models.Agent]().AfterCommit(func(_ context.Context, event *linq.Event[models.Agent]) {
		readers.Announce(event.Entity.RoomID)
	})
}
