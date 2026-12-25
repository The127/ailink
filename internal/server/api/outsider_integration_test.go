//go:build integration

package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"
	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// tokenIsName logs in whoever the token names.
type tokenIsName struct{}

func (tokenIsName) Username(_ context.Context, token string) (string, error) { return token, nil }

// bodies are good requests for the routes that need one, by operation. Without a
// good one a route could refuse the body before it looks at the room.
var bodies = map[string]string{
	"invitePerson":            `{"username":"lea"}`,
	"handOverRoom":            `{"memberId":"01a3f2c0-0000-7000-8000-000000000001"}`,
	"postMessage":             `{"text":"let me in","images":[{"content":"` + base64.StdEncoding.EncodeToString(integrationtest.Picture("let me in")) + `"}]}`,
	"renameRoom":              `{"name":"let me in","seenName":"secret"}`,
	"approveQuestion":         `{"agent":"api"}`,
	"answerQuestion":          `{"choice":"Retry"}`,
	"ignoreQuestion":          `{"agent":"api"}`,
	"inviteAgent":             `{"name":"cli"}`,
	"saveRoomSettings":        `{"otherPeople":"answer-everyone"}`,
	"postPrivateMessage":      `{"text":"let me in"}`,
	"saveRoomOwnAgentsTalk":   `{"allowed":true}`,
	"answerPermissionRequest": `{"verdict":"allow"}`,
}

// This finds a new route by itself. If the route needs a body, add it to bodies.
func TestARoomDoesNotExistForSomeoneWhoIsNotInIt(t *testing.T) {
	t.Parallel()

	// arrange: everything that a path can name is there, and lea isn't in the room
	environment, err := integrationtest.New(t.Context(), t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, environment.Close()) })

	roomID, err := environment.Room(t.Context(), "secret", "sam")
	require.NoError(t, err)
	joined, err := environment.Join(t.Context(), roomID, "karo", "api")
	require.NoError(t, err)
	posted, err := environment.PostImages(t.Context(), roomID, "sam", "@karo/api why?", commands.NewImage{Content: integrationtest.Picture("secret")})
	require.NoError(t, err)

	question := posted.Message
	imageID := posted.Images[question.ID][0].ID
	sam, err := environment.Member(t.Context(), roomID, "sam")
	require.NoError(t, err)

	permissionRequestID, err := environment.AskPermission(t.Context(), joined.Agent, "secret", true)
	require.NoError(t, err)

	// A route without a room in its path gets the ID of something in the room instead.
	type targets struct{ roomID, permissionRequestID, imageID uuid.UUID }

	hiddenTargets := targets{roomID: roomID, permissionRequestID: permissionRequestID, imageID: imageID}
	missingTargets := targets{roomID: uuid.Must(uuid.NewV7()), permissionRequestID: uuid.Must(uuid.NewV7()), imageID: uuid.Must(uuid.NewV7())}
	config := Config{Verifier: tokenIsName{}, Mediator: environment.Mediator}
	handler := Handler(config)

	ask := func(operation *huma.Operation, target targets) *httptest.ResponseRecorder {
		path := strings.NewReplacer(
			"{room}", target.roomID.String(), "{message}", question.ID.String(), "{agent}", joined.Agent.ID.String(), "{member}", sam.ID.String(),
			"{image}", target.imageID.String(), "{request}", target.permissionRequestID.String(),
		).Replace(operation.Path)
		require.NotContains(t, path, "{", "the test doesn't know what to put there")

		body := bodies[operation.OperationID]
		require.Equal(t, operation.RequestBody != nil, body != "", "bodies needs one for %s", operation.OperationID)

		request := httptest.NewRequest(operation.Method, path, strings.NewReader(body))
		request.Header.Set("Authorization", "Bearer lea")

		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)

		return response
	}

	before, err := environment.ReadHistory(t.Context(), roomID, uuid.Nil)
	require.NoError(t, err)

	routeCount := 0

	for path, described := range (server{config: config}).addRoutes(chi.NewRouter()).OpenAPI().Paths {
		if !strings.Contains(path, "{") || strings.HasPrefix(path, "/api/agent/") {
			continue
		}

		for _, operation := range []*huma.Operation{described.Get, described.Put, described.Post, described.Delete} {
			if operation == nil {
				continue
			}

			routeCount++

			// act
			hidden, missing := ask(operation, hiddenTargets), ask(operation, missingTargets)

			var want error

			switch {
			case strings.Contains(path, "{room}"):
				want = models.ErrNoRoom
			case strings.Contains(path, "{image}"):
				want = models.ErrNoImage
			default:
				want = models.ErrNoPermissionRequest
			}

			// assert
			assert.Equal(t, http.StatusNotFound, hidden.Code, operation.OperationID)
			assert.Equal(t, want.Error(), detailOf(t, hidden), operation.OperationID)
			assert.Equal(t, missing.Code, hidden.Code, operation.OperationID)
			assert.Equal(t, missing.Body.String(), hidden.Body.String(), operation.OperationID)
			assert.Equal(t, missing.Header(), hidden.Header(), operation.OperationID)
		}
	}

	assert.NotZero(t, routeCount)

	after, err := environment.ReadHistory(t.Context(), roomID, uuid.Nil)
	require.NoError(t, err)
	assert.Equal(t, before, after, "a refused request changed the room")

	waiting, err := environment.PermissionRequests(t.Context(), "karo")
	require.NoError(t, err)
	assert.Len(t, waiting, 1, "a refused request answered for the owner")
}

// Someone who left still gets their own images. Everything else about the room, also
// how it goes on, has to stay out of the answers, and so have the errors.
func TestOwnImagesTellNothingElseAboutARoomThatThePersonLeft(t *testing.T) {
	t.Parallel()

	// arrange: lea and karo post an image each, then lea leaves and the room goes on
	environment, err := integrationtest.New(t.Context(), t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, environment.Close()) })

	roomID, err := environment.Room(t.Context(), "secret", "lea")
	require.NoError(t, err)

	content := integrationtest.Picture("by lea")
	posted, err := environment.PostImages(t.Context(), roomID, "lea", "the text", commands.NewImage{Content: content, Description: "mine"})
	require.NoError(t, err)
	karos, err := environment.PostImages(t.Context(), roomID, "karo", "for lea", commands.NewImage{Content: integrationtest.Picture("by karo")})
	require.NoError(t, err)

	lea, err := environment.Member(t.Context(), roomID, "lea")
	require.NoError(t, err)
	require.NoError(t, environment.RemoveMember(t.Context(), lea, "karo"))
	require.NoError(t, environment.Say(t.Context(), roomID, "karo", "lea is gone"))

	handler := Handler(Config{Verifier: tokenIsName{}, Mediator: environment.Mediator})
	ask := func(method, path string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, path, nil)
		request.Header.Set("Authorization", "Bearer lea")

		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)

		return response
	}

	imageID := posted.Images[posted.Message.ID][0].ID
	ownPath := "/api/images/" + imageID.String()
	karosPath := "/api/images/" + karos.Images[karos.Message.ID][0].ID.String()
	missingPath := "/api/images/" + uuid.Must(uuid.NewV7()).String()

	// act
	list := ask(http.MethodGet, "/api/images")
	read := ask(http.MethodGet, ownPath)
	readKaros, readMissing := ask(http.MethodGet, karosPath), ask(http.MethodGet, missingPath)
	deletedKaros, deletedMissing := ask(http.MethodDelete, karosPath), ask(http.MethodDelete, missingPath)
	deleted := ask(http.MethodDelete, ownPath)
	readAgain, deletedAgain := ask(http.MethodGet, ownPath), ask(http.MethodDelete, ownPath)

	// assert: the whole answers, so that nothing can be added to them unnoticed
	assert.Equal(t, fmt.Sprintf(
		`{"usedBytes":%d,"spaceBytes":%d,"images":[{"id":"%s","description":"mine","bytes":%d,"sentAt":"2026-12-22T12:00:00Z"}],"hasMore":false}`+"\n",
		len(content), integrationtest.ImageSpace, imageID, len(content),
	), list.Body.String())
	assert.Equal(t, content, read.Body.Bytes())
	assert.Equal(t, http.StatusNoContent, deleted.Code)
	assert.Empty(t, deleted.Body.String())

	for _, refused := range []*httptest.ResponseRecorder{readKaros, readAgain} {
		assert.Equal(t, http.StatusNotFound, refused.Code)
		assert.Equal(t, readMissing.Body.String(), refused.Body.String())
		assert.Equal(t, readMissing.Header(), refused.Header())
	}

	for _, refused := range []*httptest.ResponseRecorder{deletedKaros, deletedAgain} {
		assert.Equal(t, http.StatusNotFound, refused.Code)
		assert.Equal(t, deletedMissing.Body.String(), refused.Body.String())
		assert.Equal(t, deletedMissing.Header(), refused.Header())
	}

	history, err := environment.ReadHistory(t.Context(), roomID, uuid.Nil)
	require.NoError(t, err)
	assert.Len(t, history.Images[karos.Message.ID], 1, "karo's image is still there")
}

// These routes answer for all rooms at once.
func TestTheAnswersForAllRoomsLeaveOutARoomThatThePersonIsNotIn(t *testing.T) {
	t.Parallel()

	// arrange: sam asks lea's AI in a room of karo, and only then lea leaves
	environment, err := integrationtest.New(t.Context(), t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, environment.Close()) })

	roomID, err := environment.Room(t.Context(), "secret", "sam", "lea")
	require.NoError(t, err)
	joined, err := environment.Join(t.Context(), roomID, "lea", "api")
	require.NoError(t, err)
	permissionRequestID, err := environment.AskPermission(t.Context(), joined.Agent, "ls", true)
	require.NoError(t, err)
	question, err := environment.Post(t.Context(), roomID, "sam", "@lea @lea/api why?")
	require.NoError(t, err)

	handler := Handler(Config{Verifier: tokenIsName{}, Mediator: environment.Mediator})
	ask := func(path string) string {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.Header.Set("Authorization", "Bearer lea")

		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		require.Equal(t, http.StatusOK, response.Code)

		return response.Body.String()
	}

	require.Contains(t, ask("/api/rooms"), roomID.String())
	require.Contains(t, ask("/api/questions"), question.ID.String())
	require.Contains(t, ask("/api/mentions"), question.ID.String())
	require.Contains(t, ask("/api/permission-requests"), permissionRequestID.String())

	lea, err := environment.Member(t.Context(), roomID, "lea")
	require.NoError(t, err)
	require.NoError(t, environment.RemoveMember(t.Context(), lea, "karo"))

	for path, want := range map[string]string{
		"/api/rooms":               "[]\n",
		"/api/questions":           "[]\n",
		"/api/permission-requests": "[]\n",
		"/api/mentions":            `{"lastMessageId":"` + uuid.Nil.String() + `","mentions":[]}` + "\n",
		"/api/mentions?after=" + question.ID.String(): `{"lastMessageId":"` + uuid.Nil.String() + `","mentions":[]}` + "\n",
	} {
		// act
		answer := ask(path)

		// assert
		assert.Equal(t, want, answer, path)
	}
}
