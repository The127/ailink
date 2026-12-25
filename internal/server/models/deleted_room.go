package models

import "github.com/The127/golinq/linq"

// DeletedRoom matches the rooms that someone deleted and that still have to be
// erased. Nobody is in them anymore. Every other room has at least the person who
// manages it, see RoomMember.Manages.
func DeletedRoom(db *linq.DB) linq.Predicate[Room] {
	return linq.NewPredicate(func(room Room) bool {
		return !db.Source[RoomMember]().Any(func(member RoomMember) bool { return member.RoomID == room.ID })
	})
}
