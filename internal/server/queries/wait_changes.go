package queries

import (
	"ailink/internal/server/hub"
	"context"
)

// WaitChanges asks which lists changed for a person after a mark. If there are none
// yet, it waits until there are or until the context is done.
type WaitChanges struct {
	Person string
	// Mark is the one of the last answer. Without it, every list counts as changed.
	Mark string
}

// WaitChangesResult says what to load again. It doesn't say what changed in it,
// because the queries for the lists decide what the person may see.
type WaitChangesResult struct {
	Lists []hub.List
	Mark  string
}

// WaitChangesHandler handles WaitChanges.
type WaitChangesHandler struct {
	hub *hub.Hub
}

// NewWaitChangesHandler returns the handler.
func NewWaitChangesHandler(hub *hub.Hub) *WaitChangesHandler { return &WaitChangesHandler{hub: hub} }

// Handle doesn't check any room. Whoever tells the hub of a change has checked who is
// in the room at that moment.
func (handler *WaitChangesHandler) Handle(ctx context.Context, query WaitChanges) (WaitChangesResult, error) {
	changed, stopListening := handler.hub.ListenAs(query.Person)
	defer stopListening()

	return readUntilFound(ctx, changed, func() (WaitChangesResult, bool, error) {
		lists, mark := handler.hub.ChangedSince(query.Person, query.Mark)

		return WaitChangesResult{Lists: lists, Mark: mark}, len(lists) > 0, nil
	})
}
