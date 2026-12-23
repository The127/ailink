package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/The127/mediatr"
)

// longPoll is how long a request for messages stays open before it returns empty.
const longPoll = 25 * time.Second

func (apiServer server) readMessages(response http.ResponseWriter, request *http.Request, _ string) {
	roomID, ok := pathID(response, request, "room")
	if !ok {
		return
	}

	afterID, ok := afterParameter(response, request)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(request.Context(), longPoll)
	defer cancel()

	result, err := mediatr.Send[queries.WaitMessagesResult](ctx, apiServer.mediator, queries.WaitMessages{RoomID: roomID, After: afterID})
	// A reader that went away is not a failure.
	if request.Context().Err() != nil {
		return
	}

	if err != nil && !errors.Is(err, context.DeadlineExceeded) {
		writeError(response, err)
		return
	}

	writeJSON(response, toWireList(result.Messages, toWireMessage))
}

func (apiServer server) postMessage(response http.ResponseWriter, request *http.Request, username string) {
	roomID, ok := pathID(response, request, "room")
	if !ok {
		return
	}

	text, ok := readText(response, request)
	if !ok {
		return
	}

	command := commands.PostMessage{RoomID: roomID, Author: username, Text: text}

	result, err := mediatr.Send[commands.PostMessageResult](request.Context(), apiServer.mediator, command)
	if err != nil {
		writeError(response, err)
		return
	}

	writeJSON(response, toWireMessage(result.Message))
}

func (apiServer server) approveQuestion(response http.ResponseWriter, request *http.Request, username string) {
	roomID, ok := pathID(response, request, "room")
	if !ok {
		return
	}

	messageID, ok := pathID(response, request, "message")
	if !ok {
		return
	}

	var input wire.ApproveQuestion
	if !readJSON(response, request, &input) {
		return
	}

	command := commands.ApproveQuestion{RoomID: roomID, MessageID: messageID, Owner: username, AgentName: input.Agent}

	result, err := mediatr.Send[commands.ApproveQuestionResult](request.Context(), apiServer.mediator, command)
	if err != nil {
		writeError(response, err)
		return
	}

	writeJSON(response, toWireMessage(result.Message))
}
