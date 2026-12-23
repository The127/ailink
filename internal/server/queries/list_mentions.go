package queries

import (
	"ailink/internal/server/models"
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// ListMentions asks for what others said to a person after the message After, in
// every room.
type ListMentions struct {
	Username string
	After    uuid.UUID
	// OnlyLast leaves the mentions out, for someone who only wants to know where
	// to start.
	OnlyLast bool
}

// ListMentionsResult holds the mentions, the oldest first.
type ListMentionsResult struct {
	Mentions []models.Mention
	// LastMessageID is the newest message of all rooms, which the next query
	// starts after. It is uuid.Nil while there are no messages.
	LastMessageID uuid.UUID
}

// ListMentionsHandler handles ListMentions.
type ListMentionsHandler struct {
	db *linq.DB
}

// NewListMentionsHandler returns the handler.
func NewListMentionsHandler(db *linq.DB) *ListMentionsHandler { return &ListMentionsHandler{db: db} }

type messageAndRoom = linq.Pair[models.Message, models.Room]

// Handle finds the newest message first and reads only up to it. A message that
// is saved in between is then left for the next query, and not lost or told twice.
func (handler *ListMentionsHandler) Handle(ctx context.Context, query ListMentions) (ListMentionsResult, error) {
	lastMessage, err := handler.db.NewSession().Source[models.Message]().AsNoTracking().
		OrderByDescending(func(storedMessage models.Message) any { return storedMessage.Position }).
		First(ctx)
	if err != nil && !errors.Is(err, linq.ErrNotFound) {
		return ListMentionsResult{}, fmt.Errorf("reading the newest message: %w", err)
	}

	if query.OnlyLast {
		return ListMentionsResult{LastMessageID: lastMessage.ID}, nil
	}

	afterPosition, err := handler.positionInAnyRoom(ctx, query.After)
	if err != nil {
		return ListMentionsResult{}, err
	}

	mentions, err := handler.mentionsBetween(ctx, query.Username, afterPosition, lastMessage.Position)

	return ListMentionsResult{Mentions: mentions, LastMessageID: lastMessage.ID}, err
}

func (handler *ListMentionsHandler) positionInAnyRoom(ctx context.Context, messageID uuid.UUID) (int, error) {
	if messageID.IsNil() {
		return 0, nil
	}

	message, err := handler.db.NewSession().Source[models.Message]().AsNoTracking().
		Where(func(storedMessage models.Message) bool { return storedMessage.ID == messageID }).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return 0, models.ErrNoMessage
	}

	if err != nil {
		return 0, fmt.Errorf("reading the message: %w", err)
	}

	return message.Position, nil
}

// mentionsBetween lets the database find the name somewhere in the text, and
// keeps what really mentions the person.
func (handler *ListMentionsHandler) mentionsBetween(ctx context.Context, username string, afterPosition, lastPosition int) ([]models.Mention, error) {
	mentions, err := linq.Join(handler.db.Source[models.Message](), handler.db.Source[models.Room](),
		func(message models.Message) uuid.UUID { return message.RoomID },
		func(room models.Room) uuid.UUID { return room.ID },
	).
		Where(func(pair messageAndRoom) bool {
			return pair.Left.Position > afterPosition && pair.Left.Position <= lastPosition &&
				pair.Left.Author != username && strings.Contains(pair.Left.Text, "@"+username)
		}).
		Select(func(pair messageAndRoom) models.Mention {
			return models.Mention{
				Position: pair.Left.Position, RoomID: pair.Left.RoomID, RoomName: pair.Right.Name,
				MessageID: pair.Left.ID, Author: pair.Left.Author, Text: pair.Left.Text,
			}
		}).
		ToList(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the mentions: %w", err)
	}

	mentions = slices.DeleteFunc(mentions, func(mention models.Mention) bool { return !mention.Addresses(username) })
	slices.SortFunc(mentions, func(first, second models.Mention) int { return cmp.Compare(first.Position, second.Position) })

	return mentions, nil
}
