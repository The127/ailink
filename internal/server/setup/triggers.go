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
	db.Triggers[models.Agent]().AfterCommit(func(_ context.Context, event *linq.Event[models.Agent]) {
		// An update only counts posts or moves the read position, which nobody waits for.
		if event.Kind != linq.ChangeUpdate {
			readers.Announce()
		}
	})
}
