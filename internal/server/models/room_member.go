package models

import (
	"context"
	"errors"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// RoomMember is a person who was invited into a room, or who opened it. For
// everyone else the room doesn't exist. Someone who comes back after they left
// gets a new one. The person may never have logged in.
type RoomMember struct {
	ID     uuid.UUID
	RoomID uuid.UUID
	Room   linq.ManyToOne[Room]
	Person string
	// Version makes a save fail if it counts on a member who is removed meanwhile.
	Version int
}

// ReadMember reads that the person is in the room. Without that it says that
// there is no such room, also if there is one, so that nobody learns of a room
// they aren't in. Every request for a room starts with it.
func ReadMember(ctx context.Context, session *linq.Session, roomID uuid.UUID, person string) (*RoomMember, error) {
	member, err := session.Source[RoomMember]().
		Where(func(member RoomMember) bool { return member.RoomID == roomID && member.Person == person }).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return nil, ErrNoRoom
	}

	if err != nil {
		return nil, fmt.Errorf("reading who is in the room: %w", err)
	}

	return member, nil
}

// InRoomsOf matches the messages in the rooms that the person is in.
func InRoomsOf(db *linq.DB, person string) linq.Predicate[Message] {
	return linq.NewPredicate(func(message Message) bool {
		return db.Source[RoomMember]().Any(func(member RoomMember) bool {
			return member.RoomID == message.RoomID && member.Person == person
		})
	})
}
