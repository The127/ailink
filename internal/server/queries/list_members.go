package queries

import (
	"ailink/internal/server/models"
	"context"
	"fmt"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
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
	// ManagerAway says that whoever manages the room has been away for so long that
	// the others can take it over.
	ManagerAway bool
}

// ListMembersHandler handles ListMembers.
type ListMembersHandler struct {
	db         *linq.DB
	clock      clock.Service
	ownerLimit time.Duration
}

// NewListMembersHandler returns the handler. ownerLimit is how long someone can stay
// away before others can take over their rooms.
func NewListMembersHandler(db *linq.DB, clock clock.Service, ownerLimit time.Duration) *ListMembersHandler {
	return &ListMembersHandler{db: db, clock: clock, ownerLimit: ownerLimit}
}

// Handle reads the members.
func (handler *ListMembersHandler) Handle(ctx context.Context, query ListMembers) (ListMembersResult, error) {
	var result ListMembersResult

	err := readAsMember(ctx, handler.db, query.RoomID, query.Person, func(ctx context.Context, transaction *linq.DB) error {
		var err error

		result.Members, err = transaction.NewSession().Source[models.RoomMember]().AsNoTracking().
			Where(func(member models.RoomMember) bool { return member.RoomID == query.RoomID }).
			OrderBy(func(member models.RoomMember) any { return member.ID }).
			ToList(ctx)
		if err != nil {
			return fmt.Errorf("listing the members: %w", err)
		}

		awaySince := models.OwnerAwaySince(handler.clock.Now(), handler.ownerLimit)

		result.ManagerAway, err = transaction.Source[models.RoomMember]().Where(models.ManagerAway(transaction, query.RoomID, awaySince)).Exists(ctx)
		if err != nil {
			return fmt.Errorf("reading whether the manager is away: %w", err)
		}

		return nil
	})
	if err != nil {
		return ListMembersResult{}, err
	}

	return result, nil
}
