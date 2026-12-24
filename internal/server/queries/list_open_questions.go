package queries

import (
	"ailink/internal/server/models"
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// ListOpenQuestions asks for what waits for a person's approval, in every room.
type ListOpenQuestions struct {
	Owner string
}

// ListOpenQuestionsResult holds the questions, the oldest first.
type ListOpenQuestionsResult struct {
	Questions []models.OpenQuestion
	// Images holds, by the ID of their message, what is known about the images of
	// Questions.
	Images map[uuid.UUID][]models.ImageInfo
}

// ListOpenQuestionsHandler handles ListOpenQuestions.
type ListOpenQuestionsHandler struct {
	db *linq.DB
}

// NewListOpenQuestionsHandler returns the handler.
func NewListOpenQuestionsHandler(db *linq.DB) *ListOpenQuestionsHandler {
	return &ListOpenQuestionsHandler{db: db}
}

type agentAndMessage = linq.Pair[models.Agent, models.Message]

// openQuestionCandidate is a message that may ask the AI with AgentName.
type openQuestionCandidate struct {
	Position  int
	RoomID    uuid.UUID
	MessageID uuid.UUID
	Author    string
	Text      string
	WaitsFor  string
	// LetThroughTo, like WaitsFor, is what Asks decides by.
	LetThroughTo string
	SentAt       time.Time
	AgentName    string
}

// Handle reads the messages that may ask one of the owner's AIs, and keeps those
// that do. The database only finds the name somewhere in the row. It isn't asked
// to sort, because SQLite would then go through the messages of every room, and
// not only of those that the owner's AIs are in.
func (handler *ListOpenQuestionsHandler) Handle(ctx context.Context, query ListOpenQuestions) (ListOpenQuestionsResult, error) {
	candidates, err := linq.Join(handler.db.Source[models.Agent](), handler.db.Source[models.Message](),
		func(agent models.Agent) uuid.UUID { return agent.RoomID },
		func(message models.Message) uuid.UUID { return message.RoomID },
	).
		Where(func(pair agentAndMessage) bool {
			return pair.Left.Owner == query.Owner &&
				(strings.Contains(pair.Right.Author, "/") || strings.Contains(pair.Right.WaitsFor, pair.Left.Owner+"/"+pair.Left.Name)) &&
				strings.Contains(pair.Right.Text, "@"+pair.Left.Owner+"/"+pair.Left.Name)
		}).
		Where(func(pair agentAndMessage) bool {
			return !handler.db.Source[models.Message]().Any(func(approval models.Message) bool {
				return *approval.Approves == pair.Right.ID && *approval.ApprovesFor == pair.Left.Owner+"/"+pair.Left.Name
			})
		}).
		Where(func(pair agentAndMessage) bool {
			return !handler.db.Source[models.IgnoredQuestion]().Any(func(ignored models.IgnoredQuestion) bool {
				return ignored.MessagePosition == pair.Right.Position && ignored.AgentFullName == pair.Left.Owner+"/"+pair.Left.Name
			})
		}).
		Select(func(pair agentAndMessage) openQuestionCandidate {
			return openQuestionCandidate{
				Position: pair.Right.Position, RoomID: pair.Right.RoomID, MessageID: pair.Right.ID, Author: pair.Right.Author,
				Text: pair.Right.Text, WaitsFor: pair.Right.WaitsFor, LetThroughTo: pair.Right.LetThroughTo, SentAt: pair.Right.SentAt, AgentName: pair.Left.Name,
			}
		}).
		ToList(ctx)
	if err != nil {
		return ListOpenQuestionsResult{}, fmt.Errorf("listing the open questions: %w", err)
	}

	var (
		questions []models.OpenQuestion
		messages  []models.Message
	)

	for _, candidate := range candidates {
		message := models.Message{Position: candidate.Position, ID: candidate.MessageID, Author: candidate.Author, Text: candidate.Text, WaitsFor: candidate.WaitsFor, LetThroughTo: candidate.LetThroughTo}
		if message.Asks(models.Agent{Owner: query.Owner, Name: candidate.AgentName}.FullName()) {
			messages = append(messages, message)
			questions = append(questions, models.OpenQuestion{
				Position: candidate.Position, RoomID: candidate.RoomID, MessageID: candidate.MessageID, Author: candidate.Author,
				Text: candidate.Text, AskedAt: candidate.SentAt, AgentName: candidate.AgentName,
			})
		}
	}

	slices.SortFunc(questions, func(first, second models.OpenQuestion) int { return cmp.Compare(first.Position, second.Position) })

	images, err := models.ImagesOf(ctx, handler.db, messages)
	if err != nil {
		return ListOpenQuestionsResult{}, err
	}

	return ListOpenQuestionsResult{Questions: questions, Images: images}, nil
}
