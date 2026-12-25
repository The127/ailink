package api

import (
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/The127/mediatr"
	"github.com/stretchr/testify/assert"
)

func TestASearchIsThatOfWhoeverIsLoggedInAndAnswersWithExcerpts(t *testing.T) {
	t.Parallel()

	// arrange
	var searched queries.SearchMessages

	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, recordNothing)
	mediatr.RegisterHandler(mediator, func(_ context.Context, query queries.SearchMessages) (queries.SearchMessagesResult, error) {
		searched = query
		message := models.FoundMessage{RoomName: "login", Author: "sam", Text: "it says ERR_42" + strings.Repeat(".", 200)}

		return queries.SearchMessagesResult{Messages: []models.FoundMessage{message}, HasMore: true}, nil
	})

	// act
	response := send(mediator, "POST /api/message-search", userToken, `{"text":" err_42"}`)

	// assert
	assert.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, queries.SearchMessages{Person: "karo", Text: " err_42"}, searched)
	assert.JSONEq(t, `{"messages":[{"roomId":"00000000-0000-0000-0000-000000000000","roomName":"login",
		"messageId":"00000000-0000-0000-0000-000000000000","author":"sam","sentAt":"0001-01-01T00:00:00Z",
		"excerpt":"it says ERR_42`+strings.Repeat(".", 120)+`…"}],"hasMore":true}`, response.Body.String())
}

func TestASearchThatFoundNothingAnswersWithAnEmptyList(t *testing.T) {
	t.Parallel()

	// act
	response := send(mediatorAnswering[queries.SearchMessages](queries.SearchMessagesResult{}, nil), "POST /api/message-search", userToken, `{"text":"zebra"}`)

	// assert
	assert.JSONEq(t, `{"messages":[],"hasMore":false}`, response.Body.String())
}
