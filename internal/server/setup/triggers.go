package setup

import (
	"ailink/internal/server/hub"
	"ailink/internal/server/models"
	"context"

	"github.com/The127/golinq/linq"
)

// wakeReadersOnSave tells waiting requests of every save that they care about.
func wakeReadersOnSave(db *linq.DB, readers *hub.Hub) {
	db.Triggers[models.Message]().AfterCommit(func(context.Context, *linq.Event[models.Message]) {
		readers.Announce()
	})
	// An AI that is removed or gets a new session has to wake the session that waits.
	// A post raises the AI's version too, but that wakes everyone anyway.
	db.Triggers[models.Agent]().AfterCommit(func(context.Context, *linq.Event[models.Agent]) {
		readers.Announce()
	})
}
