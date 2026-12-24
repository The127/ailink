package commands

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// AnswerQuestion picks one of the choices that an AI offers its owner.
type AnswerQuestion struct {
	RoomID    uuid.UUID
	MessageID uuid.UUID
	// Owner is who picks.
	Owner  string
	Choice string
}

// AnswerQuestionResult is the message that answers the AI.
type AnswerQuestionResult struct {
	Message models.Message
}

// AnswerQuestionHandler handles AnswerQuestion.
type AnswerQuestionHandler struct {
	db          *linq.DB
	clock       clock.Service
	idGenerator uuid.Generator
}

// NewAnswerQuestionHandler returns the handler.
func NewAnswerQuestionHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator) *AnswerQuestionHandler {
	return &AnswerQuestionHandler{db: db, clock: clock, idGenerator: idGenerator}
}

// Handle writes the answer into the thread as the owner's message, which wakes
// the AI. The database refuses a second answer. One transaction reads the question
// and the AI and stores the answer, so nobody can answer a question that is being
// deleted, or an AI that is being removed.
func (handler *AnswerQuestionHandler) Handle(ctx context.Context, command AnswerQuestion) (AnswerQuestionResult, error) {
	id, err := newID(handler.idGenerator, "the answer")
	if err != nil {
		return AnswerQuestionResult{}, err
	}

	var answer models.Message

	err = inRoomAsMember(ctx, handler.db, command.RoomID, command.Owner, func(ctx context.Context, transaction *linq.DB) error {
		question, err := readAnswerable(ctx, transaction, command)
		if err != nil {
			return err
		}

		answer = models.NewAnswer(question, command.Owner, command.Choice)
		answer.ID, answer.SentAt = id, handler.clock.Now().UTC()

		if err := insertAsPerson(ctx, transaction, &answer); err != nil {
			return fmt.Errorf("storing the answer: %w", err)
		}

		return nil
	})
	if errors.Is(err, models.ErrAnswered) {
		return AnswerQuestionResult{}, models.ErrAnswered
	}

	if err != nil {
		return AnswerQuestionResult{}, err
	}

	return AnswerQuestionResult{Message: answer}, nil
}

// readAnswerable returns the question if it offers the choice to that owner, and
// the AI that asked is still in the room.
func readAnswerable(ctx context.Context, db *linq.DB, command AnswerQuestion) (models.Message, error) {
	question, err := db.NewSession().Source[models.Message]().AsNoTracking().
		Where(models.MessageInRoom(command.RoomID, command.MessageID)).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return models.Message{}, models.ErrNoMessage
	}

	if err != nil {
		return models.Message{}, fmt.Errorf("reading the question: %w", err)
	}

	choices := question.OfferedChoices()
	if len(choices) == 0 {
		return models.Message{}, models.ErrNoChoices
	}

	owner, agentName, _ := strings.Cut(question.Author, "/")
	if owner != command.Owner {
		return models.Message{}, models.ErrNotYourAI
	}

	if !slices.Contains(choices, command.Choice) {
		return models.Message{}, models.ErrNotOffered
	}

	_, err = db.NewSession().Source[models.Agent]().AsNoTracking().
		Where(models.AgentWithKey(models.AgentKey{RoomID: command.RoomID, Owner: owner, Name: agentName})).
		First(ctx)
	if err != nil {
		return models.Message{}, models.AgentReadError(err)
	}

	return question, nil
}
