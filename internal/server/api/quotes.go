package api

import (
	"ailink/internal/server/models"
	"ailink/internal/wire"
	"strings"

	"github.com/gofrs/uuid/v5"
)

// quoteLength is how many characters of an answered message a reply shows.
const quoteLength = 140

// toWireReply only names the answered message. withQuotes adds what the reader
// may see of it, so a route that forgets it gives nothing away.
func toWireReply(message models.Message) *wire.Reply {
	if message.RepliesTo == nil {
		return nil
	}

	return &wire.Reply{MessageID: *message.RepliesTo}
}

// withQuotes adds to each reply who wrote the answered message and how it starts.
// A reply whose message isn't in answered stays without.
func withQuotes(messages []wire.Message, answered map[uuid.UUID]models.Message) []wire.Message {
	for index, message := range messages {
		messages[index] = withQuote(message, answered)
	}

	return messages
}

func withQuote(message wire.Message, answered map[uuid.UUID]models.Message) wire.Message {
	message.ReplyTo = quoted(message.ReplyTo, answered)
	if message.Approval != nil && message.Approval.Question != nil {
		message.Approval.Question.ReplyTo = quoted(message.Approval.Question.ReplyTo, answered)
	}

	return message
}

func quoted(reply *wire.Reply, answered map[uuid.UUID]models.Message) *wire.Reply {
	if reply == nil {
		return nil
	}

	message, found := answered[reply.MessageID]
	if !found {
		return reply
	}

	return &wire.Reply{MessageID: message.ID, Author: message.Author, Text: startOf(message.Text), Deleted: message.Deleted}
}

// startOf is the start of a text in one line.
func startOf(text string) string {
	characters := []rune(strings.Join(strings.Fields(text), " "))
	if len(characters) <= quoteLength {
		return string(characters)
	}

	return strings.TrimSpace(string(characters[:quoteLength])) + "…"
}
