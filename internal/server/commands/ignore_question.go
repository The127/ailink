package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// IgnoreQuestion takes another AI's question to one of the owner's AIs out of
// what waits for the owner.
type IgnoreQuestion struct {
	RoomID    uuid.UUID
	MessageID uuid.UUID
	Owner     string
	AgentName string
}

// IgnoreQuestionResult is empty.
type IgnoreQuestionResult struct{}

// IgnoreQuestionHandler handles IgnoreQuestion.
type IgnoreQuestionHandler struct {
	db          *linq.DB
	idGenerator uuid.Generator
}

// NewIgnoreQuestionHandler returns the handler.
func NewIgnoreQuestionHandler(db *linq.DB, idGenerator uuid.Generator) *IgnoreQuestionHandler {
	return &IgnoreQuestionHandler{db: db, idGenerator: idGenerator}
}

// Handle records it once. The database ignores a second time.
func (handler *IgnoreQuestionHandler) Handle(ctx context.Context, command IgnoreQuestion) (IgnoreQuestionResult, error) {
	question, name, err := readQuestion(ctx, handler.db, questionTo(command))
	if err != nil {
		return IgnoreQuestionResult{}, err
	}

	id, err := newID(handler.idGenerator, "the ignored question")
	if err != nil {
		return IgnoreQuestionResult{}, err
	}

	ignored := &models.IgnoredQuestion{ID: id, MessagePosition: question.Position, AgentFullName: name}

	_, err = handler.db.Source[models.IgnoredQuestion]().InsertIgnore(ctx, ignored,
		func(storedIgnored models.IgnoredQuestion) any {
			return models.IgnoredQuestionKey{MessagePosition: storedIgnored.MessagePosition, AgentFullName: storedIgnored.AgentFullName}
		})
	if err != nil {
		return IgnoreQuestionResult{}, fmt.Errorf("ignoring the question: %w", err)
	}

	return IgnoreQuestionResult{}, nil
}
