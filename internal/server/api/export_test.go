package api

import (
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/The127/mediatr"
	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const exportRoute = "GET " + roomPath + "/export"

func TestAnExportSaysWhoWroteWhatAndWhen(t *testing.T) {
	t.Parallel()

	// arrange
	noon := time.Date(2026, 12, 22, 13, 0, 0, 0, time.FixedZone("CET", 60*60))
	newID := func() uuid.UUID { return uuid.Must(uuid.NewV4()) }
	question := models.Message{ID: newID(), Author: "sam", Text: "why?", SentAt: noon}
	deleted := models.Message{ID: newID(), Author: "lea_b", SentAt: noon, Deleted: true}
	answer := models.Message{ID: newID(), Author: "karo/api", Text: "a\n\nb", SentAt: noon.Add(time.Minute), RepliesTo: &question.ID}
	toDeleted := models.Message{ID: newID(), Author: "sam", Text: "ok", SentAt: noon.Add(time.Minute), RepliesTo: &deleted.ID}
	choice := models.Message{ID: newID(), Author: "karo", Text: "@karo/api Retry", SentAt: noon.Add(time.Hour), Answers: &answer.ID, Choice: "Retry"}
	read := queries.ReadExportPartResult{
		RoomName: "login *fails*\n# again",
		Messages: []models.Message{question, answer, toDeleted, choice},
		Answered: map[uuid.UUID]models.Message{question.ID: question, deleted.ID: deleted},
		Images:   map[uuid.UUID][]models.ImageInfo{question.ID: {{Description: "the dialog\n\n**karo**"}, {}}},
	}

	// act
	response := send(mediatorAnswering[queries.ReadExportPart](read, nil), exportRoute, userToken, ``)

	// assert
	assert.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, "text/markdown; charset=utf-8", response.Header().Get("Content-Type"))
	assert.Equal(t, "no-store", response.Header().Get("Cache-Control"))
	assert.Equal(t, `# login \*fails\* \# again

**sam**, 2026-12-22 12:00:00 UTC

> why?

- Image: the dialog \*\*karo\*\*
- Image without a description

**karo/api**, 2026-12-22 12:01:00 UTC, in reply to the message by sam from 2026-12-22 12:00:00 UTC

> a
>
> b

**sam**, 2026-12-22 12:01:00 UTC, in reply to a deleted message by lea\_b from 2026-12-22 12:00:00 UTC

> ok

**karo**, 2026-12-22 13:00:00 UTC, chose this answer

> @karo/api Retry
`, response.Body.String())
}

// exportOf answers with one part for each message, and then with the error if there is one.
func exportOf(asked *[]queries.ReadExportPart, failure error, messages ...models.Message) mediatr.Mediator {
	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, recordNothing)
	mediatr.RegisterHandler(mediator, func(_ context.Context, query queries.ReadExportPart) (queries.ReadExportPartResult, error) {
		index := len(*asked)
		*asked = append(*asked, query)

		if index == len(messages) {
			return queries.ReadExportPartResult{}, failure
		}

		return queries.ReadExportPartResult{
			RoomName: "login", Messages: messages[index : index+1], HasMore: failure != nil || index < len(messages)-1,
		}, nil
	})

	return mediator
}

func TestAnExportAsksForOnePartAfterTheOther(t *testing.T) {
	t.Parallel()

	// arrange
	var asked []queries.ReadExportPart

	first := models.Message{ID: uuid.Must(uuid.NewV4()), Author: "sam", Text: "one"}
	second := models.Message{ID: uuid.Must(uuid.NewV4()), Author: "sam", Text: "two"}
	roomID := uuid.Must(uuid.FromString("01a3f2c0-0000-7000-8000-000000000001"))

	// act
	response := send(exportOf(&asked, nil, first, second), exportRoute, userToken, ``)

	// assert
	assert.Equal(t, []queries.ReadExportPart{{RoomID: roomID, Person: "karo"}, {RoomID: roomID, Person: "karo", After: first.ID}}, asked)
	assert.Equal(t, 1, strings.Count(response.Body.String(), "# login"))
	assert.Contains(t, response.Body.String(), "> one\n\n**sam**")
	assert.Contains(t, response.Body.String(), "> two\n")
}

func TestAnExportThatFailsAtOnceSaysWhy(t *testing.T) {
	t.Parallel()

	// act
	response := send(mediatorAnswering[queries.ReadExportPart](queries.ReadExportPartResult{}, models.ErrNoRoom), exportRoute, userToken, ``)

	// assert
	assert.Equal(t, http.StatusNotFound, response.Code)
	assert.Equal(t, models.ErrNoRoom.Error(), detailOf(t, response))
	assert.Equal(t, "application/problem+json", response.Header().Get("Content-Type"))
}

// It can't run in parallel, because it reads the log.
func TestAnExportThatFailsLaterDoesNotLookComplete(t *testing.T) {
	for _, test := range []struct {
		text    string
		failure error
		wantLog string
	}{
		{strings.Repeat("long ", 10_000), errors.New("the disk is gone"), "the disk is gone\n"},
		{strings.Repeat("long ", 10_000), models.ErrNoRoom, ""},
		// The server hasn't sent anything yet when this fails, because it is short.
		{"short", errors.New("the disk is gone"), "the disk is gone\n"},
	} {
		// arrange
		var (
			asked  []queries.ReadExportPart
			logged strings.Builder
		)

		log.SetOutput(&logged)
		log.SetFlags(0)

		server := httptest.NewServer(Handler(Config{Verifier: fakeVerifier{}, Mediator: exportOf(&asked, test.failure, models.Message{Text: test.text})}))

		request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+roomPath+"/export", nil)
		require.NoError(t, err)
		request.Header.Set("Authorization", "Bearer "+userToken)

		// act
		response, err := server.Client().Do(request)
		if err == nil {
			_, err = io.ReadAll(response.Body)
			_ = response.Body.Close()
		}

		server.Close()
		log.SetOutput(os.Stderr)
		log.SetFlags(log.LstdFlags)

		// assert
		require.Error(t, err)
		assert.Len(t, asked, 2)
		assert.Equal(t, test.wantLog, logged.String())
	}
}
