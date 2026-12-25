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

// hasReadSince tells for a position whether the person has read that far.
func (positions positionsInRoom) hasReadSince(position int) bool {
	return positions.LastReadPosition != nil && *positions.LastReadPosition >= position
}

// Handle reads the rooms, in one more query how far each was read, in another who
// invited the person, and in another where their own AIs wrote to them in private.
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

	memberships, err := invitedMembershipsOf(handler.db, query.Person).ToList(ctx)
	if err != nil {
		return ListRoomsResult{}, fmt.Errorf("reading who invited the person: %w", err)
	}

	privateNews, err := privateNewsOf(handler.db, query.Person).ToList(ctx)
	if err != nil {
		return ListRoomsResult{}, fmt.Errorf("reading what is new in private: %w", err)
	}

	hasPrivateNews := make(map[uuid.UUID]bool, len(privateNews))
	for _, news := range privateNews {
		hasPrivateNews[news.RoomID] = true
	}

	positionsByRoom := make(map[uuid.UUID]positionsInRoom, len(positions))
	for _, inRoom := range positions {
		positionsByRoom[inRoom.RoomID] = inRoom
	}

	// The event that they joined is an entry of the thread too, so whoever has read the
	// room since they came has read that far, also if nobody wrote anything.
	invitedBy := map[uuid.UUID]*string{}

	for _, membership := range memberships {
		if !positionsByRoom[membership.RoomID].hasReadSince(membership.JoinedPosition) {
			invitedBy[membership.RoomID] = membership.InvitedBy
		}
	}

	result := ListRoomsResult{Rooms: make([]models.RoomForPerson, 0, len(rooms))}
	for _, room := range rooms {
		result.Rooms = append(result.Rooms, models.RoomForPerson{
			Room: room, Unread: positionsByRoom[room.ID].hasUnread(), HasPrivateNews: hasPrivateNews[room.ID], InvitedBy: invitedBy[room.ID],
		})
	}

	return result, nil
}

func invitedMembershipsOf(db *linq.DB, person string) linq.Query[models.RoomMember] {
	return db.Source[models.RoomMember]().
		Where(func(member models.RoomMember) bool { return member.Person == person && member.InvitedBy != nil })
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
