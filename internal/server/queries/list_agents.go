package queries

import (
	"ailink/internal/server/hub"
	"ailink/internal/server/models"
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// showsGotFor is how long an AI that doesn't answer is shown as having got a
// message. It is long enough for work that takes a while or waits for the owner
// in the terminal. The server can't tell that from an AI that won't answer.
const showsGotFor = 30 * time.Minute

// ListAgents asks for the AIs in a room.
type ListAgents struct {
	RoomID uuid.UUID
	// Person is who asks.
	Person string
}

// Presence is an AI and whether its session is listening.
type Presence struct {
	Agent     models.Agent
	Connected bool
	// GotMessageIDs are the messages that woke the session since the AI last
	// wrote in the room, the oldest first. It is empty while the session isn't
	// connected.
	GotMessageIDs []uuid.UUID
	// HasPrivateNews says that the AI wrote something in private that its owner
	// hasn't read. It is only ever set for the owner.
	HasPrivateNews bool
}

// ListAgentsResult holds the AIs.
type ListAgentsResult struct {
	Agents []Presence
}

// ListAgentsHandler handles ListAgents.
type ListAgentsHandler struct {
	db    *linq.DB
	hub   *hub.Hub
	clock clock.Service
}

// NewListAgentsHandler returns the handler.
func NewListAgentsHandler(db *linq.DB, hub *hub.Hub, clock clock.Service) *ListAgentsHandler {
	return &ListAgentsHandler{db: db, hub: hub, clock: clock}
}

// agentInRoom is an AI, and a message of the room that it is in.
type agentInRoom = linq.Pair[models.Agent, models.Message]

// gotCandidate is a message that the AI's session got and that may have woken it.
type gotCandidate struct {
	AgentID   uuid.UUID
	Position  int
	MessageID uuid.UUID
	Author    string
	Text      string
	WaitsFor  string
	// LetThroughTo, like WaitsFor, is what Asks and Wakes decide by.
	LetThroughTo string
	Approves     *uuid.UUID
	ApprovesFor  *string
}

// Handle reads the AIs of the room, in one more query what they got, and in another
// which of the person's own have news in private.
func (handler *ListAgentsHandler) Handle(ctx context.Context, query ListAgents) (ListAgentsResult, error) {
	var (
		agents     []models.Agent
		candidates []gotCandidate

		agentsWithNews []uuid.UUID
	)

	err := readAsMember(ctx, handler.db, query.RoomID, query.Person, func(ctx context.Context, transaction *linq.DB) error {
		var err error

		agents, err = transaction.NewSession().Source[models.Agent]().AsNoTracking().
			Where(func(storedAgent models.Agent) bool { return storedAgent.RoomID == query.RoomID }).
			OrderBy(func(storedAgent models.Agent) any { return storedAgent.ID }).
			ToList(ctx)
		if err != nil {
			return fmt.Errorf("listing the AIs: %w", err)
		}

		candidates, err = gotCandidates(transaction, query.RoomID, handler.clock.Now().Add(-showsGotFor).Unix()).ToList(ctx)
		if err != nil {
			return fmt.Errorf("reading what the AIs got: %w", err)
		}

		agentsWithNews, err = agentsWithPrivateNews(transaction, query.RoomID, query.Person).ToList(ctx)
		if err != nil {
			return fmt.Errorf("reading what is new in private: %w", err)
		}

		return nil
	})
	if err != nil {
		return ListAgentsResult{}, err
	}

	present := make([]Presence, 0, len(agents))
	for _, agent := range agents {
		presence := Presence{
			Agent: agent, Connected: handler.hub.Connected(agent.SessionID), HasPrivateNews: slices.Contains(agentsWithNews, agent.ID),
		}
		if presence.Connected {
			presence.GotMessageIDs = messagesThatWoke(agent, candidates)
		}

		present = append(present, presence)
	}

	return ListAgentsResult{Agents: present}, nil
}

// agentsWithPrivateNews finds the person's own AIs in the room that wrote something
// in private that the person hasn't read.
func agentsWithPrivateNews(db *linq.DB, roomID uuid.UUID, person string) linq.Query[uuid.UUID] {
	return db.Source[models.Agent]().
		Where(func(agent models.Agent) bool {
			return agent.RoomID == roomID && agent.Owner == person &&
				db.Source[models.PrivateMessage]().Any(func(message models.PrivateMessage) bool {
					return message.AgentID == agent.ID && message.FromAgent && !message.Received
				})
		}).
		Select(func(agent models.Agent) uuid.UUID { return agent.ID })
}

// gotCandidates finds, for every AI of the room whose session got something after
// gotSince, what that session got since the AI last wrote. The database only
// finds the AI's name somewhere in the text. An AI that never answers is left out
// by the time, before any of its messages are read. The query isn't asked to sort,
// because SQLite could then read the whole thread in order.
func gotCandidates(db *linq.DB, roomID uuid.UUID, gotSince int64) linq.Query[gotCandidate] {
	return linq.Join(db.Source[models.Agent](), db.Source[models.Message](),
		func(agent models.Agent) uuid.UUID { return agent.RoomID },
		func(message models.Message) uuid.UUID { return message.RoomID },
	).
		Where(func(pair agentInRoom) bool {
			return pair.Left.RoomID == roomID &&
				pair.Left.Session.Row.LastReadAt > gotSince &&
				pair.Right.Position > pair.Left.Session.Row.AnsweredPosition &&
				pair.Right.Position <= pair.Left.Session.Row.LastReadPosition &&
				strings.Contains(pair.Right.Text, "@"+pair.Left.Owner+"/"+pair.Left.Name)
		}).
		// An approval of a deleted message wakes nobody.
		Where(func(pair agentInRoom) bool {
			return !db.Source[models.Message]().Any(func(question models.Message) bool {
				return question.ID == *pair.Right.Approves && question.Deleted
			})
		}).
		Select(func(pair agentInRoom) gotCandidate {
			return gotCandidate{
				AgentID: pair.Left.ID, Position: pair.Right.Position, MessageID: pair.Right.ID, Author: pair.Right.Author, Text: pair.Right.Text,
				WaitsFor: pair.Right.WaitsFor, LetThroughTo: pair.Right.LetThroughTo, Approves: pair.Right.Approves, ApprovesFor: pair.Right.ApprovesFor,
			}
		})
}

// messagesThatWoke keeps the AI's candidates that really woke it. For an approval
// it names the question, because the page shows the approval there.
func messagesThatWoke(agent models.Agent, candidates []gotCandidate) []uuid.UUID {
	var got []models.Message

	for _, candidate := range candidates {
		message := models.Message{
			Position: candidate.Position, ID: candidate.MessageID, Author: candidate.Author, Text: candidate.Text,
			WaitsFor: candidate.WaitsFor, LetThroughTo: candidate.LetThroughTo, Approves: candidate.Approves, ApprovesFor: candidate.ApprovesFor,
		}
		if candidate.AgentID == agent.ID && models.Wakes(agent, models.VisibleTo(agent, []models.Message{message})) {
			got = append(got, message)
		}
	}

	slices.SortFunc(got, func(first, second models.Message) int { return cmp.Compare(first.Position, second.Position) })

	messageIDs := make([]uuid.UUID, 0, len(got))
	for _, message := range got {
		if message.Approves != nil {
			messageIDs = append(messageIDs, *message.Approves)
		} else {
			messageIDs = append(messageIDs, message.ID)
		}
	}

	return messageIDs
}
