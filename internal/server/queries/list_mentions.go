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
// every room that the person is in, since they joined it.
type ListMentions struct {
	Username string
	// After is the LastMessageID of the last answer. If the person can't see that
	// message, because it isn't there or they left its room, they get no mentions
	// and only learn where to go on.
	After uuid.UUID
	// OnlyLast leaves the mentions out, for someone who only wants to know where
	// to start.
	OnlyLast bool
}

// ListMentionsResult holds the mentions, the oldest first.
type ListMentionsResult struct {
	Mentions []models.Mention
	// LastMessageID is the newest message of the person's rooms, which the next
	// query starts after. It is uuid.Nil while there are no messages.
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
	lastMessage, err := handler.newestMessage(ctx, query.Username)
	if err != nil {
		return ListMentionsResult{}, err
	}

	onlyLast := ListMentionsResult{LastMessageID: lastMessage.ID}
	if query.OnlyLast {
		return onlyLast, nil
	}

	afterPosition, visible, err := handler.positionVisibleTo(ctx, query.Username, query.After)
	if err != nil {
		return ListMentionsResult{}, err
	}

	if !visible {
		return onlyLast, nil
	}

	mentions, err := handler.mentionsBetween(ctx, query.Username, afterPosition, lastMessage.Position)

	return ListMentionsResult{Mentions: mentions, LastMessageID: lastMessage.ID}, err
}

// newestMessage is the newest one in the person's rooms, or an empty one if there
// is none.
func (handler *ListMentionsHandler) newestMessage(ctx context.Context, username string) (models.Message, error) {
	newestInRooms, err := newestPositions(handler.db, username).ToList(ctx)
	if err != nil {
		return models.Message{}, fmt.Errorf("reading the newest messages: %w", err)
	}

	newestPosition := 0

	for _, inRoom := range newestInRooms {
		if inRoom.Position != nil {
			newestPosition = max(newestPosition, *inRoom.Position)
		}
	}

	if newestPosition == 0 {
		return models.Message{}, nil
	}

	message, err := handler.db.NewSession().Source[models.Message]().AsNoTracking().
		Where(func(storedMessage models.Message) bool { return storedMessage.Position == newestPosition }).
		First(ctx)
	if err != nil {
		return models.Message{}, fmt.Errorf("reading the newest message: %w", err)
	}

	return message, nil
}

// newestInRoom has the position of the newest message in one of the person's
// rooms. It is nil if there is none.
type newestInRoom struct {
	Position *int
}

// newestPositions lets the database go to the end of each thread. Without that, it
// would read back through the messages of all rooms until it finds one that the
// person can see.
func newestPositions(db *linq.DB, username string) linq.Query[newestInRoom] {
	return db.Source[models.RoomMember]().
		Where(func(member models.RoomMember) bool { return member.Person == username }).
		Select(func(member models.RoomMember) newestInRoom {
			return newestInRoom{
				Position: db.Source[models.Message]().
					Where(func(message models.Message) bool { return message.RoomID == member.RoomID }).
					OrderByDescending(func(message models.Message) any { return message.Position }).
					Select(func(message models.Message) *int { return &message.Position }).
					FirstValue(),
			}
		})
}

func (handler *ListMentionsHandler) positionVisibleTo(ctx context.Context, username string, messageID uuid.UUID) (position int, visible bool, err error) {
	if messageID.IsNil() {
		return 0, true, nil
	}

	message, err := handler.db.NewSession().Source[models.Message]().AsNoTracking().
		Where(func(storedMessage models.Message) bool { return storedMessage.ID == messageID }).
		Where(models.InRoomsOf(handler.db, username)).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return 0, false, nil
	}

	if err != nil {
		return 0, false, fmt.Errorf("reading the message: %w", err)
	}

	return message.Position, true, nil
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
		Where(func(pair messageAndRoom) bool {
			return handler.db.Source[models.RoomMember]().Any(func(member models.RoomMember) bool {
				return member.RoomID == pair.Left.RoomID && member.Person == username && pair.Left.Position > member.JoinedPosition
			})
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
