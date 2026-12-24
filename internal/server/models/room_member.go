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
	// JoinedPosition is the Position of the event that they joined. It is 0 for who
	// opened the room, because nothing was said before them.
	JoinedPosition int
	// InvitedBy is nil for who opened the room, and for those who came before ailink
	// stored it.
	InvitedBy *string
	// Manages says that the person can remove others from the room. The database
	// refuses a second one in a room. There is never none, because the one who
	// manages the room can't leave, and passes it on in one transaction.
	Manages bool
	// Version makes a save fail if it counts on a member who is removed meanwhile,
	// or who starts or stops managing the room.
	Version int
}

// RefuseRemovalOf returns why the member may not take the other one, who can be
// themselves, out of the room, or nil if they may. The save has to check the
// versions of both, because the room can be passed on in between.
func (member RoomMember) RefuseRemovalOf(removed RoomMember) error {
	switch {
	case !member.Manages && member.ID != removed.ID:
		return ErrNotYourRoom
	case removed.Manages:
		return ErrManagerStays
	default:
		return nil
	}
}

// ManagerAway matches the member who manages the room, if they haven't used ailink
// after awaySince. OwnerAwaySince tells that time. Someone without a stored use
// counts as away. It is one condition, so that a manager who comes back at that
// moment either keeps the room or was away.
func ManagerAway(db *linq.DB, roomID uuid.UUID, awaySince int64) linq.Predicate[RoomMember] {
	return linq.NewPredicate(func(member RoomMember) bool {
		return member.RoomID == roomID && member.Manages && !db.Source[Owner]().Any(func(owner Owner) bool {
			return owner.Name == member.Person && owner.LastUsedAt > awaySince
		})
	})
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
