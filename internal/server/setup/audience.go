package setup

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/hub"
	"ailink/internal/server/models"
	"context"
	"log"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// audience decides who is told that a list changed. Being told is already news, also
// without any content, so it asks the database who may know after the change is
// committed. Someone who was removed before that isn't told.
type audience struct {
	db  *linq.DB
	hub *hub.Hub
}

// tellOnSave tells people of what a session saves. Statements that change rows without
// reading them run no trigger, so commands that use one need a tellAfter function.
func (audience *audience) tellOnSave() {
	audience.db.Triggers[models.Room]().AfterCommit(func(ctx context.Context, event *linq.Event[models.Room]) {
		audience.tellRoom(ctx, event.Entity.ID, hub.Rooms)
	})
	// Everything that the whole room may see comes with an entry in the thread, also
	// that an AI or a person came or left. Other rows of the room change for reasons
	// that only one person may know.
	audience.db.Triggers[models.Message]().AfterCommit(func(ctx context.Context, event *linq.Event[models.Message]) {
		lists := []hub.List{hub.Rooms, hub.Agents, hub.Questions, hub.Mentions}
		if !event.Entity.IsWritten() {
			lists = append(lists, hub.Members)
		}

		audience.tellRoom(ctx, event.Entity.RoomID, lists...)
	})
	// Whoever is gone isn't in the room anymore, so the event in the thread doesn't reach them.
	audience.db.Triggers[models.RoomMember]().AfterCommit(func(_ context.Context, event *linq.Event[models.RoomMember]) {
		if event.Kind == linq.ChangeDelete {
			audience.hub.Tell(event.Entity.Person, hub.Rooms, hub.Questions, hub.PermissionRequests, hub.PrivateNews)
		}
	})
	// The AI's version goes up when its session asks for a permission or gets an answer,
	// and its requests close when it goes or gets a new session.
	audience.db.Triggers[models.Agent]().AfterCommit(func(_ context.Context, event *linq.Event[models.Agent]) {
		audience.hub.Tell(event.Entity.Owner, hub.PermissionRequests)
	})
	// The room sees which messages the AI got. The version of the session also goes up
	// when something happens in the private chat, which the room must not notice.
	audience.db.Triggers[models.AgentSession]().AfterCommit(func(ctx context.Context, event *linq.Event[models.AgentSession]) {
		if event.Kind == linq.ChangeUpdate && event.Changed("LastReadPosition") {
			audience.tellRoomOfSession(ctx, event.Entity.ID)
		}
	})
	audience.db.Triggers[models.PrivateMessage]().AfterCommit(func(ctx context.Context, event *linq.Event[models.PrivateMessage]) {
		// Without the AI there is no chat anymore, and the thread says that it left.
		if event.Entity.FromAgent && event.Kind != linq.ChangeDelete {
			audience.tellOwner(ctx, event.Entity.AgentID, hub.Rooms, hub.Agents, hub.PrivateNews)
		}
	})
}

// tellOfConnection tells the room that the AI is listening.
func (audience *audience) tellOfConnection(sessionID uuid.UUID) {
	audience.tellRoomOfSession(context.Background(), sessionID)
}

// handler is how the mediator calls a command.
type handler[Command, Result any] = func(ctx context.Context, command Command) (Result, error)

func (audience *audience) tellAfterReading(handle handler[commands.MovePersonReadPosition, commands.MovePersonReadPositionResult]) handler[commands.MovePersonReadPosition, commands.MovePersonReadPositionResult] {
	return tellAfter(handle, func(command commands.MovePersonReadPosition) {
		audience.hub.Tell(command.Person, hub.Rooms)
	})
}

func (audience *audience) tellAfterReadingPrivately(handle handler[commands.MarkPrivateRead, commands.MarkPrivateReadResult]) handler[commands.MarkPrivateRead, commands.MarkPrivateReadResult] {
	return tellAfter(handle, func(command commands.MarkPrivateRead) {
		audience.hub.Tell(command.Owner, hub.Rooms, hub.Agents, hub.PrivateNews)
	})
}

func (audience *audience) tellAfterIgnoring(handle handler[commands.IgnoreQuestion, commands.IgnoreQuestionResult]) handler[commands.IgnoreQuestion, commands.IgnoreQuestionResult] {
	return tellAfter(handle, func(command commands.IgnoreQuestion) {
		audience.hub.Tell(command.Owner, hub.Questions)
	})
}

// tellAfter calls tell once the command has succeeded.
func tellAfter[Command, Result any](handle handler[Command, Result], tell func(command Command)) handler[Command, Result] {
	return func(ctx context.Context, command Command) (Result, error) {
		result, err := handle(ctx, command)
		if err == nil {
			tell(command)
		}

		return result, err
	}
}

// tellRoom tells everyone who is in the room now.
func (audience *audience) tellRoom(ctx context.Context, roomID uuid.UUID, lists ...hub.List) {
	// The change is saved, so whoever made it must not stop the others from hearing of
	// it by going away.
	members, err := audience.db.Source[models.RoomMember]().
		Where(func(member models.RoomMember) bool { return member.RoomID == roomID }).
		ToList(context.WithoutCancel(ctx))
	if err != nil {
		logUntold(err)
		return
	}

	for _, member := range members {
		audience.hub.Tell(member.Person, lists...)
	}
}

func (audience *audience) tellRoomOfSession(ctx context.Context, sessionID uuid.UUID) {
	agents, err := audience.db.Source[models.Agent]().Where(models.AgentWithSession(sessionID)).ToList(context.WithoutCancel(ctx))
	if err != nil {
		logUntold(err)
		return
	}

	for _, agent := range agents {
		audience.tellRoom(ctx, agent.RoomID, hub.Agents)
	}
}

// tellOwner tells the owner of the AI. The database keeps an AI only while its owner
// is in the room.
func (audience *audience) tellOwner(ctx context.Context, agentID uuid.UUID, lists ...hub.List) {
	agents, err := audience.db.Source[models.Agent]().
		Where(func(agent models.Agent) bool { return agent.ID == agentID }).
		ToList(context.WithoutCancel(ctx))
	if err != nil {
		logUntold(err)
		return
	}

	for _, agent := range agents {
		audience.hub.Tell(agent.Owner, lists...)
	}
}

// logUntold is for a change that is saved but that nobody could be told of. The
// browser's slow timers find it.
func logUntold(err error) { log.Printf("finding out who to tell of a change: %v", err) }
