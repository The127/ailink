package models

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// ApprovedQuestions reads, by ID, the questions that approvals in the messages
// let through to the AI. The AI can't see them otherwise and may have read past
// them.
func ApprovedQuestions(ctx context.Context, session *linq.Session, agent Agent, messages []Message) (map[uuid.UUID]Message, error) {
	var questionIDs []uuid.UUID

	for _, message := range messages {
		if message.ApprovesFor != nil && *message.ApprovesFor == agent.FullName() {
			questionIDs = append(questionIDs, *message.Approves)
		}
	}

	stored, err := session.Source[Message]().AsNoTracking().
		Where(func(storedMessage Message) bool {
			return storedMessage.RoomID == agent.RoomID && slices.Contains(questionIDs, storedMessage.ID)
		}).
		ToList(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the approved questions: %w", err)
	}

	questions := make(map[uuid.UUID]Message, len(stored))
	for _, question := range stored {
		questions[question.ID] = question
	}

	for _, questionID := range questionIDs {
		if _, found := questions[questionID]; !found {
			return nil, fmt.Errorf("reading the approved question %s: %w", questionID, linq.ErrNotFound)
		}
	}

	return questions, nil
}

// WithoutApprovalsOfDeleted drops the approvals whose question was deleted, and
// the question itself, so that the AI isn't woken for something it can't answer.
func WithoutApprovalsOfDeleted(messages []Message, questions map[uuid.UUID]Message) []Message {
	maps.DeleteFunc(questions, func(_ uuid.UUID, question Message) bool { return question.Deleted })

	return slices.DeleteFunc(messages, func(message Message) bool {
		if message.Approves == nil {
			return false
		}

		_, found := questions[*message.Approves]

		return !found
	})
}
