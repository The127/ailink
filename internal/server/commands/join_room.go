package commands

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/go-random"
	"github.com/The127/golinq/linq"
)

// recentMessages is how much of the thread a new session is shown.
const recentMessages = 50

// JoinRoom uses up an invite code.
type JoinRoom struct {
	Code string
}

// JoinRoomResult is what the session gets for its code.
type JoinRoomResult struct {
	// Agent is the AI with the new session.
	Agent models.Agent
	// Token is what the session proves itself with from now on.
	Token string
	Room  models.Room
	// Recent is what was said before it came.
	Recent []models.Message
	// Questions holds, by ID, the questions that approvals in Recent let through
	// to this AI, and those of the AI that Recent answers.
	Questions map[uuid.UUID]models.Message
	// Answered holds, by ID, what Recent and Questions reply to, as far as the AI
	// may see it.
	Answered map[uuid.UUID]models.Message
	// Images holds, by the ID of their message, what is known about the images of
	// Recent and Questions.
	Images map[uuid.UUID][]models.ImageInfo
	// FirstMessageID is where the part of the thread starts that Recent was taken
	// from. The AI may not see that message. It is uuid.Nil if nothing was said.
	FirstMessageID uuid.UUID
	// PrivateRecent is what the AI and its owner said in private and what earlier
	// sessions have read. What they haven't read comes as news.
	PrivateRecent []models.PrivateMessage
	// ImportSummary says that the owner wants a summary of the AI's current task in
	// the room. It is false for an AI that was in the room already.
	ImportSummary bool
}

// JoinRoomHandler handles JoinRoom.
type JoinRoomHandler struct {
	db          *linq.DB
	clock       clock.Service
	random      random.Service
	idGenerator uuid.Generator
}

// NewJoinRoomHandler returns the handler.
func NewJoinRoomHandler(db *linq.DB, clock clock.Service, random random.Service, idGenerator uuid.Generator) *JoinRoomHandler {
	return &JoinRoomHandler{db: db, clock: clock, random: random, idGenerator: idGenerator}
}

// Handle uses up the code and adds the AI, in one save. The invite has a
// version, so of two callers with one code only one can save. The other one
// reads the invite again and finds it used.
func (handler *JoinRoomHandler) Handle(ctx context.Context, command JoinRoom) (JoinRoomResult, error) {
	var (
		agent     *models.Agent
		room      *models.Room
		thread    []models.Message
		recent    []models.Message
		questions map[uuid.UUID]models.Message
		answered  map[uuid.UUID]models.Message
		images    map[uuid.UUID][]models.ImageInfo

		privateRecent []models.PrivateMessage
		importSummary bool
	)

	token := handler.random.Text()

	agentID, err := newID(handler.idGenerator, "the AI")
	if err != nil {
		return JoinRoomResult{}, err
	}

	sessionID, err := newID(handler.idGenerator, "the session")
	if err != nil {
		return JoinRoomResult{}, err
	}

	join := func(session *linq.Session) error {
		invite, err := handler.usableInvite(ctx, session, models.HashCode(command.Code))
		if err != nil {
			return err
		}

		room = invite.Room.Row
		invite.Used = true

		if thread, err = recentThread(ctx, session, invite.RoomID); err != nil {
			return err
		}

		// A new one for each try, because a failed save may have changed it.
		agentSession := &models.AgentSession{ID: sessionID, TokenHash: models.HashSecret(token)}
		if len(thread) > 0 {
			agentSession.LastReadPosition = thread[len(thread)-1].Position
			agentSession.AnsweredPosition = agentSession.LastReadPosition
		}

		newcomer := &models.Agent{ID: agentID, RoomID: invite.RoomID, Owner: invite.Owner, Name: invite.AgentName, MemberID: invite.MemberID, SessionID: sessionID}
		newcomer.Session.Row = agentSession

		if agent, err = handler.addOrReplace(ctx, session, newcomer); err != nil {
			return err
		}

		// A new session of an AI that is in the room is a reconnect, whatever the
		// invite says.
		importSummary = invite.ImportSummary && agent == newcomer

		// If the old session marks a private message as read before the save, or the
		// owner deletes one, that raises its version, and this starts over.
		if privateRecent, err = recentPrivateMessages(ctx, session, agent.ID); err != nil {
			return err
		}

		// With what it said itself, which a new session of the same AI doesn't know.
		recent = models.ConversationOf(*agent, thread)

		// Before the save, because an error after it would use up the code for nothing.
		if questions, err = models.ApprovedQuestions(ctx, session, *agent, recent); err != nil {
			return err
		}

		recent = models.WithoutApprovalsOfDeleted(*agent, recent, questions)

		said := models.WithQuestions(recent, questions)

		if answered, err = models.AnsweredVisibleTo(ctx, session, *agent, said); err != nil {
			return err
		}

		images, err = models.ImagesOf(ctx, handler.db, said)

		return err
	}

	err = saveWithRetry(ctx, handler.db, "adding the AI", join)
	// Another session added the AI after this one found none, or the owner was
	// removed from the room. The other session used up its own code to do so, and an
	// owner who is removed takes this code along, so this ends.
	for (errors.Is(err, linq.ErrUniqueViolation) || errors.Is(err, linq.ErrForeignKeyViolation)) && ctx.Err() == nil {
		err = saveWithRetry(ctx, handler.db, "adding the AI", join)
	}

	if err != nil {
		return JoinRoomResult{}, err
	}

	result := JoinRoomResult{
		Agent: *agent, Token: token, Room: *room, Recent: recent, Questions: questions, Answered: answered, Images: images, PrivateRecent: privateRecent,
		ImportSummary: importSummary,
	}
	if len(thread) > 0 {
		result.FirstMessageID = thread[0].ID
	}

	return result, nil
}

func (handler *JoinRoomHandler) usableInvite(ctx context.Context, session *linq.Session, codeHash string) (*models.Invite, error) {
	invite, err := session.Source[models.Invite]().
		Where(func(storedInvite models.Invite) bool { return storedInvite.CodeHash == codeHash }).
		Include(func(storedInvite models.Invite) any { return storedInvite.Room }).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return nil, models.ErrBadCode
	}

	if err != nil {
		return nil, fmt.Errorf("reading the invite: %w", err)
	}

	if invite.Used || invite.ExpiresAt <= handler.clock.Now().Unix() {
		return nil, models.ErrBadCode
	}

	return invite, nil
}

// recentThread is the last messages of the thread, the oldest first.
func recentThread(ctx context.Context, session *linq.Session, roomID uuid.UUID) ([]models.Message, error) {
	newestFirst, err := session.Source[models.Message]().
		Where(func(storedMessage models.Message) bool {
			return storedMessage.RoomID == roomID && storedMessage.Event == nil && !storedMessage.Deleted && storedMessage.Deletes == nil
		}).
		OrderByDescending(func(storedMessage models.Message) any { return storedMessage.Position }).
		Take(recentMessages).
		ToList(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the thread: %w", err)
	}

	thread := make([]models.Message, 0, len(newestFirst))
	for _, message := range slices.Backward(newestFirst) {
		thread = append(thread, *message)
	}

	return thread, nil
}

// recentPrivateMessages is the end of what was said in private without what waits
// for the AI, the oldest first.
func recentPrivateMessages(ctx context.Context, session *linq.Session, agentID uuid.UUID) ([]models.PrivateMessage, error) {
	messages, err := session.Source[models.PrivateMessage]().AsNoTracking().
		Where(func(message models.PrivateMessage) bool {
			return message.AgentID == agentID && (message.FromAgent || message.Received) && !message.Deleted && message.Deletes == nil
		}).
		OrderByDescending(func(message models.PrivateMessage) any { return message.Position }).
		Take(recentMessages).
		ToList(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the private chat: %w", err)
	}

	slices.Reverse(messages)

	return messages, nil
}

// addOrReplace adds the AI and records that it joined. The same name in the
// same room is the same AI, so then only its session is replaced. The database
// refuses a second AI of one name, and the event with it.
func (handler *JoinRoomHandler) addOrReplace(ctx context.Context, session *linq.Session, newcomer *models.Agent) (*models.Agent, error) {
	key := models.AgentKey{RoomID: newcomer.RoomID, Owner: newcomer.Owner, Name: newcomer.Name}

	existing, err := readAgentWithSession(ctx, session, models.AgentWithKey(key))
	if err == nil {
		return existing, replaceSession(session, existing, newcomer.Session.Row)
	}

	if !errors.Is(err, models.ErrNoAgent) {
		return nil, err
	}

	if err := session.Add(newcomer); err != nil {
		return nil, fmt.Errorf("adding the AI: %w", err)
	}

	err = addEvent(session, handler.idGenerator, newcomer.RoomID, newcomer.FullName(), models.Joined, handler.clock.Now().UTC())
	if err != nil {
		return nil, err
	}

	return newcomer, nil
}

// replaceSession lets the new session go on where the old one stopped reading,
// so that it gets what the AI was asked in between.
func replaceSession(session *linq.Session, agent *models.Agent, replacement *models.AgentSession) error {
	replaced := agent.Session.Row
	replacement.LastReadPosition = replaced.LastReadPosition
	// What the old session got, the new one didn't get.
	replacement.AnsweredPosition = replaced.LastReadPosition
	agent.Session.Row = replacement

	if err := session.Remove(replaced); err != nil {
		return fmt.Errorf("removing the old session: %w", err)
	}

	return nil
}
