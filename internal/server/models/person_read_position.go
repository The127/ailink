package models

import (
	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// PersonReadPosition is how far a person has read a room. There is none before
// they read something in it. An AI has its own in AgentSession. Only the person
// is told, so nobody can see what someone else has read.
type PersonReadPosition struct {
	ID     uuid.UUID
	RoomID uuid.UUID
	Room   linq.ManyToOne[Room]
	Person string
	// LastReadPosition is the Position of a Message.
	LastReadPosition int
}

// PersonInRoom is what there is only one PersonReadPosition and one RoomMember of.
type PersonInRoom struct {
	RoomID uuid.UUID
	Person string
}

// PositionInRoom is what finds the messages of a room in their order.
type PositionInRoom struct {
	RoomID   uuid.UUID
	Position int
}

// RoomForPerson is a room as one person sees it in the list.
type RoomForPerson struct {
	Room   Room
	Unread bool
	// HasPrivateNews says that one of the person's own AIs in the room wrote to them in
	// private and they haven't read it. Reading the room doesn't change it.
	HasPrivateNews bool
	// InvitedBy is who invited the person, or nil once they have read the room since.
	InvitedBy *string
}

// CountsAsUnread matches what others said. It leaves out what the person wrote,
// what was deleted, and the entries that nobody wrote, like events, approvals
// and deletions. What the person's own AIs say counts,
// and so does the answer that someone else gave their AI.
//
// It negates one condition for those entries. With a condition like Deletes ==
// nil, SQLite would look up the nil in the index of Deletes, where it finds nearly
// every message of all rooms, and not use the index of the room.
func CountsAsUnread(person string) linq.Predicate[Message] {
	writtenByNobody := linq.NewPredicate(func(message Message) bool {
		return message.Event != nil || message.Approves != nil || message.Deletes != nil
	})
	byOthers := linq.NewPredicate(func(message Message) bool { return message.Author != person && !message.Deleted })

	return byOthers.And(writtenByNobody.Not())
}
