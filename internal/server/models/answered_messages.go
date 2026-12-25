package models

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// idsPerRead keeps a read of a whole room below the number of values that SQLite
// takes in one statement.
const idsPerRead = 1000

// AnsweredMessages reads, by ID, the messages that the given ones reply to, as
// the people in the room see them. It leaves out what isn't in the room, and what
// nobody wrote, like an event.
func AnsweredMessages(ctx context.Context, session *linq.Session, roomID uuid.UUID, messages []Message) (map[uuid.UUID]Message, error) {
	answeredIDs := map[uuid.UUID]bool{}

	for _, message := range messages {
		if message.RepliesTo != nil {
			answeredIDs[*message.RepliesTo] = true
		}
	}

	answered := make(map[uuid.UUID]Message, len(answeredIDs))

	for ids := range slices.Chunk(slices.Collect(maps.Keys(answeredIDs)), idsPerRead) {
		stored, err := session.Source[Message]().AsNoTracking().
			Where(func(storedMessage Message) bool {
				return storedMessage.RoomID == roomID && slices.Contains(ids, storedMessage.ID)
			}).
			ToList(ctx)
		if err != nil {
			return nil, fmt.Errorf("reading the answered messages: %w", err)
		}

		for _, message := range stored {
			if message.IsWritten() {
				answered[message.ID] = message
			}
		}
	}

	return answered, nil
}

// AnsweredVisibleTo is like AnsweredMessages, but leaves out what the AI may not
// see: what was deleted, and what waits for its owner's approval. Unlike in
// VisibleTo, a question that the owner approved is there, because the AI got it
// with the approval.
func AnsweredVisibleTo(ctx context.Context, session *linq.Session, agent Agent, messages []Message) (map[uuid.UUID]Message, error) {
	answered, err := AnsweredMessages(ctx, session, agent.RoomID, messages)
	if err != nil {
		return nil, err
	}

	return onlyKnownTo(ctx, session, agent, answered)
}

// onlyKnownTo drops from the messages, which are by ID, those that the AI may not
// see, as AnsweredVisibleTo says.
func onlyKnownTo(ctx context.Context, session *linq.Session, agent Agent, messages map[uuid.UUID]Message) (map[uuid.UUID]Message, error) {
	maps.DeleteFunc(messages, func(_ uuid.UUID, message Message) bool { return !message.IsWrittenAndThere() })

	name := agent.FullName()

	var waitingIDs []uuid.UUID

	for id, message := range messages {
		if message.Asks(name) {
			waitingIDs = append(waitingIDs, id)
		}
	}

	if len(waitingIDs) == 0 {
		return messages, nil
	}

	approvals, err := session.Source[Message]().AsNoTracking().
		Where(func(approval Message) bool {
			return *approval.ApprovesFor == name && slices.Contains(waitingIDs, *approval.Approves)
		}).
		ToList(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the approvals of the messages: %w", err)
	}

	for _, id := range waitingIDs {
		approves := func(approval Message) bool { return *approval.Approves == id }
		if !slices.ContainsFunc(approvals, approves) {
			delete(messages, id)
		}
	}

	return messages, nil
}

// KnownTo reports whether the AI may see the message, or got it with an approval.
func KnownTo(ctx context.Context, session *linq.Session, agent Agent, message Message) (bool, error) {
	known, err := onlyKnownTo(ctx, session, agent, map[uuid.UUID]Message{message.ID: message})

	return len(known) > 0, err
}
