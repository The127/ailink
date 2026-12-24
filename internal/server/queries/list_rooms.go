package queries

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// ListRooms asks for the rooms that the person is in, and whether they have read them.
type ListRooms struct {
	Person string
}

// ListRoomsResult holds the rooms, the newest first.
type ListRoomsResult struct {
	Rooms []models.RoomForPerson
}

// ListRoomsHandler handles ListRooms.
type ListRoomsHandler struct {
	db *linq.DB
}

// NewListRoomsHandler returns the handler.
func NewListRoomsHandler(db *linq.DB) *ListRoomsHandler { return &ListRoomsHandler{db: db} }

// positionsInRoom has the position of the newest message in the room that would
// be unread for someone who has read nothing, and how far the person has read.
// Each is nil if there is none.
type positionsInRoom struct {
	RoomID           uuid.UUID
	NewestPosition   *int
	LastReadPosition *int
}

func (positions positionsInRoom) hasUnread() bool {
	if positions.NewestPosition == nil {
		return false
	}

	return positions.LastReadPosition == nil || *positions.NewestPosition > *positions.LastReadPosition
}

// Handle reads the rooms, and in one more query which of them are unread.
func (handler *ListRoomsHandler) Handle(ctx context.Context, query ListRooms) (ListRoomsResult, error) {
	rooms, err := handler.db.NewSession().Source[models.Room]().AsNoTracking().
		Where(roomsOf(handler.db, query.Person)).
		OrderByDescending(func(storedRoom models.Room) any { return storedRoom.ID }).
		ToList(ctx)
	if err != nil {
		return ListRoomsResult{}, fmt.Errorf("listing the rooms: %w", err)
	}

	positions, err := positionsInRooms(handler.db, query.Person).ToList(ctx)
	if err != nil {
		return ListRoomsResult{}, fmt.Errorf("reading what is unread: %w", err)
	}

	unread := map[uuid.UUID]bool{}
	for _, inRoom := range positions {
		unread[inRoom.RoomID] = inRoom.hasUnread()
	}

	result := ListRoomsResult{Rooms: make([]models.RoomForPerson, 0, len(rooms))}
	for _, room := range rooms {
		result.Rooms = append(result.Rooms, models.RoomForPerson{Room: room, Unread: unread[room.ID]})
	}

	return result, nil
}

func roomsOf(db *linq.DB, person string) linq.Predicate[models.Room] {
	return linq.NewPredicate(func(room models.Room) bool {
		return db.Source[models.RoomMember]().Any(func(member models.RoomMember) bool {
			return member.RoomID == room.ID && member.Person == person
		})
	})
}

// positionsInRooms lets the database go back from the end of each thread to the
// newest message that counts. It mostly is one of the last, so a long room costs
// no more than a short one.
func positionsInRooms(db *linq.DB, person string) linq.Query[positionsInRoom] {
	countsAsUnread := models.CountsAsUnread(person)

	return db.Source[models.Room]().
		Where(roomsOf(db, person)).
		Select(func(room models.Room) positionsInRoom {
			return positionsInRoom{
				RoomID: room.ID,
				NewestPosition: db.Source[models.Message]().
					Where(func(message models.Message) bool { return message.RoomID == room.ID }).
					Where(countsAsUnread).
					OrderByDescending(func(message models.Message) any { return message.Position }).
					Select(func(message models.Message) *int { return &message.Position }).
					FirstValue(),
				LastReadPosition: db.Source[models.PersonReadPosition]().
					Where(func(readPosition models.PersonReadPosition) bool {
						return readPosition.RoomID == room.ID && readPosition.Person == person
					}).
					OrderByDescending(func(readPosition models.PersonReadPosition) any { return readPosition.LastReadPosition }).
					Select(func(readPosition models.PersonReadPosition) *int { return &readPosition.LastReadPosition }).
					FirstValue(),
			}
		})
}
