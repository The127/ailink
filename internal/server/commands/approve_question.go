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

// ApproveQuestion lets another AI's question through to one of the owner's AIs.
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
// the AI. Messages never change, so what is checked here stays true. The
// database refuses a second approval.
func (handler *ApproveQuestionHandler) Handle(ctx context.Context, command ApproveQuestion) (ApproveQuestionResult, error) {
	agent, err := handler.db.NewSession().Source[models.Agent]().AsNoTracking().
		Where(func(storedAgent models.Agent) bool {
			return storedAgent.RoomID == command.RoomID && storedAgent.Owner == command.Owner && storedAgent.Name == command.AgentName
		}).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return ApproveQuestionResult{}, models.ErrNoAgent
	}

	if err != nil {
		return ApproveQuestionResult{}, fmt.Errorf("reading the AI: %w", err)
	}

	question, err := handler.db.NewSession().Source[models.Message]().AsNoTracking().
		Where(func(storedMessage models.Message) bool {
			return storedMessage.ID == command.MessageID && storedMessage.RoomID == command.RoomID
		}).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return ApproveQuestionResult{}, models.ErrNoQuestion
	}

	if err != nil {
		return ApproveQuestionResult{}, fmt.Errorf("reading the question: %w", err)
	}

	name := agent.FullName()
	if !question.Asks(name) {
		return ApproveQuestionResult{}, models.ErrNoQuestion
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
	if errors.Is(err, linq.ErrUniqueViolation) {
		return ApproveQuestionResult{}, models.ErrApproved
	}

	if err != nil {
		return ApproveQuestionResult{}, fmt.Errorf("storing the approval: %w", err)
	}

	return ApproveQuestionResult{Message: message}, nil
}
