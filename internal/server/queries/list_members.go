package queries

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// ListMembers asks for the people in a room.
type ListMembers struct {
	RoomID uuid.UUID
	// Person is who asks.
	Person string
}

// ListMembersResult holds the members, in the order they came.
type ListMembersResult struct {
	Members []models.RoomMember
}

// ListMembersHandler handles ListMembers.
type ListMembersHandler struct {
	db *linq.DB
}

// NewListMembersHandler returns the handler.
func NewListMembersHandler(db *linq.DB) *ListMembersHandler { return &ListMembersHandler{db: db} }

// Handle reads the members.
func (handler *ListMembersHandler) Handle(ctx context.Context, query ListMembers) (ListMembersResult, error) {
	var members []models.RoomMember

	err := readAsMember(ctx, handler.db, query.RoomID, query.Person, func(ctx context.Context, transaction *linq.DB) error {
		var err error

		members, err = transaction.NewSession().Source[models.RoomMember]().AsNoTracking().
			Where(func(member models.RoomMember) bool { return member.RoomID == query.RoomID }).
			OrderBy(func(member models.RoomMember) any { return member.ID }).
			ToList(ctx)
		if err != nil {
			return fmt.Errorf("listing the members: %w", err)
		}

		return nil
	})
	if err != nil {
		return ListMembersResult{}, err
	}

	return ListMembersResult{Members: members}, nil
}
