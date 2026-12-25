//go:build integration

package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"
	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const privateText = "nobody-else-may-read-this"

// unknownID belongs to nothing.
var unknownID = uuid.Must(uuid.FromString("01a3f2c0-0000-7000-8000-000000000999"))

// outsider is someone who isn't part of the private chat.
type outsider struct {
	name, token string
	// caller is which routes they can use.
	caller string
}

// privateChatFixture is a room with karo/api, whose private chat the outsiders must
// not notice.
type privateChatFixture struct {
	environment *integrationtest.Environment
	handler     http.Handler
	roomID      uuid.UUID
	agent       models.Agent
	outsiders   []outsider
	// lastMessage is the newest one in the room.
	lastMessage models.Message
}

func newPrivateChatFixture(t *testing.T) privateChatFixture {
	t.Helper()

	ctx := t.Context()
	environment, err := integrationtest.New(ctx, t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { _ = environment.Close() })

	roomID, err := environment.Room(ctx, "login", "sam")
	require.NoError(t, err)

	join := func(owner, name string) commands.JoinRoomResult {
		joined, err := environment.Join(ctx, roomID, owner, name)
		require.NoError(t, err)

		return joined
	}

	agent, otherAgent, agentOfSam := join("karo", "api"), join("karo", "web"), join("sam", "web")

	lastMessage, err := environment.Post(ctx, roomID, "sam", "the build is red")
	require.NoError(t, err)

	return privateChatFixture{
		environment: environment,
		handler:     Handler(Config{Mediator: environment.Mediator, Verifier: tokenIsName{}, Version: "0.4.0"}),
		roomID:      roomID,
		agent:       agent.Agent,
		lastMessage: lastMessage,
		outsiders: []outsider{
			{name: "another member", token: "sam", caller: userCaller},
			{name: "someone outside the room", token: "lea", caller: userCaller},
			{name: "their AI", token: agentOfSam.Token, caller: agentCaller},
			{name: "the owner's other AI", token: otherAgent.Token, caller: agentCaller},
		},
	}
}

// talk writes in both directions, and each side reads what the other one wrote.
// Then each writes once more, so that both have something unread.
func (fixture privateChatFixture) talk(t *testing.T) (messageIDs []uuid.UUID) {
	t.Helper()

	ctx := t.Context()

	for range 2 {
		question, err := fixture.environment.SayPrivately(ctx, fixture.agent, "karo", "@sam @karo/web @sam/web "+privateText)
		require.NoError(t, err)
		answer, err := fixture.environment.SayPrivatelyAs(ctx, fixture.agent, "@sam @karo/web @sam/web "+privateText)
		require.NoError(t, err)

		if messageIDs == nil {
			require.NoError(t, fixture.environment.MarkPrivateReadAs(ctx, fixture.agent, question.ID))
			require.NoError(t, fixture.environment.MarkPrivateRead(ctx, fixture.agent, "karo", answer.ID))
		}

		messageIDs = append(messageIDs, question.ID, answer.ID)
	}

	return messageIDs
}

// send asks for the route with the IDs filled in, and with every parameter that
// some route takes.
func (fixture privateChatFixture) send(t *testing.T, caller outsider, operation *huma.Operation, agentID, messageID uuid.UUID, query string) *httptest.ResponseRecorder {
	t.Helper()

	path := strings.NewReplacer("{room}", fixture.roomID.String(), "{agent}", agentID.String(), "{message}", messageID.String(),
		"{image}", messageID.String(), "{member}", messageID.String(), "{request}", messageID.String()).Replace(operation.Path)
	body := `{"text":"hi","name":"new","agent":"api","choice":"a","otherPeople":"ask-first","autoModeWarningHidden":true,"ownAgentsTalk":true,"username":"sam",` +
		`"tool":"Bash","description":"","arguments":"ls","argumentsComplete":true,"verdict":"allow"}`

	request := httptest.NewRequestWithContext(t.Context(), operation.Method, path+query, strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer "+caller.token)

	response := httptest.NewRecorder()
	fixture.handler.ServeHTTP(response, request)

	return response
}

// routesOf finds the caller's routes by itself, also those that are added later.
func routesOf(caller string) []*huma.Operation {
	var routes []*huma.Operation

	for _, described := range (server{}).addRoutes(chi.NewRouter()).OpenAPI().Paths {
		for _, operation := range []*huma.Operation{described.Get, described.Put, described.Post, described.Patch, described.Delete} {
			if operation == nil || len(operation.Security) == 0 {
				continue
			}

			if _, allowed := operation.Security[0][caller]; allowed {
				routes = append(routes, operation)
			}
		}
	}

	return routes
}

// The time in the bubble is only for the requests that wait for news. They end
// after 25 seconds of it, at once.
func TestNobodyElseSeesASignOfAPrivateChatOnAnyRoute(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		// arrange
		fixture := newPrivateChatFixture(t)

		readAll := func() map[string]string {
			answers := map[string]string{}

			for _, caller := range fixture.outsiders {
				for _, route := range routesOf(caller.caller) {
					if route.Method != http.MethodGet {
						continue
					}

					for _, query := range []string{"", "?after=" + fixture.lastMessage.ID.String(), "?before=" + fixture.lastMessage.ID.String()} {
						response := fixture.send(t, caller, route, fixture.agent.ID, unknownID, query)
						answers[caller.name+" "+route.OperationID+query] = response.Result().Status + response.Body.String()
					}
				}
			}

			return answers
		}

		// The first round counts the AIs that ask as connected.
		readAll()

		before := readAll()

		// act
		privateIDs := fixture.talk(t)
		// The last one is something that the owner hasn't read.
		deletedID := privateIDs[len(privateIDs)-1]
		require.NoError(t, fixture.environment.DeletePrivately(t.Context(), fixture.agent, "karo", deletedID))

		after := readAll()

		// assert
		for name, answer := range after {
			assert.Equal(t, before[name], answer, name)
			assert.NotContains(t, answer, privateText, name)
		}

		for _, caller := range fixture.outsiders {
			for _, route := range routesOf(caller.caller) {
				for _, query := range []string{"", "?after=%", "?before=%"} {
					name := caller.name + " " + route.OperationID + query

					// act: the IDs of the private chat against IDs that nobody has
					known := fixture.send(t, caller, route, fixture.agent.ID, privateIDs[0], strings.ReplaceAll(query, "%", privateIDs[0].String()))
					unknown := fixture.send(t, caller, route, unknownID, unknownID, strings.ReplaceAll(query, "%", unknownID.String()))

					// assert
					assert.Equal(t, unknown.Code, known.Code, name)
					assert.NotContains(t, known.Body.String(), privateText, name)

					if known.Code >= http.StatusBadRequest {
						assert.Equal(t, unknown.Body.String(), known.Body.String(), name)
					}
				}
			}
		}

		history, err := fixture.environment.ReadPrivateHistory(t.Context(), fixture.agent, "karo", uuid.Nil)
		require.NoError(t, err)
		require.Len(t, history.Messages, len(privateIDs)+1, "nobody else changed the chat")
		assert.Equal(t, &deletedID, history.Messages[len(privateIDs)].Deletes)

		for _, message := range history.Messages[:len(privateIDs)-1] {
			assert.Contains(t, message.Text, privateText, "nobody else deleted it")
		}
	})
}

func TestAPrivateMessageWakesNobodyWhoWaitsForTheRoom(t *testing.T) {
	t.Parallel()

	// arrange
	fixture := newPrivateChatFixture(t)
	roomChanged, stopListening := fixture.environment.Hub.Listen(fixture.roomID)
	t.Cleanup(stopListening)

	// act
	fixture.talk(t)

	_, err := fixture.environment.WaitForPrivateMessagesAs(t.Context(), 5*time.Second, fixture.agent)

	// assert
	require.NoError(t, err)
	assert.Empty(t, roomChanged)
	assert.False(t, fixture.environment.Hub.Connected(fixture.agent.SessionID), "everyone in the room sees who is connected")
}

func TestOnlyTheOwnerIsToldThatAPrivateChatHasNews(t *testing.T) {
	t.Parallel()

	// arrange
	fixture := newPrivateChatFixture(t)
	fixture.talk(t)

	list := func(person string) string {
		return fixture.send(t, outsider{token: person}, &huma.Operation{Method: http.MethodGet, Path: "/api/rooms/{room}/agents"}, unknownID, unknownID, "").Body.String()
	}

	// act
	forOwner, forOther := list("karo"), list("sam")

	// assert
	assert.Equal(t, 1, strings.Count(forOwner, `"privateNews":1`))
	assert.NotContains(t, forOther, "private")
}

func TestAnAIAndItsOwnerTalkInPrivate(t *testing.T) {
	t.Parallel()

	// arrange
	fixture := newPrivateChatFixture(t)
	rejoined, err := fixture.environment.Join(t.Context(), fixture.roomID, "karo", "api")
	require.NoError(t, err)

	owner, agent := outsider{token: "karo"}, outsider{token: rejoined.Token}
	ofOwner := "/api/rooms/{room}/agents/{agent}/private-messages"
	send := func(caller outsider, method, path string) *httptest.ResponseRecorder {
		return fixture.send(t, caller, &huma.Operation{Method: method, Path: path}, fixture.agent.ID, unknownID, "")
	}

	// act
	written := send(owner, http.MethodPost, ofOwner)
	got := send(agent, http.MethodGet, "/api/agent/private-messages")
	answered := send(agent, http.MethodPost, "/api/agent/private-messages")
	read := send(owner, http.MethodGet, ofOwner)

	// assert
	assert.Equal(t, http.StatusOK, written.Code)
	assert.Contains(t, got.Body.String(), `"author":"karo"`)
	assert.Contains(t, answered.Body.String(), `"author":"karo/api"`)
	assert.Equal(t, 2, strings.Count(read.Body.String(), `"text":"hi"`))
}

func TestAPrivateMessageHasNoImages(t *testing.T) {
	t.Parallel()

	// arrange
	fixture := newPrivateChatFixture(t)
	path := "/api/rooms/" + fixture.roomID.String() + "/agents/" + fixture.agent.ID.String() + "/private-messages"
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(bodies["postMessage"]))
	request.Header.Set("Authorization", "Bearer karo")

	response := httptest.NewRecorder()

	// act
	fixture.handler.ServeHTTP(response, request)

	// assert
	assert.Equal(t, http.StatusOK, response.Code)
	assert.NotContains(t, response.Body.String(), "images")

	stored, err := fixture.environment.DB.NewSession().Source[models.Image]().CountRows(t.Context())
	require.NoError(t, err)
	assert.Zero(t, stored)
}
