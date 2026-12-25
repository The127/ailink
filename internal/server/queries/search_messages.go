package queries

import (
	"ailink/internal/server/models"
	"context"
	"fmt"
	"strings"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// mostFound is how many messages one SearchMessages returns at most.
const mostFound = 50

// partSize is how many messages a search looks through before others get the
// database, which has a single connection. With 100,000 messages they wait a few
// milliseconds that way, and a third of a second for a search in one go.
const partSize = 2_000

// SearchMessages asks for the newest messages that hold Text, in every room that
// the person is in. Case doesn't matter for the letters A to Z.
type SearchMessages struct {
	Person string
	Text   string
}

// SearchMessagesResult holds the messages, the newest first.
type SearchMessagesResult struct {
	Messages []models.FoundMessage
	// HasMore says that older messages hold the text too.
	HasMore bool
}

// SearchMessagesHandler handles SearchMessages.
type SearchMessagesHandler struct {
	db    *linq.DB
	turns personTurns
}

// NewSearchMessagesHandler returns the handler.
func NewSearchMessagesHandler(db *linq.DB) *SearchMessagesHandler {
	return &SearchMessagesHandler{db: db}
}

// Handle searches one part after the other, and others get the database in between.
func (handler *SearchMessagesHandler) Handle(ctx context.Context, query SearchMessages) (SearchMessagesResult, error) {
	// Several searches at once would take the database in turns, and everyone else
	// would wait for all of them.
	finish, err := handler.turns.wait(ctx, query.Person)
	if err != nil {
		return SearchMessagesResult{}, fmt.Errorf("waiting for the person's other search: %w", err)
	}

	defer finish()

	upToPosition, err := handler.newestPosition(ctx)
	if err != nil {
		return SearchMessagesResult{}, err
	}

	var found []models.FoundMessage

	// The one more only tells whether there are any older ones.
	for ; upToPosition > 0 && len(found) <= mostFound; upToPosition -= partSize {
		foundInPart, err := messagesHolding(handler.db, query, upToPosition-partSize, upToPosition).
			Take(mostFound + 1 - len(found)).
			ToList(ctx)
		if err != nil {
			return SearchMessagesResult{}, fmt.Errorf("searching the messages: %w", err)
		}

		found = append(found, foundInPart...)
	}

	if len(found) > mostFound {
		return SearchMessagesResult{Messages: found[:mostFound], HasMore: true}, nil
	}

	return SearchMessagesResult{Messages: found}, nil
}

// newestPosition is the one of the newest message in any room, or 0 if there is none.
func (handler *SearchMessagesHandler) newestPosition(ctx context.Context) (int, error) {
	newest, err := handler.db.Source[models.Message]().
		OrderByDescending(func(message models.Message) any { return message.Position }).
		Select(func(message models.Message) int { return message.Position }).
		Take(1).
		ToList(ctx)
	if err != nil {
		return 0, fmt.Errorf("reading the newest position: %w", err)
	}

	if len(newest) == 0 {
		return 0, nil
	}

	return newest[0], nil
}

// messagesHolding goes through the messages after one position up to another, the
// newest first. It checks who is in a room in the same query, so someone who is
// removed during a search finds nothing more in that room.
func messagesHolding(db *linq.DB, query SearchMessages, afterPosition, upToPosition int) linq.Query[models.FoundMessage] {
	return linq.Join(db.Source[models.Message](), db.Source[models.Room](),
		func(message models.Message) uuid.UUID { return message.RoomID },
		func(room models.Room) uuid.UUID { return room.ID },
	).
		Where(func(pair messageAndRoom) bool {
			return pair.Left.Position > afterPosition && pair.Left.Position <= upToPosition &&
				!pair.Left.Deleted && pair.Left.Event == nil && pair.Left.Approves == nil && pair.Left.Deletes == nil &&
				strings.Contains(pair.Left.Text, query.Text)
		}).
		Where(func(pair messageAndRoom) bool {
			return db.Source[models.RoomMember]().Any(func(member models.RoomMember) bool {
				return member.RoomID == pair.Left.RoomID && member.Person == query.Person
			})
		}).
		OrderByDescending(func(pair messageAndRoom) any { return pair.Left.Position }).
		Select(func(pair messageAndRoom) models.FoundMessage {
			return models.FoundMessage{
				RoomID: pair.Left.RoomID, RoomName: pair.Right.Name, MessageID: pair.Left.ID,
				Author: pair.Left.Author, SentAt: pair.Left.SentAt, Text: pair.Left.Text,
			}
		})
}
