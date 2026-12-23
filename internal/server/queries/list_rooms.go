package queries

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/The127/golinq/linq"
)

// ListRooms asks for every room.
type ListRooms struct{}

// ListRoomsResult holds the rooms, the newest first.
type ListRoomsResult struct {
	Rooms []models.Room
}

// ListRoomsHandler handles ListRooms.
type ListRoomsHandler struct {
	db *linq.DB
}

// NewListRoomsHandler returns the handler.
func NewListRoomsHandler(db *linq.DB) *ListRoomsHandler { return &ListRoomsHandler{db: db} }

// Handle reads the rooms.
func (h *ListRoomsHandler) Handle(ctx context.Context, _ ListRooms) (ListRoomsResult, error) {
	rooms, err := h.db.NewSession().Source[models.Room]().AsNoTracking().OrderByDescending(func(r models.Room) any { return r.ID }).ToList(ctx)
	if err != nil {
		return ListRoomsResult{}, fmt.Errorf("listing the rooms: %w", err)
	}

	return ListRoomsResult{Rooms: rooms}, nil
}
