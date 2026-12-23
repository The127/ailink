package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"context"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/The127/mediatr"
	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
)

const (
	roomPath    = "/api/rooms/01a3f2c0-0000-7000-8000-000000000001"
	messagePath = roomPath + "/messages/01a3f2c0-0000-7000-8000-000000000002"
	agentPath   = roomPath + "/agents/01a3f2c0-0000-7000-8000-000000000003"

	userToken  = "good"
	agentToken = "agent"
)

// userRoutes and agentRoutes name every route that needs a login.
var (
	userRoutes = []string{
		"GET /api/me",
		"GET /api/version",
		"GET /api/rooms",
		"POST /api/rooms",
		"POST " + roomPath + "/closed",
		"DELETE " + roomPath + "/closed",
		"GET " + roomPath + "/messages",
		"GET " + roomPath + "/history",
		"POST " + roomPath + "/messages",
		"DELETE " + messagePath,
		"POST " + messagePath + "/approvals",
		"POST " + messagePath + "/ignored",
		"GET /api/questions",
		"GET /api/mentions",
		"POST " + roomPath + "/invites",
		"GET " + roomPath + "/agents",
		"DELETE " + agentPath,
		"GET /api/settings",
		"PUT /api/settings",
		"GET " + roomPath + "/settings",
		"PUT " + roomPath + "/settings",
		"DELETE " + roomPath + "/settings",
	}
	agentRoutes = []string{
		"GET /api/agent/messages",
		"POST /api/agent/messages",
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

func TestARouteThatNeedsALoginRefusesEveryoneElse(t *testing.T) {
	t.Parallel()

	for _, group := range []struct {
		routes      []string
		wrongTokens []string
		wantBody    string
	}{
		{routes: userRoutes, wrongTokens: []string{"", "bad", agentToken}, wantBody: "log in first\n"},
		{routes: agentRoutes, wrongTokens: []string{"", "bad", userToken}, wantBody: "join with an invite code first\n"},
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
					assert.Equal(t, group.wantBody, response.Body.String())
				})
			}
		}
	}
}

func TestTheFirstMistakeInARequestIsReported(t *testing.T) {
	t.Parallel()

	const (
		badRoom   = "/api/rooms/x"
		noJSON    = "send JSON of up to 64 KiB\n"
		noRoomID  = "the room in the path is not an ID\n"
		noText    = "write something\n"
		noAfterID = "the after parameter is not an ID\n"
		noName    = "give the room a name of up to 120 characters\n"
		noChoice  = "set otherPeople to ask-first or answer-everyone\n"
		noAIName  = "name it with up to 20 small letters, digits and hyphens\n"
	)

	tooLong := `{"name":"` + strings.Repeat("x", 64<<10) + `"}`

	for _, test := range []struct{ route, token, body, want string }{
		{"POST /api/rooms", userToken, `hello`, noJSON},
		{"POST /api/rooms", userToken, tooLong, noJSON},
		{"POST /api/rooms", userToken, `{"name":" "}`, noName},
		{"POST /api/rooms", userToken, `{"name":"` + strings.Repeat("ü", 121) + `"}`, noName},
		{"POST " + badRoom + "/closed", userToken, ``, noRoomID},
		{"DELETE " + badRoom + "/closed", userToken, ``, noRoomID},
		{"GET " + badRoom + "/messages?after=1", userToken, ``, noRoomID},
		{"GET " + roomPath + "/messages?after=1", userToken, ``, noAfterID},
		{"GET " + badRoom + "/history?before=1", userToken, ``, noRoomID},
		{"GET " + roomPath + "/history?before=1", userToken, ``, "the before parameter is not an ID\n"},
		{"POST " + badRoom + "/messages", userToken, `hello`, noRoomID},
		{"POST " + roomPath + "/messages", userToken, `hello`, noJSON},
		{"POST " + roomPath + "/messages", userToken, `{"text":" \n "}`, noText},
		{"DELETE " + badRoom + "/messages/x", userToken, ``, noRoomID},
		{"DELETE " + roomPath + "/messages/x", userToken, ``, "the message in the path is not an ID\n"},
		{"POST " + badRoom + "/messages/x/approvals", userToken, `hello`, noRoomID},
		{"POST " + roomPath + "/messages/x/approvals", userToken, `hello`, "the message in the path is not an ID\n"},
		{"POST " + messagePath + "/approvals", userToken, `hello`, noJSON},
		{"POST " + badRoom + "/invites", userToken, `hello`, noRoomID},
		{"POST " + roomPath + "/invites", userToken, `hello`, noJSON},
		{"POST " + roomPath + "/invites", userToken, `{"name":"a/b"}`, noAIName},
		{"GET " + badRoom + "/agents", userToken, ``, noRoomID},
		{"DELETE " + badRoom + "/agents/x", userToken, ``, noRoomID},
		{"DELETE " + roomPath + "/agents/x", userToken, ``, "the agent in the path is not an ID\n"},
		{"PUT /api/settings", userToken, `hello`, noJSON},
		{"PUT /api/settings", userToken, `{}`, noChoice},
		{"PUT /api/settings", userToken, `{"otherPeople":"everyone"}`, noChoice},
		{"GET " + badRoom + "/settings", userToken, ``, noRoomID},
		{"PUT " + badRoom + "/settings", userToken, `hello`, noRoomID},
		{"PUT " + roomPath + "/settings", userToken, `{"otherPeople":""}`, noChoice},
		{"DELETE " + badRoom + "/settings", userToken, ``, noRoomID},
		{"GET /api/mentions?after=1", userToken, ``, noAfterID},
		{"POST /api/join", "", `hello`, noJSON},
		{"GET /api/agent/messages?after=1", agentToken, ``, noAfterID},
		{"POST /api/agent/messages", agentToken, `hello`, noJSON},
		{"POST /api/agent/messages", agentToken, `{"text":""}`, noText},
	} {
		// arrange
		mediator := mediatorAnswering[struct{}](struct{}{}, nil)

		// act
		response := send(mediator, test.route, test.token, test.body)

		// assert
		assert.Equal(t, http.StatusBadRequest, response.Code, test.route)
		assert.Equal(t, test.want, response.Body.String(), test.route)
		assert.Equal(t, "text/plain; charset=utf-8", response.Header().Get("Content-Type"), test.route)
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
		{"GET " + roomPath + "/agents", userToken, mediatorAnswering[queries.ListAgents](queries.ListAgentsResult{}, nil), `[]`},
		{"GET " + roomPath + "/messages", userToken, mediatorAnswering[queries.WaitMessages](queries.WaitMessagesResult{}, nil), `[]`},
		{"GET /api/settings", userToken, mediatorAnswering[queries.ReadSettings](queries.ReadSettingsResult{}, nil), `{"otherPeople":"ask-first"}`},
		{"GET /api/settings", userToken, mediatorAnswering[queries.ReadSettings](queries.ReadSettingsResult{AnswersEveryone: true}, nil), `{"otherPeople":"answer-everyone"}`},
		{"GET " + roomPath + "/settings", userToken, mediatorAnswering[queries.ReadRoomSettings](queries.ReadRoomSettingsResult{}, nil), `{}`},
		{"GET " + roomPath + "/settings", userToken, mediatorAnswering[queries.ReadRoomSettings](queries.ReadRoomSettingsResult{AnswersEveryone: new(bool)}, nil), `{"otherPeople":"ask-first"}`},
		{"GET " + roomPath + "/history", userToken, mediatorAnswering[queries.ReadHistory](queries.ReadHistoryResult{}, nil), `{"messages":[],"hasOlder":false}`},
		{"GET /api/mentions", userToken, mediatorAnswering[queries.ListMentions](queries.ListMentionsResult{Mentions: []models.Mention{{Author: "sam", RoomName: "login", Text: "@karo the password is hunter2"}}}, nil), `{"lastMessageId":"00000000-0000-0000-0000-000000000000","mentions":[{"roomId":"00000000-0000-0000-0000-000000000000","roomName":"login","messageId":"00000000-0000-0000-0000-000000000000","author":"sam"}]}`},
		{"GET /api/agent/messages", agentToken, mediatorAnswering[queries.WaitMentions](queries.WaitMentionsResult{}, nil), `[]`},
		{"DELETE " + messagePath, userToken, mediatorAnswering[commands.DeleteMessage](commands.DeleteMessageResult{}, nil), `{}`},
		{"DELETE " + agentPath, userToken, mediatorAnswering[commands.RemoveAgent](commands.RemoveAgentResult{}, nil), `{}`},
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

func TestSettingsAreSavedForWhoeverIsLoggedIn(t *testing.T) {
	t.Parallel()

	// arrange
	var (
		saved   commands.SaveSettings
		inRoom  commands.SaveRoomSettings
		cleared commands.ClearRoomSettings
	)

	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, recordNothing)
	mediatr.RegisterHandler(mediator, func(_ context.Context, command commands.SaveSettings) (commands.SaveSettingsResult, error) {
		saved = command
		return commands.SaveSettingsResult{}, nil
	})
	mediatr.RegisterHandler(mediator, func(_ context.Context, command commands.SaveRoomSettings) (commands.SaveRoomSettingsResult, error) {
		inRoom = command
		return commands.SaveRoomSettingsResult{}, nil
	})
	mediatr.RegisterHandler(mediator, func(_ context.Context, command commands.ClearRoomSettings) (commands.ClearRoomSettingsResult, error) {
		cleared = command
		return commands.ClearRoomSettingsResult{}, nil
	})

	// act: the body can't name someone else
	body := `{"otherPeople":"answer-everyone","owner":"sam"}`
	send(mediator, "PUT /api/settings", userToken, body)
	send(mediator, "PUT "+roomPath+"/settings", userToken, body)
	send(mediator, "DELETE "+roomPath+"/settings", userToken, ``)

	// assert
	assert.Equal(t, commands.SaveSettings{Owner: "karo", AnswersEveryone: true}, saved)
	assert.Equal(t, "karo", inRoom.Owner)
	assert.True(t, inRoom.AnswersEveryone)
	assert.Equal(t, "karo", cleared.Owner)
	assert.Equal(t, inRoom.RoomID, cleared.RoomID)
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
	assert.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, commands.DeleteMessage{
		RoomID:    uuid.Must(uuid.FromString("01a3f2c0-0000-7000-8000-000000000001")),
		MessageID: uuid.Must(uuid.FromString("01a3f2c0-0000-7000-8000-000000000002")), DeletedBy: "karo",
	}, got)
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
		models.ErrNoRoom:         http.StatusNotFound,
		models.ErrNoMessage:      http.StatusNotFound,
		models.ErrNoAgent:        http.StatusNotFound,
		models.ErrNoQuestion:     http.StatusNotFound,
		models.ErrApproved:       http.StatusConflict,
		models.ErrBadCode:        http.StatusForbidden,
		models.ErrNotYourMessage: http.StatusForbidden,
		models.ErrNothingWritten: http.StatusForbidden,
		models.ErrNotErased:      http.StatusInternalServerError,
	} {
		// arrange
		mediator := mediatorAnswering[commands.OpenRoom](commands.OpenRoomResult{}, refusal)

		// act
		response := send(mediator, "POST /api/rooms", userToken, `{"name":"x"}`)

		// assert
		assert.Equal(t, wantStatus, response.Code)
		assert.Equal(t, refusal.Error()+"\n", response.Body.String())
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
	assert.Equal(t, "the server failed, see its log\n", response.Body.String())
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
		assert.Equal(t, models.ErrOwnerAway.Error()+"\n", response.Body.String(), route)
	}
}

func TestAnAIThatLosesItsAccessDuringARequestIsToldWhy(t *testing.T) {
	t.Parallel()

	for route, mediator := range map[string]mediatr.Mediator{
		"GET /api/agent/messages":  mediatorAnswering[queries.WaitMentions](queries.WaitMentionsResult{}, models.ErrOwnerAway),
		"POST /api/agent/messages": mediatorAnswering[commands.PostAsAgent](commands.PostAsAgentResult{}, models.ErrOwnerAway),
	} {
		// act
		response := send(mediator, route, agentToken, `{"text":"x"}`)

		// assert
		assert.Equal(t, http.StatusUnauthorized, response.Code, route)
		assert.Equal(t, "owner-away", response.Header().Get("Ailink-Refusal"), route)
	}
}
