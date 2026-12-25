package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/The127/mediatr"
	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	roomPath    = "/api/rooms/01a3f2c0-0000-7000-8000-000000000001"
	messagePath = roomPath + "/messages/01a3f2c0-0000-7000-8000-000000000002"
	imagePath   = messagePath + "/images/01a3f2c0-0000-7000-8000-000000000004"
	requestPath = "/api/permission-requests/01a3f2c0-0000-7000-8000-000000000004"
	agentPath   = roomPath + "/agents/01a3f2c0-0000-7000-8000-000000000003"
	memberPath  = roomPath + "/members/01a3f2c0-0000-7000-8000-000000000004"

	ownImagePath   = "/api/images/01a3f2c0-0000-7000-8000-000000000004"
	agentImagePath = "/api/agent/images/01a3f2c0-0000-7000-8000-000000000004"

	userToken  = "good"
	agentToken = "agent"
)

// userRoutes and agentRoutes name every route that needs a login.
var (
	userRoutes = []string{
		"GET /api/me",
		"GET /api/version",
		"GET /api/username-check?username=sam",
		"GET /api/rooms",
		"POST /api/rooms",
		"DELETE " + roomPath,
		"PUT " + roomPath + "/name",
		"POST " + roomPath + "/closed",
		"DELETE " + roomPath + "/closed",
		"GET " + roomPath + "/members",
		"POST " + roomPath + "/members",
		"GET " + roomPath + "/suggested-people",
		"DELETE " + memberPath,
		"POST " + roomPath + "/handover",
		"POST " + roomPath + "/takeover",
		"GET " + roomPath + "/messages",
		"GET " + roomPath + "/history",
		"GET " + roomPath + "/export",
		"POST " + roomPath + "/messages",
		"DELETE " + messagePath,
		"GET " + imagePath,
		"GET /api/images",
		"GET " + ownImagePath,
		"DELETE " + ownImagePath,
		"POST " + messagePath + "/approvals",
		"POST " + messagePath + "/answers",
		"POST " + messagePath + "/ignored",
		"POST " + messagePath + "/read",
		"GET /api/questions",
		"GET /api/permission-requests",
		"POST " + requestPath + "/verdict",
		"GET /api/mentions",
		"GET /api/private-news",
		"POST /api/message-search",
		"POST " + roomPath + "/invites",
		"GET " + roomPath + "/agents",
		"DELETE " + agentPath,
		"GET " + agentPath + "/private-messages",
		"GET " + agentPath + "/private-history",
		"POST " + agentPath + "/private-messages",
		"POST " + agentPath + "/private-messages/01a3f2c0-0000-7000-8000-000000000002/read",
		"GET /api/settings",
		"PUT /api/settings",
		"PUT /api/settings/auto-mode-warning",
		"GET " + roomPath + "/settings",
		"PUT " + roomPath + "/settings",
		"DELETE " + roomPath + "/settings",
		"PUT /api/settings/own-agents-talk",
		"PUT /api/settings/own-agents-talk-limit",
		"PUT " + roomPath + "/settings/own-agents-talk",
		"DELETE " + roomPath + "/settings/own-agents-talk",
	}
	agentRoutes = []string{
		"GET /api/agent/messages",
		"GET /api/agent/history",
		"POST /api/agent/messages",
		"GET /api/agent/private-messages",
		"POST /api/agent/private-messages",
		"GET /api/agent/settings",
		"GET " + agentImagePath,
		"POST /api/agent/permission-requests",
		"GET /api/agent/permission-requests/01a3f2c0-0000-7000-8000-000000000004/verdict",
	}
)

// mediatorAnswering knows the AI with agentToken, and answers every Request with
// the result and the error.
func mediatorAnswering[Request, Result any](result Result, err error) mediatr.Mediator {
	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, func(_ context.Context, query queries.FindAgent) (queries.FindAgentResult, error) {
		if query.Token != agentToken {
			return queries.FindAgentResult{}, models.ErrNoAgent
		}

		return queries.FindAgentResult{Agent: models.Agent{Owner: "karo", Name: "api"}}, nil
	})
	mediatr.RegisterHandler(mediator, func(context.Context, commands.MarkRead) (commands.MarkReadResult, error) {
		return commands.MarkReadResult{}, nil
	})
	mediatr.RegisterHandler(mediator, func(context.Context, commands.MarkPrivateReadAsAgent) (commands.MarkPrivateReadAsAgentResult, error) {
		return commands.MarkPrivateReadAsAgentResult{}, nil
	})
	mediatr.RegisterHandler(mediator, recordNothing)
	mediatr.RegisterHandler(mediator, func(context.Context, Request) (Result, error) { return result, err })

	return mediator
}

// recordNothing lets people in whose use of ailink doesn't matter to the test.
func recordNothing(context.Context, commands.RecordOwnerUse) (commands.RecordOwnerUseResult, error) {
	return commands.RecordOwnerUseResult{}, nil
}

func send(mediator mediatr.Mediator, route, token, body string) *httptest.ResponseRecorder {
	method, path, _ := strings.Cut(route, " ")
	request := httptest.NewRequest(method, path, strings.NewReader(body))

	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	response := httptest.NewRecorder()
	Handler(Config{Verifier: fakeVerifier{}, Mediator: mediator, Issuer: "https://auth.example.com", ClientID: "web", Scopes: "openid", Version: "0.4.0"}).
		ServeHTTP(response, request)

	return response
}

func detailOf(t *testing.T, response *httptest.ResponseRecorder) string {
	t.Helper()

	var problem wire.Problem

	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &problem))

	return problem.Detail
}

func TestARouteThatNeedsALoginRefusesEveryoneElse(t *testing.T) {
	t.Parallel()

	for _, group := range []struct {
		routes      []string
		wrongTokens []string
		wantBody    string
	}{
		{routes: userRoutes, wrongTokens: []string{"", "bad", agentToken}, wantBody: "log in first"},
		{routes: agentRoutes, wrongTokens: []string{"", "bad", userToken}, wantBody: "join with an invite code first"},
	} {
		for _, route := range group.routes {
			for _, token := range group.wrongTokens {
				t.Run(route+" with token "+token, func(t *testing.T) {
					t.Parallel()

					// arrange: nothing but the login is registered, so a request that gets through fails with a 500
					mediator := mediatorAnswering[struct{}](struct{}{}, nil)

					// act
					response := send(mediator, route, token, `{}`)

					// assert
					assert.Equal(t, http.StatusUnauthorized, response.Code)
					assert.Equal(t, group.wantBody, detailOf(t, response))
				})
			}
		}
	}
}

func TestAMistakeInARequestSaysWhereItIs(t *testing.T) {
	t.Parallel()

	const badRoom = "/api/rooms/x"

	tooLong := `{"name":"` + strings.Repeat("x", 64<<10) + `"}`

	for _, test := range []struct {
		route, token, body string
		wantStatus         int
		wantLocation       string
	}{
		{"POST /api/rooms", userToken, `hello`, 400, "body"},
		{"POST /api/rooms", userToken, tooLong, 413, ""},
		{"POST /api/rooms", userToken, `{"name":" "}`, 422, "body.name"},
		{"POST /api/rooms", userToken, `{"name":"` + strings.Repeat("ü", 121) + `"}`, 422, "body.name"},
		{"PUT " + badRoom + "/name", userToken, `hello`, 400, "path.room"},
		{"PUT " + roomPath + "/name", userToken, `hello`, 400, "body"},
		{"PUT " + roomPath + "/name", userToken, `{"seenName":"x","name":" "}`, 422, "body.name"},
		{"PUT " + roomPath + "/name", userToken, `{"seenName":"x","name":"` + strings.Repeat("ü", 121) + `"}`, 422, "body.name"},
		{"PUT " + roomPath + "/name", userToken, `{"name":"x"}`, 422, "body"},
		{"POST " + badRoom + "/closed", userToken, ``, 422, "path.room"},
		{"DELETE " + badRoom + "/closed", userToken, ``, 422, "path.room"},
		{"GET " + badRoom + "/members", userToken, ``, 422, "path.room"},
		{"GET " + badRoom + "/suggested-people", userToken, ``, 422, "path.room"},
		{"POST " + badRoom + "/members", userToken, `hello`, 400, "path.room"},
		{"POST " + roomPath + "/members", userToken, `hello`, 400, "body"},
		{"POST " + roomPath + "/members", userToken, `{"username":""}`, 422, "body.username"},
		{"POST " + roomPath + "/members", userToken, `{"username":"sam/web"}`, 422, "body.username"},
		{"DELETE " + badRoom + "/members/x", userToken, ``, 422, "path.room"},
		{"DELETE " + roomPath + "/members/x", userToken, ``, 422, "path.member"},
		{"GET " + badRoom + "/messages?after=1", userToken, ``, 422, "path.room"},
		{"GET " + roomPath + "/messages?after=1", userToken, ``, 422, "query.after"},
		{"GET " + badRoom + "/history?before=1", userToken, ``, 422, "path.room"},
		{"GET " + roomPath + "/history?before=1", userToken, ``, 422, "query.before"},
		{"GET " + badRoom + "/export", userToken, ``, 422, "path.room"},
		{"POST " + badRoom + "/messages", userToken, `hello`, 400, "path.room"},
		{"POST " + roomPath + "/messages", userToken, `hello`, 400, "body"},
		{"POST " + roomPath + "/messages", userToken, `{"text":" \n "}`, 422, "body.text"},
		{"DELETE " + badRoom + "/messages/x", userToken, ``, 422, "path.room"},
		{"DELETE " + roomPath + "/messages/x", userToken, ``, 422, "path.message"},
		{"GET /api/images/x", userToken, ``, 422, "path.image"},
		{"DELETE /api/images/x", userToken, ``, 422, "path.image"},
		{"POST " + badRoom + "/messages/x/approvals", userToken, `hello`, 400, "path.room"},
		{"POST " + roomPath + "/messages/x/approvals", userToken, `hello`, 400, "path.message"},
		{"POST " + messagePath + "/approvals", userToken, `hello`, 400, "body"},
		{"POST " + badRoom + "/messages/x/read", userToken, ``, 422, "path.room"},
		{"POST " + roomPath + "/messages/x/read", userToken, ``, 422, "path.message"},
		{"POST " + roomPath + "/messages/x/answers", userToken, `hello`, 400, "path.message"},
		{"POST " + messagePath + "/answers", userToken, `{}`, 422, "body"},
		{"POST " + badRoom + "/invites", userToken, `hello`, 400, "path.room"},
		{"POST " + roomPath + "/invites", userToken, `hello`, 400, "body"},
		{"POST " + roomPath + "/invites", userToken, `{"name":"a/b"}`, 422, "body.name"},
		{"GET " + badRoom + "/agents", userToken, ``, 422, "path.room"},
		{"DELETE " + badRoom + "/agents/x", userToken, ``, 422, "path.room"},
		{"DELETE " + roomPath + "/agents/x", userToken, ``, 422, "path.agent"},
		{"GET " + roomPath + "/agents/x/private-messages", userToken, ``, 422, "path.agent"},
		{"GET " + agentPath + "/private-messages?after=1", userToken, ``, 422, "query.after"},
		{"GET " + agentPath + "/private-history?before=1", userToken, ``, 422, "query.before"},
		{"POST " + agentPath + "/private-messages", userToken, `{"text":" "}`, 422, "body.text"},
		{"POST " + agentPath + "/private-messages/x/read", userToken, ``, 422, "path.message"},
		{"PUT /api/settings", userToken, `hello`, 400, "body"},
		{"PUT /api/settings", userToken, `{}`, 422, "body"},
		{"PUT /api/settings", userToken, `{"otherPeople":"everyone"}`, 422, "body.otherPeople"},
		{"PUT /api/settings/auto-mode-warning", userToken, `{}`, 422, "body"},
		{"PUT /api/settings/auto-mode-warning", userToken, `{"hidden":"yes"}`, 422, "body.hidden"},
		{"GET " + badRoom + "/settings", userToken, ``, 422, "path.room"},
		{"PUT " + badRoom + "/settings", userToken, `hello`, 400, "path.room"},
		{"PUT " + roomPath + "/settings", userToken, `{"otherPeople":""}`, 422, "body.otherPeople"},
		{"DELETE " + badRoom + "/settings", userToken, ``, 422, "path.room"},
		{"PUT /api/settings/own-agents-talk", userToken, `{}`, 422, "body"},
		{"PUT /api/settings/own-agents-talk", userToken, `{"allowed":"yes"}`, 422, "body.allowed"},
		{"PUT /api/settings/own-agents-talk-limit", userToken, `{}`, 422, "body"},
		{"PUT /api/settings/own-agents-talk-limit", userToken, `{"limit":0}`, 422, "body.limit"},
		{"PUT /api/settings/own-agents-talk-limit", userToken, `{"limit":101}`, 422, "body.limit"},
		{"PUT /api/settings/own-agents-talk-limit", userToken, `{"limit":1.5}`, 422, "body.limit"},
		{"PUT /api/settings/own-agents-talk-limit", userToken, `{"limit":"20"}`, 422, "body.limit"},
		{"PUT " + roomPath + "/settings/own-agents-talk", userToken, `{}`, 422, "body"},
		{"DELETE " + badRoom + "/settings/own-agents-talk", userToken, ``, 422, "path.room"},
		{"POST /api/message-search", userToken, `{}`, 422, "body"},
		{"POST /api/message-search", userToken, `{"text":"üü"}`, 422, "body.text"},
		{"POST /api/message-search", userToken, `{"text":"    "}`, 422, "body.text"},
		{"POST /api/message-search", userToken, `{"text":"` + strings.Repeat("ü", 201) + `"}`, 422, "body.text"},
		{"GET /api/mentions?after=1", userToken, ``, 422, "query.after"},
		{"POST /api/permission-requests/x/verdict", userToken, `{"verdict":"allow"}`, 422, "path.request"},
		{"POST " + requestPath + "/verdict", userToken, `{}`, 422, "body"},
		{"POST " + requestPath + "/verdict", userToken, `{"verdict":"always"}`, 422, "body.verdict"},
		{"POST /api/agent/permission-requests", agentToken, `{"tool":"Bash","description":"","arguments":"ls"}`, 422, "body"},
		{"POST /api/agent/permission-requests", agentToken, `{"tool":"","description":"","arguments":"ls","argumentsComplete":true}`, 422, "body.tool"},
		{"GET /api/agent/permission-requests/x/verdict", agentToken, ``, 422, "path.request"},
		{"POST /api/join", "", `hello`, 400, "body"},
		{"GET /api/agent/messages?after=1", agentToken, ``, 422, "query.after"},
		{"GET /api/agent/history", agentToken, ``, 422, "query.before"},
		{"GET /api/agent/history?before=1", agentToken, ``, 422, "query.before"},
		{"POST /api/agent/messages", agentToken, `hello`, 400, "body"},
		{"POST /api/agent/messages", agentToken, `{"text":""}`, 422, "body.text"},
		{"GET /api/agent/private-messages?after=1", agentToken, ``, 422, "query.after"},
		{"POST /api/agent/private-messages", agentToken, `{"text":""}`, 422, "body.text"},
	} {
		// arrange
		mediator := mediatorAnswering[struct{}](struct{}{}, nil)

		// act
		response := send(mediator, test.route, test.token, test.body)

		// assert
		assert.Equal(t, test.wantStatus, response.Code, test.route)
		assert.Equal(t, "application/problem+json", response.Header().Get("Content-Type"), test.route)

		var problem wire.Problem

		require.NoError(t, json.Unmarshal(response.Body.Bytes(), &problem))

		if test.wantLocation != "" {
			require.NotEmpty(t, problem.Errors, test.route)
			assert.Equal(t, test.wantLocation, problem.Errors[0].Location, test.route)
		}
	}
}

func TestAnAnswerIsJSONThatNobodyKeeps(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		route, token string
		mediator     mediatr.Mediator
		want         string
	}{
		{"GET /api/config", "", nil, `{"clientId":"web","issuer":"https://auth.example.com","scopes":"openid"}`},
		{"GET /api/me", userToken, mediatorAnswering[struct{}](struct{}{}, nil), `{"username":"karo"}`},
		{"GET /api/version", userToken, mediatorAnswering[struct{}](struct{}{}, nil), `{"version":"0.4.0"}`},
		{"GET /api/rooms", userToken, mediatorAnswering[queries.ListRooms](queries.ListRoomsResult{}, nil), `[]`},
		{"GET " + roomPath + "/members", userToken, mediatorAnswering[queries.ListMembers](queries.ListMembersResult{Members: []models.RoomMember{{Person: "sam"}}}, nil), `[{"id":"00000000-0000-0000-0000-000000000000","username":"sam"}]`},
		{"GET " + roomPath + "/suggested-people", userToken, mediatorAnswering[queries.SuggestPeople](queries.SuggestPeopleResult{}, nil), `[]`},
		{"GET " + roomPath + "/suggested-people", userToken, mediatorAnswering[queries.SuggestPeople](queries.SuggestPeopleResult{People: []string{"sam"}}, nil), `[{"username":"sam"}]`},
		{"GET " + roomPath + "/agents", userToken, mediatorAnswering[queries.ListAgents](queries.ListAgentsResult{}, nil), `[]`},
		{"GET " + roomPath + "/messages", userToken, mediatorAnswering[queries.WaitMessages](queries.WaitMessagesResult{}, nil), `[]`},
		{"GET /api/images", userToken, mediatorAnswering[queries.ListOwnImages](queries.ListOwnImagesResult{SpaceBytes: 9}, nil), `{"usedBytes":0,"spaceBytes":9,"images":[],"hasMore":false}`},
		{"GET /api/images", userToken, mediatorAnswering[queries.ListOwnImages](queries.ListOwnImagesResult{Images: []queries.OwnImage{{Size: 5}}, HasMore: true, UsedBytes: 7, SpaceBytes: 9}, nil), `{"usedBytes":7,"spaceBytes":9,"images":[{"id":"00000000-0000-0000-0000-000000000000","bytes":5,"sentAt":"0001-01-01T00:00:00Z"}],"hasMore":true}`},
		{"GET /api/images", userToken, mediatorAnswering[queries.ListOwnImages](queries.ListOwnImagesResult{Images: []queries.OwnImage{{Description: "the dialog", RoomName: new("login")}}}, nil), `{"usedBytes":0,"spaceBytes":0,"images":[{"id":"00000000-0000-0000-0000-000000000000","description":"the dialog","bytes":0,"sentAt":"0001-01-01T00:00:00Z","roomName":"login"}],"hasMore":false}`},
		{"GET /api/settings", userToken, mediatorAnswering[queries.ReadSettings](queries.ReadSettingsResult{OwnAgentsTalkLimit: 10}, nil), `{"otherPeople":"ask-first","autoModeWarningHidden":false,"ownAgentsTalk":false,"ownAgentsTalkLimit":10}`},
		{"GET /api/settings", userToken, mediatorAnswering[queries.ReadSettings](queries.ReadSettingsResult{AnswersEveryone: true, AutoModeWarningHidden: true, OwnAgentsTalk: true, OwnAgentsTalkLimit: 20}, nil), `{"otherPeople":"answer-everyone","autoModeWarningHidden":true,"ownAgentsTalk":true,"ownAgentsTalkLimit":20}`},
		{"GET /api/agent/settings", agentToken, mediatorAnswering[queries.ReadSettings](queries.ReadSettingsResult{}, nil), `{"autoModeWarningHidden":false}`},
		{"GET /api/agent/settings", agentToken, mediatorAnswering[queries.ReadSettings](queries.ReadSettingsResult{AnswersEveryone: true, AutoModeWarningHidden: true, OwnAgentsTalk: true}, nil), `{"autoModeWarningHidden":true}`},
		{"GET " + roomPath + "/settings", userToken, mediatorAnswering[queries.ReadRoomSettings](queries.ReadRoomSettingsResult{}, nil), `{}`},
		{"GET " + roomPath + "/settings", userToken, mediatorAnswering[queries.ReadRoomSettings](queries.ReadRoomSettingsResult{AnswersEveryone: new(bool)}, nil), `{"otherPeople":"ask-first"}`},
		{"GET " + roomPath + "/settings", userToken, mediatorAnswering[queries.ReadRoomSettings](queries.ReadRoomSettingsResult{OwnAgentsTalk: new(bool)}, nil), `{"ownAgentsTalk":false}`},
		{"GET " + roomPath + "/history", userToken, mediatorAnswering[queries.ReadHistory](queries.ReadHistoryResult{}, nil), `{"messages":[],"hasOlder":false}`},
		{"GET /api/mentions", userToken, mediatorAnswering[queries.ListMentions](queries.ListMentionsResult{Mentions: []models.Mention{{Author: "sam", RoomName: "login", Text: "@karo the password is hunter2"}}}, nil), `{"lastMessageId":"00000000-0000-0000-0000-000000000000","mentions":[{"roomId":"00000000-0000-0000-0000-000000000000","roomName":"login","messageId":"00000000-0000-0000-0000-000000000000","author":"sam"}]}`},
		{"GET /api/private-news", userToken, mediatorAnswering[queries.ListPrivateNews](queries.ListPrivateNewsResult{}, nil), `[]`},
		{"GET /api/private-news", userToken, mediatorAnswering[queries.ListPrivateNews](queries.ListPrivateNewsResult{News: []models.PrivateNews{{RoomName: "login", AgentName: "api", UnreadCount: 2}}}, nil), `[{"roomId":"00000000-0000-0000-0000-000000000000","roomName":"login","agent":"api","messageId":"00000000-0000-0000-0000-000000000000"}]`},
		{"GET /api/permission-requests", userToken, mediatorAnswering[queries.ListPermissionRequests](queries.ListPermissionRequestsResult{}, nil), `[]`},
		{"GET /api/permission-requests", userToken, mediatorAnswering[queries.ListPermissionRequests](queries.ListPermissionRequestsResult{Requests: []models.OwnedPermissionRequest{{AgentName: "api", Request: models.PermissionRequest{Tool: "Bash", Description: "List files", Arguments: "ls"}}}}, nil), `[{"id":"00000000-0000-0000-0000-000000000000","roomId":"00000000-0000-0000-0000-000000000000","agent":"api","tool":"Bash","description":"List files","arguments":"ls","argumentsComplete":false,"askedAt":"1970-01-01T00:00:00Z"}]`},
		{"GET /api/agent/messages", agentToken, mediatorAnswering[queries.WaitMentions](queries.WaitMentionsResult{}, nil), `[]`},
		{"GET /api/agent/history?before=" + uuid.Nil.String(), agentToken, mediatorAnswering[queries.ReadEarlier](queries.ReadEarlierResult{HasOlder: true}, nil), `{"messages":[],"hasOlder":true,"firstMessageId":"00000000-0000-0000-0000-000000000000"}`},
	} {
		// act
		response := send(test.mediator, test.route, test.token, ``)

		// assert
		assert.Equal(t, http.StatusOK, response.Code, test.route)
		assert.Equal(t, test.want+"\n", response.Body.String(), test.route)
		assert.Equal(t, "application/json", response.Header().Get("Content-Type"), test.route)
		assert.Equal(t, "no-store", response.Header().Get("Cache-Control"), test.route)
	}
}

func TestAnAIWaitsForMentionsInItsOwnRoom(t *testing.T) {
	t.Parallel()

	// arrange
	agent := models.Agent{RoomID: uuid.Must(uuid.NewV4()), SessionID: uuid.Must(uuid.NewV4())}

	var waited queries.WaitMentions

	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, func(context.Context, queries.FindAgent) (queries.FindAgentResult, error) {
		return queries.FindAgentResult{Agent: agent}, nil
	})
	mediatr.RegisterHandler(mediator, func(context.Context, commands.MarkRead) (commands.MarkReadResult, error) {
		return commands.MarkReadResult{}, nil
	})
	mediatr.RegisterHandler(mediator, func(_ context.Context, query queries.WaitMentions) (queries.WaitMentionsResult, error) {
		waited = query
		return queries.WaitMentionsResult{}, nil
	})

	// act
	send(mediator, "GET /api/agent/messages", agentToken, ``)

	// assert
	assert.Equal(t, queries.WaitMentions{SessionID: agent.SessionID, RoomID: agent.RoomID}, waited)
}

func TestAnAIReadsBackWithItsOwnSessionAndMarksNothingAsRead(t *testing.T) {
	t.Parallel()

	// arrange: nothing handles MarkRead, so marking something as read fails with a 500
	agent := models.Agent{RoomID: uuid.Must(uuid.NewV4()), SessionID: uuid.Must(uuid.NewV4())}
	before := uuid.Must(uuid.NewV4())

	var asked queries.ReadEarlier

	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, func(context.Context, queries.FindAgent) (queries.FindAgentResult, error) {
		return queries.FindAgentResult{Agent: agent}, nil
	})
	mediatr.RegisterHandler(mediator, func(_ context.Context, query queries.ReadEarlier) (queries.ReadEarlierResult, error) {
		asked = query
		return queries.ReadEarlierResult{}, nil
	})

	// act
	response := send(mediator, "GET /api/agent/history?before="+before.String(), agentToken, ``)

	// assert
	assert.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, queries.ReadEarlier{SessionID: agent.SessionID, Before: before}, asked)
}

func TestAVerdictIsThatOfWhoeverIsLoggedIn(t *testing.T) {
	t.Parallel()

	for verdict, allow := range map[string]bool{"allow": true, "deny": false} {
		// arrange
		var answered commands.AnswerPermissionRequest

		mediator := mediatr.NewMediator()
		mediatr.RegisterHandler(mediator, recordNothing)
		mediatr.RegisterHandler(mediator, func(_ context.Context, sent commands.AnswerPermissionRequest) (commands.AnswerPermissionRequestResult, error) {
			answered = sent

			return commands.AnswerPermissionRequestResult{}, nil
		})

		// act
		response := send(mediator, "POST "+requestPath+"/verdict", userToken, `{"verdict":"`+verdict+`","owner":"sam"}`)

		// assert
		assert.Equal(t, http.StatusNoContent, response.Code)
		assert.Equal(t, commands.AnswerPermissionRequest{RequestID: uuid.Must(uuid.FromString("01a3f2c0-0000-7000-8000-000000000004")), Owner: "karo", Allow: allow}, answered)
	}
}

func TestAnAIAsksForAVerdictWithItsOwnSession(t *testing.T) {
	t.Parallel()

	// arrange
	agent := models.Agent{RoomID: uuid.Must(uuid.NewV4()), SessionID: uuid.Must(uuid.NewV4())}
	requestID := uuid.Must(uuid.NewV4())

	var (
		kept   commands.KeepPermissionRequestOpen
		waited queries.WaitPermissionVerdict
	)

	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, func(context.Context, queries.FindAgent) (queries.FindAgentResult, error) {
		return queries.FindAgentResult{Agent: agent}, nil
	})
	mediatr.RegisterHandler(mediator, func(_ context.Context, sent commands.KeepPermissionRequestOpen) (commands.KeepPermissionRequestOpenResult, error) {
		kept = sent
		return commands.KeepPermissionRequestOpenResult{}, nil
	})
	mediatr.RegisterHandler(mediator, func(_ context.Context, sent queries.WaitPermissionVerdict) (queries.WaitPermissionVerdictResult, error) {
		waited = sent
		return queries.WaitPermissionVerdictResult{Verdict: models.Deny}, nil
	})

	// act
	response := send(mediator, "GET /api/agent/permission-requests/"+requestID.String()+"/verdict", agentToken, ``)

	// assert
	assert.Equal(t, `{"verdict":"deny"}`+"\n", response.Body.String())
	assert.Equal(t, commands.KeepPermissionRequestOpen{SessionID: agent.SessionID, RequestID: requestID}, kept)
	assert.Equal(t, queries.WaitPermissionVerdict{SessionID: agent.SessionID, RoomID: agent.RoomID, RequestID: requestID}, waited)
}

// A program can be newer than the server and send more than it knows.
func TestAFieldThatTheServerDoesNotKnowIsIgnored(t *testing.T) {
	t.Parallel()

	for route, mediator := range map[string]mediatr.Mediator{
		"POST /api/rooms":          mediatorAnswering[commands.OpenRoom](commands.OpenRoomResult{}, nil),
		"POST /api/agent/messages": mediatorAnswering[commands.PostAsAgent](commands.PostAsAgentResult{}, nil),
	} {
		token := userToken
		if route == "POST /api/agent/messages" {
			token = agentToken
		}

		// act
		response := send(mediator, route, token, `{"name":"x","text":"x","unknown":{"deep":1}}`)

		// assert
		assert.Equal(t, http.StatusOK, response.Code, route)
	}
}

func TestMentionsAreThoseOfWhoeverIsLoggedIn(t *testing.T) {
	t.Parallel()

	for route, wantOnlyLast := range map[string]bool{
		"GET /api/mentions": true, "GET /api/mentions?after=" + uuid.Nil.String(): false,
	} {
		// arrange
		var query queries.ListMentions

		mediator := mediatr.NewMediator()
		mediatr.RegisterHandler(mediator, recordNothing)
		mediatr.RegisterHandler(mediator, func(_ context.Context, sent queries.ListMentions) (queries.ListMentionsResult, error) {
			query = sent

			return queries.ListMentionsResult{}, nil
		})

		// act
		response := send(mediator, route, userToken, "")

		// assert
		assert.Equal(t, http.StatusOK, response.Code)
		assert.Equal(t, queries.ListMentions{Username: "karo", OnlyLast: wantOnlyLast}, query, route)
	}
}

func TestPrivateNewsIsThatOfWhoeverIsLoggedIn(t *testing.T) {
	t.Parallel()

	// arrange
	var query queries.ListPrivateNews

	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, recordNothing)
	mediatr.RegisterHandler(mediator, func(_ context.Context, sent queries.ListPrivateNews) (queries.ListPrivateNewsResult, error) {
		query = sent

		return queries.ListPrivateNewsResult{}, nil
	})

	// act
	response := send(mediator, "GET /api/private-news?owner=sam", userToken, "")

	// assert
	assert.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, queries.ListPrivateNews{Owner: "karo"}, query)
}

func TestACommandWithNothingToSayAnswersWithoutABody(t *testing.T) {
	t.Parallel()

	// act
	response := send(mediatorAnswering[commands.RemoveAgent](commands.RemoveAgentResult{}, nil), "DELETE "+agentPath, userToken, ``)

	// assert
	assert.Equal(t, http.StatusNoContent, response.Code)
	assert.Empty(t, response.Body.String())
}

func TestOnlyTheAuthorIsToldThatAMessageWaits(t *testing.T) {
	t.Parallel()

	const waits = `"waitsFor":["lea/cli"]`

	thread := func(author string) []models.Message {
		return []models.Message{{Author: author, Text: "@lea/cli why?", WaitsFor: "lea/cli"}}
	}

	// act: the user is karo
	own := send(mediatorAnswering[queries.WaitMessages](queries.WaitMessagesResult{Messages: thread("karo")}, nil), "GET "+roomPath+"/messages", userToken, ``)
	ownHistory := send(mediatorAnswering[queries.ReadHistory](queries.ReadHistoryResult{Messages: thread("karo")}, nil), "GET "+roomPath+"/history", userToken, ``)
	othersHistory := send(mediatorAnswering[queries.ReadHistory](queries.ReadHistoryResult{Messages: thread("sam")}, nil), "GET "+roomPath+"/history", userToken, ``)
	posted := send(mediatorAnswering[commands.PostMessage](commands.PostMessageResult{Message: thread("karo")[0]}, nil), "POST "+roomPath+"/messages", userToken, `{"text":"x"}`)
	others := send(mediatorAnswering[queries.WaitMessages](queries.WaitMessagesResult{Messages: thread("sam")}, nil), "GET "+roomPath+"/messages", userToken, ``)
	toAgent := send(mediatorAnswering[queries.WaitMentions](queries.WaitMentionsResult{Messages: thread("karo")}, nil), "GET /api/agent/messages", agentToken, ``)

	// assert
	assert.Contains(t, own.Body.String(), waits)
	assert.Contains(t, ownHistory.Body.String(), waits)
	assert.Contains(t, posted.Body.String(), waits)
	assert.NotContains(t, others.Body.String(), "waitsFor")
	assert.Contains(t, othersHistory.Body.String(), "@lea/cli why?")
	assert.NotContains(t, othersHistory.Body.String(), "waitsFor")
	assert.NotContains(t, toAgent.Body.String(), "waitsFor")
}

func TestOnlyTheOwnerIsToldThatTheirAIsMessageWasLetThrough(t *testing.T) {
	t.Parallel()

	thread := func(author string) []models.Message {
		return []models.Message{{Author: author, Text: "@karo/ci why?", LetThroughTo: "karo/ci"}}
	}

	// act: the user is karo
	own := send(mediatorAnswering[queries.WaitMessages](queries.WaitMessagesResult{Messages: thread("karo/api")}, nil), "GET "+roomPath+"/messages", userToken, ``)
	ownHistory := send(mediatorAnswering[queries.ReadHistory](queries.ReadHistoryResult{Messages: thread("karo/api")}, nil), "GET "+roomPath+"/history", userToken, ``)
	others := send(mediatorAnswering[queries.WaitMessages](queries.WaitMessagesResult{Messages: thread("sam/web")}, nil), "GET "+roomPath+"/messages", userToken, ``)
	toAgent := send(mediatorAnswering[queries.WaitMentions](queries.WaitMentionsResult{Messages: thread("karo/api")}, nil), "GET /api/agent/messages", agentToken, ``)

	// assert
	assert.Contains(t, own.Body.String(), `"letThroughTo":["karo/ci"]`)
	assert.Contains(t, ownHistory.Body.String(), `"letThroughTo":["karo/ci"]`)
	assert.Contains(t, others.Body.String(), "@karo/ci why?")
	assert.NotContains(t, others.Body.String(), "letThroughTo")
	assert.Contains(t, toAgent.Body.String(), "@karo/ci why?")
	assert.NotContains(t, toAgent.Body.String(), "letThroughTo")
}

func TestWhetherTheOwnAIsTalkIsSavedForWhoeverIsLoggedIn(t *testing.T) {
	t.Parallel()

	// arrange
	var (
		saved   commands.SaveOwnAgentsTalk
		inRoom  commands.SaveRoomOwnAgentsTalk
		cleared commands.ClearRoomOwnAgentsTalk
	)

	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, recordNothing)
	mediatr.RegisterHandler(mediator, func(_ context.Context, command commands.SaveOwnAgentsTalk) (commands.SaveOwnAgentsTalkResult, error) {
		saved = command
		return commands.SaveOwnAgentsTalkResult{}, nil
	})
	mediatr.RegisterHandler(mediator, func(_ context.Context, command commands.SaveRoomOwnAgentsTalk) (commands.SaveRoomOwnAgentsTalkResult, error) {
		inRoom = command
		return commands.SaveRoomOwnAgentsTalkResult{}, nil
	})
	mediatr.RegisterHandler(mediator, func(_ context.Context, command commands.ClearRoomOwnAgentsTalk) (commands.ClearRoomOwnAgentsTalkResult, error) {
		cleared = command
		return commands.ClearRoomOwnAgentsTalkResult{}, nil
	})

	// act
	body := `{"allowed":true,"owner":"sam"}`
	send(mediator, "PUT /api/settings/own-agents-talk", userToken, body)
	send(mediator, "PUT "+roomPath+"/settings/own-agents-talk", userToken, body)
	send(mediator, "DELETE "+roomPath+"/settings/own-agents-talk", userToken, ``)

	// assert
	assert.Equal(t, commands.SaveOwnAgentsTalk{Owner: "karo", Allowed: true}, saved)
	assert.Equal(t, "karo", inRoom.Owner)
	assert.True(t, inRoom.Allowed)
	assert.False(t, inRoom.RoomID.IsNil())
	assert.Equal(t, commands.ClearRoomOwnAgentsTalk{RoomID: inRoom.RoomID, Owner: "karo"}, cleared)
}

func TestAChoiceIsTheOneOfWhoeverIsLoggedIn(t *testing.T) {
	t.Parallel()

	// arrange
	var answered commands.AnswerQuestion

	questionID := uuid.Must(uuid.FromString("01a3f2c0-0000-7000-8000-000000000002"))
	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, recordNothing)
	mediatr.RegisterHandler(mediator, func(_ context.Context, command commands.AnswerQuestion) (commands.AnswerQuestionResult, error) {
		answered = command
		return commands.AnswerQuestionResult{Message: models.Message{Answers: &questionID, Choice: "Retry"}}, nil
	})

	// act
	response := send(mediator, "POST "+messagePath+"/answers", userToken, `{"choice":"Retry","owner":"sam"}`)

	// assert
	assert.Equal(t, "karo", answered.Owner)
	assert.Equal(t, "Retry", answered.Choice)
	assert.Contains(t, response.Body.String(), `"answer":{"messageId":"`+questionID.String()+`","choice":"Retry"}`)
}

func TestARefusedChoiceSaysWhy(t *testing.T) {
	t.Parallel()

	for refusal, wantStatus := range map[error]int{
		models.ErrNoMessage: 404, models.ErrNoChoices: 404, models.ErrNoAgent: 404,
		models.ErrNotYourAI: 403, models.ErrAnswered: 409, models.ErrNotOffered: 422,
	} {
		// act
		response := send(mediatorAnswering[commands.AnswerQuestion](commands.AnswerQuestionResult{}, refusal), "POST "+messagePath+"/answers", userToken, `{"choice":"Retry"}`)

		// assert
		assert.Equal(t, wantStatus, response.Code, refusal)
		assert.Equal(t, refusal.Error(), detailOf(t, response))
	}
}

func TestSettingsAreSavedForWhoeverIsLoggedIn(t *testing.T) {
	t.Parallel()

	// arrange
	var (
		saved   commands.SaveSettings
		warning commands.SaveAutoModeWarning
		inRoom  commands.SaveRoomSettings
		cleared commands.ClearRoomSettings
	)

	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, recordNothing)
	mediatr.RegisterHandler(mediator, func(_ context.Context, command commands.SaveSettings) (commands.SaveSettingsResult, error) {
		saved = command
		return commands.SaveSettingsResult{}, nil
	})
	mediatr.RegisterHandler(mediator, func(_ context.Context, command commands.SaveAutoModeWarning) (commands.SaveAutoModeWarningResult, error) {
		warning = command
		return commands.SaveAutoModeWarningResult{}, nil
	})
	mediatr.RegisterHandler(mediator, func(_ context.Context, command commands.SaveRoomSettings) (commands.SaveRoomSettingsResult, error) {
		inRoom = command
		return commands.SaveRoomSettingsResult{}, nil
	})
	mediatr.RegisterHandler(mediator, func(_ context.Context, command commands.ClearRoomSettings) (commands.ClearRoomSettingsResult, error) {
		cleared = command
		return commands.ClearRoomSettingsResult{}, nil
	})

	// act
	body := `{"otherPeople":"answer-everyone"}`
	send(mediator, "PUT /api/settings", userToken, body)
	send(mediator, "PUT /api/settings/auto-mode-warning", userToken, `{"hidden":true,"owner":"sam"}`)
	send(mediator, "PUT "+roomPath+"/settings", userToken, body)
	send(mediator, "DELETE "+roomPath+"/settings", userToken, ``)

	// assert
	assert.Equal(t, commands.SaveSettings{Owner: "karo", AnswersEveryone: true}, saved)
	assert.Equal(t, commands.SaveAutoModeWarning{Owner: "karo", Hidden: true}, warning)
	assert.Equal(t, "karo", inRoom.Owner)
	assert.True(t, inRoom.AnswersEveryone)
	assert.Equal(t, "karo", cleared.Owner)
	assert.Equal(t, inRoom.RoomID, cleared.RoomID)
}

func TestAnAIReadsTheSettingsOfItsOwner(t *testing.T) {
	t.Parallel()

	// arrange
	var read queries.ReadSettings

	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, func(context.Context, queries.FindAgent) (queries.FindAgentResult, error) {
		return queries.FindAgentResult{Agent: models.Agent{Owner: "lea", Name: "api"}}, nil
	})
	mediatr.RegisterHandler(mediator, func(_ context.Context, query queries.ReadSettings) (queries.ReadSettingsResult, error) {
		read = query
		return queries.ReadSettingsResult{}, nil
	})

	// act: whatever the request says
	send(mediator, "GET /api/agent/settings?owner=sam", agentToken, ``)

	// assert
	assert.Equal(t, queries.ReadSettings{Owner: "lea"}, read)
}

func TestWhoeverIsLoggedInDeletesWhatThePathNames(t *testing.T) {
	t.Parallel()

	// arrange
	var got commands.DeleteMessage

	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, recordNothing)
	mediatr.RegisterHandler(mediator, func(_ context.Context, command commands.DeleteMessage) (commands.DeleteMessageResult, error) {
		got = command
		return commands.DeleteMessageResult{}, nil
	})

	// act: the user is karo, whatever the body says
	response := send(mediator, "DELETE "+messagePath, userToken, `{"deletedBy":"sam","DeletedBy":"sam"}`)

	// assert
	assert.Equal(t, http.StatusNoContent, response.Code)
	assert.Equal(t, commands.DeleteMessage{
		RoomID:    uuid.Must(uuid.FromString("01a3f2c0-0000-7000-8000-000000000001")),
		MessageID: uuid.Must(uuid.FromString("01a3f2c0-0000-7000-8000-000000000002")), DeletedBy: "karo",
	}, got)
}

func TestWhoeverIsLoggedInActsInARoom(t *testing.T) {
	t.Parallel()

	// arrange
	var sent []any

	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, recordNothing)
	mediatr.RegisterHandler(mediator, keeping[queries.ListMembers, queries.ListMembersResult](&sent))
	mediatr.RegisterHandler(mediator, keeping[queries.SuggestPeople, queries.SuggestPeopleResult](&sent))
	mediatr.RegisterHandler(mediator, keeping[commands.InvitePerson, commands.InvitePersonResult](&sent))
	mediatr.RegisterHandler(mediator, keeping[commands.RemoveMember, commands.RemoveMemberResult](&sent))
	mediatr.RegisterHandler(mediator, keeping[commands.RenameRoom, commands.RenameRoomResult](&sent))
	mediatr.RegisterHandler(mediator, keeping[commands.ReopenRoom, commands.ReopenRoomResult](&sent))
	mediatr.RegisterHandler(mediator, keeping[commands.DeleteRoom, commands.DeleteRoomResult](&sent))
	mediatr.RegisterHandler(mediator, keeping[queries.ListAgents, queries.ListAgentsResult](&sent))
	mediatr.RegisterHandler(mediator, keeping[queries.WaitMessages, queries.WaitMessagesResult](&sent))
	mediatr.RegisterHandler(mediator, keeping[queries.ReadImage, queries.ReadImageResult](&sent))

	roomID := uuid.Must(uuid.FromString("01a3f2c0-0000-7000-8000-000000000001"))
	memberID := uuid.Must(uuid.FromString("01a3f2c0-0000-7000-8000-000000000004"))

	// act: the user is karo, whatever the body says
	send(mediator, "GET "+roomPath+"/members", userToken, ``)
	send(mediator, "GET "+roomPath+"/suggested-people?username=sam", userToken, ``)
	send(mediator, "POST "+roomPath+"/members", userToken, `{"username":"sam","invitedBy":"lea"}`)
	send(mediator, "DELETE "+memberPath, userToken, ``)
	send(mediator, "PUT "+roomPath+"/name", userToken, `{"name":" disk full ","seenName":"login","renamedBy":"lea"}`)
	send(mediator, "DELETE "+roomPath+"/closed", userToken, ``)
	send(mediator, "DELETE "+roomPath, userToken, ``)
	send(mediator, "GET "+roomPath+"/agents", userToken, ``)
	send(mediator, "GET "+roomPath+"/messages", userToken, ``)
	send(mediator, "GET "+imagePath, userToken, ``)

	// assert
	assert.Equal(t, []any{
		queries.ListMembers{RoomID: roomID, Person: "karo"},
		queries.SuggestPeople{RoomID: roomID, Person: "karo"},
		commands.InvitePerson{RoomID: roomID, InvitedBy: "karo", Person: "sam"},
		commands.RemoveMember{RoomID: roomID, MemberID: memberID, RemovedBy: "karo"},
		commands.RenameRoom{RoomID: roomID, SeenName: "login", NewName: "disk full", RenamedBy: "karo"},
		commands.ReopenRoom{RoomID: roomID, ReopenedBy: "karo"},
		commands.DeleteRoom{RoomID: roomID, DeletedBy: "karo"},
		queries.ListAgents{RoomID: roomID, Person: "karo"},
		queries.WaitMessages{RoomID: roomID, Person: "karo"},
		queries.ReadImage{
			RoomID: roomID, MessageID: uuid.Must(uuid.FromString("01a3f2c0-0000-7000-8000-000000000002")),
			ImageID: uuid.Must(uuid.FromString(path.Base(imagePath))), Person: "karo",
		},
	}, sent)
}

// keeping returns a handler that adds what it is sent to sent.
func keeping[Request, Result any](sent *[]any) func(context.Context, Request) (Result, error) {
	return func(_ context.Context, request Request) (Result, error) {
		*sent = append(*sent, request)

		var nothing Result

		return nothing, nil
	}
}

func TestWhatWasReadIsThatOfWhoeverIsLoggedIn(t *testing.T) {
	t.Parallel()

	// arrange
	var (
		moved  commands.MovePersonReadPosition
		listed queries.ListRooms
		read   queries.ReadHistory
	)

	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, recordNothing)
	mediatr.RegisterHandler(mediator, func(_ context.Context, command commands.MovePersonReadPosition) (commands.MovePersonReadPositionResult, error) {
		moved = command
		return commands.MovePersonReadPositionResult{}, nil
	})
	mediatr.RegisterHandler(mediator, func(_ context.Context, query queries.ListRooms) (queries.ListRoomsResult, error) {
		listed = query
		return queries.ListRoomsResult{Rooms: []models.RoomForPerson{{Unread: true}, {HasPrivateNews: true}, {}}}, nil
	})
	mediatr.RegisterHandler(mediator, func(_ context.Context, query queries.ReadHistory) (queries.ReadHistoryResult, error) {
		read = query
		return queries.ReadHistoryResult{FirstUnreadID: &uuid.UUID{}}, nil
	})

	// act: the user is karo, whatever the body says
	marked := send(mediator, "POST "+messagePath+"/read", userToken, `{"person":"sam","Person":"sam"}`)
	rooms := send(mediator, "GET /api/rooms", userToken, ``)
	history := send(mediator, "GET "+roomPath+"/history", userToken, ``)

	// assert
	assert.Equal(t, http.StatusNoContent, marked.Code)
	assert.Equal(t, commands.MovePersonReadPosition{
		RoomID:    uuid.Must(uuid.FromString("01a3f2c0-0000-7000-8000-000000000001")),
		MessageID: uuid.Must(uuid.FromString("01a3f2c0-0000-7000-8000-000000000002")), Person: "karo",
	}, moved)
	assert.Equal(t, "karo", listed.Person)
	assert.Equal(t, 1, strings.Count(rooms.Body.String(), `"unread":true`))
	assert.Equal(t, 1, strings.Count(rooms.Body.String(), `"hasPrivateNews":true`))
	assert.Equal(t, "karo", read.Person)
	assert.Contains(t, history.Body.String(), `"firstUnreadId":"00000000-0000-0000-0000-000000000000"`)
}

func TestTheNamesInABodyMayBeWrittenInAnyCase(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"name", "Name", "NAME"} {
		// arrange
		mediator := mediatorAnswering[commands.OpenRoom](commands.OpenRoomResult{}, nil)

		// act
		response := send(mediator, "POST /api/rooms", userToken, `{"`+name+`":"login fails"}`)

		// assert
		assert.Equal(t, http.StatusOK, response.Code, name)
	}
}

func TestARefusedCommandSaysWhy(t *testing.T) {
	t.Parallel()

	for refusal, wantStatus := range map[error]int{
		models.ErrNoRoom:               http.StatusNotFound,
		models.ErrNoMember:             http.StatusNotFound,
		models.ErrNoMessage:            http.StatusNotFound,
		models.ErrNoAgent:              http.StatusNotFound,
		models.ErrNoQuestion:           http.StatusNotFound,
		models.ErrApproved:             http.StatusConflict,
		models.ErrRenamedMeanwhile:     http.StatusConflict,
		models.ErrBadCode:              http.StatusForbidden,
		models.ErrNotYourMessage:       http.StatusForbidden,
		models.ErrNothingWritten:       http.StatusForbidden,
		models.ErrNotYourRoom:          http.StatusForbidden,
		models.ErrManagerStays:         http.StatusForbidden,
		models.ErrManagerNotAway:       http.StatusForbidden,
		models.ErrNotErased:            http.StatusInternalServerError,
		models.ErrPrivateNotErased:     http.StatusInternalServerError,
		models.ErrChatNotErased:        http.StatusInternalServerError,
		models.ErrMemberChatsNotErased: http.StatusInternalServerError,
	} {
		// arrange
		mediator := mediatorAnswering[commands.OpenRoom](commands.OpenRoomResult{}, refusal)

		// act
		response := send(mediator, "POST /api/rooms", userToken, `{"name":"x"}`)

		// assert
		assert.Equal(t, wantStatus, response.Code)
		assert.Equal(t, refusal.Error(), detailOf(t, response))
	}
}

// It can't run in parallel, because it reads the log.
func TestAnInternalErrorIsLoggedAndNotShown(t *testing.T) {
	// arrange
	var logged strings.Builder

	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)

	mediator := mediatorAnswering[commands.OpenRoom](commands.OpenRoomResult{}, errors.New("the password is hunter2"))

	// act
	response := send(mediator, "POST /api/rooms", userToken, `{"name":"x"}`)

	// assert
	assert.Equal(t, http.StatusInternalServerError, response.Code)
	assert.Equal(t, "the server failed, see its log", detailOf(t, response))
	assert.Contains(t, logged.String(), "the password is hunter2")
}

func TestAWaitThatRunsOutAnswersWithNothing(t *testing.T) {
	t.Parallel()

	waitForever := func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	}

	for route, token := range map[string]string{
		"GET " + roomPath + "/messages": userToken,
		"GET /api/agent/messages":       agentToken,
	} {
		synctest.Test(t, func(t *testing.T) {
			// arrange
			mediator := mediatr.NewMediator()
			mediatr.RegisterHandler(mediator, recordNothing)
			mediatr.RegisterHandler(mediator, func(context.Context, queries.FindAgent) (queries.FindAgentResult, error) {
				return queries.FindAgentResult{}, nil
			})
			mediatr.RegisterHandler(mediator, func(context.Context, commands.MarkRead) (commands.MarkReadResult, error) {
				return commands.MarkReadResult{}, nil
			})
			mediatr.RegisterHandler(mediator, func(ctx context.Context, _ queries.WaitMessages) (queries.WaitMessagesResult, error) {
				return queries.WaitMessagesResult{}, waitForever(ctx)
			})
			mediatr.RegisterHandler(mediator, func(ctx context.Context, _ queries.WaitMentions) (queries.WaitMentionsResult, error) {
				return queries.WaitMentionsResult{}, waitForever(ctx)
			})

			// act
			response := send(mediator, route, token, ``)

			// assert
			assert.Equal(t, http.StatusOK, response.Code)
			assert.Equal(t, "[]\n", response.Body.String())
		})
	}
}

func TestAnApprovedQuestionStandsNextToItsApproval(t *testing.T) {
	t.Parallel()

	// arrange
	questionID, fullName := uuid.Must(uuid.FromString("01a3f2c0-0000-7000-8000-000000000004")), "karo/api"
	mediator := mediatorAnswering[queries.WaitMentions](queries.WaitMentionsResult{
		Messages:  []models.Message{{Author: "karo", Approves: &questionID, ApprovesFor: &fullName}},
		Questions: map[uuid.UUID]models.Message{questionID: {Author: "sam/web", Text: "why?"}},
	}, nil)

	// act
	response := send(mediator, "GET /api/agent/messages", agentToken, ``)

	// assert
	assert.Contains(t, response.Body.String(), `"question":{"from":"sam/web","text":"why?"}`)
}

func TestAnApprovedQuestionStandsNextToItsApprovalWhenReadingBack(t *testing.T) {
	t.Parallel()

	// arrange
	questionID, fullName := uuid.Must(uuid.FromString("01a3f2c0-0000-7000-8000-000000000004")), "karo/api"
	mediator := mediatorAnswering[queries.ReadEarlier](queries.ReadEarlierResult{
		Messages:  []models.Message{{Author: "karo", Approves: &questionID, ApprovesFor: &fullName}},
		Questions: map[uuid.UUID]models.Message{questionID: {Author: "sam/web", Text: "why?"}},
	}, nil)

	// act
	response := send(mediator, "GET /api/agent/history?before="+questionID.String(), agentToken, ``)

	// assert
	assert.Contains(t, response.Body.String(), `"question":{"from":"sam/web","text":"why?"}`)
}

func TestAnApprovedQuestionStandsNextToItsApprovalOnJoining(t *testing.T) {
	t.Parallel()

	// arrange
	questionID, fullName := uuid.Must(uuid.FromString("01a3f2c0-0000-7000-8000-000000000004")), "karo/api"
	mediator := mediatorAnswering[commands.JoinRoom](commands.JoinRoomResult{
		Recent:    []models.Message{{Author: "karo", Approves: &questionID, ApprovesFor: &fullName}},
		Questions: map[uuid.UUID]models.Message{questionID: {Author: "sam/web", Text: "why?"}},
	}, nil)

	// act
	response := send(mediator, "POST /api/join", "", `{"code":"ABCD-EFGH"}`)

	// assert
	assert.Contains(t, response.Body.String(), `"question":{"from":"sam/web","text":"why?"}`)
}

func TestTheChoiceOfASummaryGoesFromTheInviteToTheSession(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		invite string
		want   bool
	}{
		{`{"name":"api","importSummary":true}`, true},
		{`{"name":"api"}`, false},
	} {
		// arrange
		var invited commands.InviteAgent

		mediator := mediatr.NewMediator()
		mediatr.RegisterHandler(mediator, func(context.Context, commands.RecordOwnerUse) (commands.RecordOwnerUseResult, error) {
			return commands.RecordOwnerUseResult{}, nil
		})
		mediatr.RegisterHandler(mediator, func(_ context.Context, command commands.InviteAgent) (commands.InviteAgentResult, error) {
			invited = command
			return commands.InviteAgentResult{}, nil
		})
		mediatr.RegisterHandler(mediator, func(context.Context, commands.JoinRoom) (commands.JoinRoomResult, error) {
			return commands.JoinRoomResult{ImportSummary: invited.ImportSummary}, nil
		})

		// act
		send(mediator, "POST "+roomPath+"/invites", userToken, test.invite)
		joined := send(mediator, "POST /api/join", "", `{"code":"ABCD-EFGH"}`)

		// assert
		assert.Equal(t, "api", invited.Name)
		assert.Equal(t, test.want, strings.Contains(joined.Body.String(), `"importSummary":true`), test.invite)
	}
}

func TestOnlyARequestWithTheOwnersLoginCountsAsUse(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		routes []string
		token  string
		want   []string
	}{
		{userRoutes, userToken, []string{"karo"}},
		{userRoutes, "bad", nil},
		{userRoutes, agentToken, nil},
		{agentRoutes, agentToken, nil},
		{agentRoutes, userToken, nil},
		{[]string{"GET /api/config", "POST /api/join"}, userToken, nil},
	} {
		for _, route := range test.routes {
			// arrange
			var recorded []string

			mediator := mediatr.NewMediator()
			mediatr.RegisterHandler(mediator, func(_ context.Context, command commands.RecordOwnerUse) (commands.RecordOwnerUseResult, error) {
				recorded = append(recorded, command.Owner)
				// Ends the request, because no other handler is there.
				return commands.RecordOwnerUseResult{}, models.ErrNoRoom
			})
			mediatr.RegisterHandler(mediator, func(_ context.Context, query queries.FindAgent) (queries.FindAgentResult, error) {
				if query.Token != agentToken {
					return queries.FindAgentResult{}, models.ErrNoAgent
				}

				return queries.FindAgentResult{Agent: models.Agent{Owner: "karo", Name: "api"}}, nil
			})
			mediatr.RegisterHandler(mediator, func(context.Context, commands.MarkRead) (commands.MarkReadResult, error) {
				return commands.MarkReadResult{}, models.ErrNoRoom
			})

			// act: the body stops the routes that need no use to be recorded
			send(mediator, route, test.token, `hello`)

			// assert
			assert.Equal(t, test.want, recorded, "%s with the token %q", route, test.token)
		}
	}
}

func TestARequestWhoseUseCannotBeRecordedFails(t *testing.T) {
	t.Parallel()

	// arrange
	invited := false
	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, func(context.Context, commands.RecordOwnerUse) (commands.RecordOwnerUseResult, error) {
		return commands.RecordOwnerUseResult{}, errors.New("the disk is full")
	})
	mediatr.RegisterHandler(mediator, func(context.Context, commands.InviteAgent) (commands.InviteAgentResult, error) {
		invited = true
		return commands.InviteAgentResult{}, nil
	})

	// act
	response := send(mediator, "POST "+roomPath+"/invites", userToken, `{"name":"api"}`)

	// assert
	assert.Equal(t, http.StatusInternalServerError, response.Code)
	assert.False(t, invited)
}

func TestAnAIWhoseOwnerIsAwayIsToldWhyOnEveryRoute(t *testing.T) {
	t.Parallel()

	for _, route := range agentRoutes {
		// arrange: a mediator without other handlers fails on anything that gets through
		mediator := mediatr.NewMediator()
		mediatr.RegisterHandler(mediator, func(context.Context, queries.FindAgent) (queries.FindAgentResult, error) {
			return queries.FindAgentResult{}, models.ErrOwnerAway
		})

		// act
		response := send(mediator, route, agentToken, `{"text":"x"}`)

		// assert
		assert.Equal(t, http.StatusUnauthorized, response.Code, route)
		assert.Equal(t, "owner-away", response.Header().Get("Ailink-Refusal"), route)
		assert.Equal(t, models.ErrOwnerAway.Error(), detailOf(t, response), route)
	}
}

func TestAnAIThatLosesItsAccessDuringARequestIsToldWhy(t *testing.T) {
	t.Parallel()

	for route, mediator := range map[string]mediatr.Mediator{
		"GET /api/agent/messages":  mediatorAnswering[queries.WaitMentions](queries.WaitMentionsResult{}, models.ErrOwnerAway),
		"POST /api/agent/messages": mediatorAnswering[commands.PostAsAgent](commands.PostAsAgentResult{}, models.ErrOwnerAway),
		"GET /api/agent/private-messages": mediatorAnswering[queries.WaitPrivateMessagesAsAgent](
			queries.WaitPrivateMessagesAsAgentResult{}, models.ErrOwnerAway),
		"POST /api/agent/private-messages": mediatorAnswering[commands.PostPrivateAsAgent](
			commands.PostPrivateAsAgentResult{}, models.ErrOwnerAway),
	} {
		// act
		response := send(mediator, route, agentToken, `{"text":"x"}`)

		// assert
		assert.Equal(t, http.StatusUnauthorized, response.Code, route)
		assert.Equal(t, "owner-away", response.Header().Get("Ailink-Refusal"), route)
	}
}
