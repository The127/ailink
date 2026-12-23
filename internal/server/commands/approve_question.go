package commands

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// ApproveQuestion lets a question that waits through to one of the owner's AIs.
type ApproveQuestion struct {
	RoomID    uuid.UUID
	MessageID uuid.UUID
	Owner     string
	AgentName string
}

// ApproveQuestionResult is the message that records the approval.
type ApproveQuestionResult struct {
	Message models.Message
}

// ApproveQuestionHandler handles ApproveQuestion.
type ApproveQuestionHandler struct {
	db          *linq.DB
	clock       clock.Service
	idGenerator uuid.Generator
}

// NewApproveQuestionHandler returns the handler.
func NewApproveQuestionHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator) *ApproveQuestionHandler {
	return &ApproveQuestionHandler{db: db, clock: clock, idGenerator: idGenerator}
}

// Handle writes the approval into the thread as the owner's message, which wakes
// the AI. The database refuses a second approval.
func (handler *ApproveQuestionHandler) Handle(ctx context.Context, command ApproveQuestion) (ApproveQuestionResult, error) {
	question, name, err := readQuestion(ctx, handler.db, questionTo(command))
	if err != nil {
		return ApproveQuestionResult{}, err
	}

	id, err := newID(handler.idGenerator, "the approval")
	if err != nil {
		return ApproveQuestionResult{}, err
	}

	message := models.Message{
		ID:     id,
		RoomID: command.RoomID, Author: command.Owner, SentAt: handler.clock.Now().UTC(),
		Text:     fmt.Sprintf("Approved: @%s may reply to %s.", name, question.Author),
		Approves: &question.ID, ApprovesFor: &name,
	}

	err = insertAsPerson(ctx, handler.db, handler.idGenerator, &message)
	if errors.Is(err, models.ErrApproved) {
		return ApproveQuestionResult{}, models.ErrApproved
	}

	if err != nil {
		return ApproveQuestionResult{}, fmt.Errorf("storing the approval: %w", err)
	}

	return ApproveQuestionResult{Message: message}, nil
}
