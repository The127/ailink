package models

import (
	"ailink/internal/wire"
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// questionBehind is the ID of the question that the message is about for the AI:
// the one that an approval lets through to it, or its own one that was answered.
// It is nil for every other message.
func (message Message) questionBehind(agent Agent) *uuid.UUID {
	switch {
	case message.ApprovesFor != nil && *message.ApprovesFor == agent.FullName():
		return message.Approves
	// An answer mentions the AI that asked, and nobody else.
	case message.Answers != nil && wire.Mentions(message.Text, agent.FullName()):
		return message.Answers
	default:
		return nil
	}
}

// ApprovedQuestions reads, by ID, the questions that approvals in the messages
// let through to the AI. The AI can't see them otherwise and may have read past
// them. It also reads the AI's own questions that the messages answer, because a
// new session may not know them.
func ApprovedQuestions(ctx context.Context, session *linq.Session, agent Agent, messages []Message) (map[uuid.UUID]Message, error) {
	var questionIDs []uuid.UUID

	for _, message := range messages {
		if questionID := message.questionBehind(agent); questionID != nil {
			questionIDs = append(questionIDs, *questionID)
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

// WithoutApprovalsOfDeleted drops the approvals and answers whose question was
// deleted, and the question itself, so that the AI isn't woken for something it can't answer.
func WithoutApprovalsOfDeleted(agent Agent, messages []Message, questions map[uuid.UUID]Message) []Message {
	maps.DeleteFunc(questions, func(_ uuid.UUID, question Message) bool { return question.Deleted })

	return slices.DeleteFunc(messages, func(message Message) bool {
		questionID := message.questionBehind(agent)
		if questionID == nil {
			return false
		}

		_, found := questions[*questionID]

		return !found
	})
}

// WithQuestions is the messages and the questions in one list, in no order.
func WithQuestions(messages []Message, questions map[uuid.UUID]Message) []Message {
	return slices.AppendSeq(slices.Clone(messages), maps.Values(questions))
}
