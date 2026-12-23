package queries

import (
	"ailink/internal/server/models"
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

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

// Handle reads the messages that may ask one of the owner's AIs, and keeps those
// that do. The database only finds the name somewhere in the text. It isn't asked
// to sort, because SQLite would then go through the messages of every room, and
// not only of those that the owner's AIs are in.
func (handler *ListOpenQuestionsHandler) Handle(ctx context.Context, query ListOpenQuestions) (ListOpenQuestionsResult, error) {
	questions, err := linq.Join(handler.db.Source[models.Agent](), handler.db.Source[models.Message](),
		func(agent models.Agent) uuid.UUID { return agent.RoomID },
		func(message models.Message) uuid.UUID { return message.RoomID },
	).
		Where(func(pair agentAndMessage) bool {
			return pair.Left.Owner == query.Owner &&
				strings.Contains(pair.Right.Author, "/") &&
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
		Select(func(pair agentAndMessage) models.OpenQuestion {
			return models.OpenQuestion{
				Position: pair.Right.Position, RoomID: pair.Right.RoomID, MessageID: pair.Right.ID, Author: pair.Right.Author,
				Text: pair.Right.Text, AskedAt: pair.Right.SentAt, AgentName: pair.Left.Name,
			}
		}).
		ToList(ctx)
	if err != nil {
		return ListOpenQuestionsResult{}, fmt.Errorf("listing the open questions: %w", err)
	}

	asksOther := func(question models.OpenQuestion) bool {
		message := models.Message{Author: question.Author, Text: question.Text}
		return !message.Asks(models.Agent{Owner: query.Owner, Name: question.AgentName}.FullName())
	}

	questions = slices.DeleteFunc(questions, asksOther)
	slices.SortFunc(questions, func(first, second models.OpenQuestion) int { return cmp.Compare(first.Position, second.Position) })

	return ListOpenQuestionsResult{Questions: questions}, nil
}
