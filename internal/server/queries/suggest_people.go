package queries

import (
	"ailink/internal/server/models"
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// SuggestPeople asks whom the person may want to invite into the room.
type SuggestPeople struct {
	RoomID uuid.UUID
	// Person is who asks.
	Person string
}

// SuggestPeopleResult holds usernames, sorted without regard to case.
type SuggestPeopleResult struct {
	People []string
}

// SuggestPeopleHandler handles SuggestPeople.
type SuggestPeopleHandler struct {
	db               *linq.DB
	suggestsEveryone bool
}

// NewSuggestPeopleHandler returns the handler. suggestsEveryone also suggests
// people who share no room with the person, if they have used ailink.
func NewSuggestPeopleHandler(db *linq.DB, suggestsEveryone bool) *SuggestPeopleHandler {
	return &SuggestPeopleHandler{db: db, suggestsEveryone: suggestsEveryone}
}

// Handle reads the usernames. The person learns that these people exist, so by
// default it takes only names that they can see in one of their rooms anyway.
func (handler *SuggestPeopleHandler) Handle(ctx context.Context, query SuggestPeople) (SuggestPeopleResult, error) {
	var people []string

	err := readAsMember(ctx, handler.db, query.RoomID, query.Person, func(ctx context.Context, transaction *linq.DB) error {
		suggested := outsidersWhoShareARoom(transaction, query)
		if handler.suggestsEveryone {
			suggested = suggested.Union(outsidersWhoUsedAilink(transaction, query))
		}

		var err error

		people, err = suggested.ToList(ctx)
		if err != nil {
			return fmt.Errorf("reading whom to suggest: %w", err)
		}

		return nil
	})
	if err != nil {
		return SuggestPeopleResult{}, err
	}

	slices.SortFunc(people, func(left, right string) int {
		return cmp.Or(strings.Compare(strings.ToLower(left), strings.ToLower(right)), strings.Compare(left, right))
	})

	return SuggestPeopleResult{People: people}, nil
}

// outsidersWhoShareARoom are the people outside the room who are in another one with
// whoever asks. Those who left it are no longer in it.
func outsidersWhoShareARoom(db *linq.DB, query SuggestPeople) linq.Query[string] {
	return linq.Join(db.Source[models.RoomMember](), db.Source[models.RoomMember](),
		func(own models.RoomMember) uuid.UUID { return own.RoomID },
		func(other models.RoomMember) uuid.UUID { return other.RoomID },
	).
		Where(func(pair linq.Pair[models.RoomMember, models.RoomMember]) bool {
			return pair.Left.Person == query.Person && !db.Source[models.RoomMember]().Any(func(member models.RoomMember) bool {
				return member.RoomID == query.RoomID && member.Person == pair.Right.Person
			})
		}).
		Select(func(pair linq.Pair[models.RoomMember, models.RoomMember]) string { return pair.Right.Person }).
		Distinct()
}

func outsidersWhoUsedAilink(db *linq.DB, query SuggestPeople) linq.Query[string] {
	return db.Source[models.Owner]().
		Where(func(owner models.Owner) bool {
			return !db.Source[models.RoomMember]().Any(func(member models.RoomMember) bool {
				return member.RoomID == query.RoomID && member.Person == owner.Name
			})
		}).
		Select(func(owner models.Owner) string { return owner.Name })
}
