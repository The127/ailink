package queries

import (
	"ailink/internal/server/models"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// memberAndAgent is a person in a room, and an AI in the same room.
type memberAndAgent = linq.Pair[models.RoomMember, models.Agent]

// privateNewsOf finds the person's own AIs that wrote something in private that the
// person hasn't read, in every room that the person is in.
func privateNewsOf(db *linq.DB, person string) linq.Query[models.PrivateNews] {
	return linq.Join(db.Source[models.RoomMember](), db.Source[models.Agent](),
		func(member models.RoomMember) uuid.UUID { return member.RoomID },
		func(agent models.Agent) uuid.UUID { return agent.RoomID },
	).
		Where(func(pair memberAndAgent) bool {
			return pair.Left.Person == person && pair.Right.Owner == person &&
				db.Source[models.PrivateMessage]().Any(func(message models.PrivateMessage) bool {
					return message.AgentID == pair.Right.ID && message.FromAgent && !message.Received
				})
		}).
		Select(func(pair memberAndAgent) models.PrivateNews {
			return models.PrivateNews{
				RoomID: pair.Right.RoomID, RoomName: pair.Right.Room.Row.Name, AgentID: pair.Right.ID, AgentName: pair.Right.Name,
				UnreadCount: db.Source[models.PrivateMessage]().Count(func(message models.PrivateMessage) bool {
					return message.AgentID == pair.Right.ID && message.FromAgent && !message.Received
				}),
				NewestMessageID: db.Source[models.PrivateMessage]().
					Where(func(message models.PrivateMessage) bool {
						return message.AgentID == pair.Right.ID && message.FromAgent && !message.Received
					}).
					OrderByDescending(func(message models.PrivateMessage) any { return message.Position }).
					Select(func(message models.PrivateMessage) uuid.UUID { return message.ID }).
					FirstValue(),
			}
		})
}

// privateNewsInRoom is like privateNewsOf, for one room.
func privateNewsInRoom(db *linq.DB, roomID uuid.UUID, person string) linq.Query[models.PrivateNews] {
	return privateNewsOf(db, person).Where(func(news models.PrivateNews) bool { return news.RoomID == roomID })
}
