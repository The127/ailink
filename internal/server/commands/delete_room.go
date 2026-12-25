package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// DeleteRoom deletes a room with everything in it, for everyone. Only the person who
// manages the room can.
type DeleteRoom struct {
	RoomID    uuid.UUID
	DeletedBy string
}

// DeleteRoomResult is empty.
type DeleteRoomResult struct{}

// DeleteRoomHandler handles DeleteRoom.
type DeleteRoomHandler struct {
	db         *linq.DB
	eraseRooms func()
}

// NewDeleteRoomHandler returns the handler. eraseRooms makes the server send
// EraseDeletedRooms soon, and doesn't wait for it.
func NewDeleteRoomHandler(db *linq.DB, eraseRooms func()) *DeleteRoomHandler {
	return &DeleteRoomHandler{db: db, eraseRooms: eraseRooms}
}

// Handle takes everyone out of the room, in one transaction. From then on it answers
// everyone like a room that never existed. Of two callers at once, the second finds
// that they aren't in the room.
//
// The messages and images can take long to erase, and the database does one thing at
// a time. EraseDeletedRooms does that in small steps, so that others can go on.
func (handler *DeleteRoomHandler) Handle(ctx context.Context, command DeleteRoom) (DeleteRoomResult, error) {
	err := inRoomAsMember(ctx, handler.db, command.RoomID, command.DeletedBy, func(ctx context.Context, transaction *linq.DB) error {
		if err := requireManager(ctx, transaction, command.RoomID, command.DeletedBy); err != nil {
			return err
		}

		if err := deleteChoicesAndReadPositions(ctx, transaction, command.RoomID); err != nil {
			return err
		}

		return takeEveryoneOut(ctx, transaction, command.RoomID)
	})
	if err != nil {
		return DeleteRoomResult{}, err
	}

	handler.eraseRooms()

	return DeleteRoomResult{}, nil
}

func requireManager(ctx context.Context, transaction *linq.DB, roomID uuid.UUID, person string) error {
	manages, err := transaction.Source[models.RoomMember]().
		Where(func(member models.RoomMember) bool {
			return member.RoomID == roomID && member.Person == person && member.Manages
		}).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("reading who manages the room: %w", err)
	}

	if !manages {
		return models.ErrNotYourRoom
	}

	return nil
}

func deleteChoicesAndReadPositions(ctx context.Context, transaction *linq.DB, roomID uuid.UUID) error {
	_, err := transaction.Source[models.OwnerRoomSettings]().
		Where(func(settings models.OwnerRoomSettings) bool { return settings.RoomID == roomID }).
		ExecuteDelete(ctx)
	if err != nil {
		return fmt.Errorf("deleting the settings for the room: %w", err)
	}

	_, err = transaction.Source[models.OwnerRoomTalk]().
		Where(func(talk models.OwnerRoomTalk) bool { return talk.RoomID == roomID }).
		ExecuteDelete(ctx)
	if err != nil {
		return fmt.Errorf("deleting what the owners chose for their own AIs: %w", err)
	}

	_, err = transaction.Source[models.PersonReadPosition]().
		Where(func(readPosition models.PersonReadPosition) bool { return readPosition.RoomID == roomID }).
		ExecuteDelete(ctx)
	if err != nil {
		return fmt.Errorf("deleting the read positions: %w", err)
	}

	return nil
}

// takeEveryoneOut deletes the AIs with their private chats, permission requests and
// sessions, and the invites and members. It saves the AIs and members with a session,
// because that wakes the requests that wait for the room.
func takeEveryoneOut(ctx context.Context, transaction *linq.DB, roomID uuid.UUID) error {
	session := transaction.NewSession()

	if err := removeAgentsOfRoom(ctx, transaction, session, roomID); err != nil {
		return err
	}

	_, err := transaction.Source[models.Invite]().
		Where(func(invite models.Invite) bool { return invite.RoomID == roomID }).
		ExecuteDelete(ctx)
	if err != nil {
		return fmt.Errorf("deleting the invites: %w", err)
	}

	members, err := session.Source[models.RoomMember]().
		Where(func(member models.RoomMember) bool { return member.RoomID == roomID }).
		ToList(ctx)
	if err != nil {
		return fmt.Errorf("reading the members: %w", err)
	}

	for _, member := range members {
		if err := session.Remove(member); err != nil {
			return fmt.Errorf("removing the member: %w", err)
		}
	}

	if err := session.SaveChanges(ctx); err != nil {
		return fmt.Errorf("taking everyone out of the room: %w", err)
	}

	return nil
}

func removeAgentsOfRoom(ctx context.Context, transaction *linq.DB, session *linq.Session, roomID uuid.UUID) error {
	agents, err := session.Source[models.Agent]().
		Where(func(agent models.Agent) bool { return agent.RoomID == roomID }).
		Include(func(agent models.Agent) any { return agent.Session }).
		ToList(ctx)
	if err != nil {
		return fmt.Errorf("reading the AIs: %w", err)
	}

	for _, agent := range agents {
		if err := deleteSecretsOf(ctx, transaction, *agent); err != nil {
			return err
		}

		agentSession, err := sessionOf(agent)
		if err != nil {
			return err
		}

		if err := session.Remove(agent); err != nil {
			return fmt.Errorf("removing the AI: %w", err)
		}

		if err := session.Remove(agentSession); err != nil {
			return fmt.Errorf("removing the session: %w", err)
		}
	}

	return nil
}

// deleteSecretsOf deletes the private chat and the permission requests without
// reading them, because a chat can be long.
func deleteSecretsOf(ctx context.Context, transaction *linq.DB, agent models.Agent) error {
	agentID, sessionID := agent.ID, agent.SessionID

	_, err := transaction.Source[models.PrivateMessage]().
		Where(func(message models.PrivateMessage) bool { return message.AgentID == agentID }).
		ExecuteDelete(ctx)
	if err != nil {
		return fmt.Errorf("deleting the private chat: %w", err)
	}

	_, err = transaction.Source[models.PermissionRequest]().
		Where(func(request models.PermissionRequest) bool { return request.SessionID == sessionID }).
		ExecuteDelete(ctx)
	if err != nil {
		return fmt.Errorf("deleting the permission requests: %w", err)
	}

	return nil
}
