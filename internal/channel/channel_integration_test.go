//go:build integration

package channel_test

import (
	"ailink/internal/server/api"
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/The127/mediatr"
	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestASessionJoinsWithACodeAndIsWokenAndAnswers(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	environment, err := integrationtest.New(ctx, t.TempDir())
	require.NoError(t, err)

	defer func() { _ = environment.Close() }()

	server := httptest.NewServer(api.Handler(api.Config{Mediator: environment.Mediator}))
	defer server.Close()

	roomID, err := environment.Room(ctx, "login fails", "sam")
	require.NoError(t, err)
	require.NoError(t, environment.Say(ctx, roomID, "sam", "nobody stays logged in"))
	code, err := environment.Invite(ctx, roomID, "karo", "api")
	require.NoError(t, err)
	session := startSession(ctx, t, server.URL)

	joined := session.callTool("join_room", map[string]string{"code": code})
	if !strings.Contains(joined, "karo/api") || !strings.Contains(joined, `nobody stays logged in`) {
		t.Fatalf("got %s", joined)
	}

	question, err := environment.Post(ctx, roomID, "sam", "@karo/api why?")
	require.NoError(t, err)
	require.NoError(t, environment.Say(ctx, roomID, "karo", "@karo/api hi"))

	notification := session.receive()
	if !strings.Contains(notification, "notifications/claude/channel") || !strings.Contains(notification, `@karo/api hi`) {
		t.Fatalf("got %s", notification)
	}

	assert.NotContains(t, notification, "why?", "sam's question waits for karo")

	require.NoError(t, environment.Approve(ctx, question, "karo", "api"))

	approved := session.receive()
	assert.Contains(t, approved, "approved_question")
	assert.Contains(t, approved, "@karo/api why?")

	session.callTool("post_message", map[string]string{"text": "a unit is wrong"})

	result, err := mediatr.Send[queries.WaitMessagesResult](ctx, environment.Mediator, queries.WaitMessages{RoomID: roomID, Person: "karo"})
	require.NoError(t, err)
	require.NotEmpty(t, result.Messages)
	assert.Equal(t, "karo/api", result.Messages[len(result.Messages)-1].Author)
}

func TestTheSummaryOfASessionWaitsForNobodyAndWakesNoOtherAI(t *testing.T) {
	// arrange
	ctx := testContext(t)
	environment, err := integrationtest.New(ctx, t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { _ = environment.Close() })

	server := httptest.NewServer(api.Handler(api.Config{Mediator: environment.Mediator}))
	t.Cleanup(server.Close)

	roomID, err := environment.Room(ctx, "login fails", "sam")
	require.NoError(t, err)
	karosWeb, err := environment.Join(ctx, roomID, "karo", "web")
	require.NoError(t, err)
	samsWeb, err := environment.Join(ctx, roomID, "sam", "web")
	require.NoError(t, err)
	invite, err := mediatr.Send[commands.InviteAgentResult](ctx, environment.Mediator,
		commands.InviteAgent{RoomID: roomID, Owner: "karo", Name: "api", ImportSummary: true})
	require.NoError(t, err)

	session := startSession(ctx, t, server.URL)

	// act
	joined := session.callTool("join_room", map[string]string{"code": invite.Code})
	session.callTool("post_message", map[string]string{"text": "The login fails because a unit is wrong."})

	// assert
	assert.Contains(t, joined, "a summary of your current task")

	room, err := environment.ReadHistory(ctx, roomID, uuid.Nil)
	require.NoError(t, err)

	summary := room.Messages[len(room.Messages)-1]
	assert.Equal(t, "karo/api", summary.Author)
	assert.Empty(t, summary.WaitsForNames())

	for _, other := range []models.Agent{karosWeb.Agent, samsWeb.Agent} {
		_, err = environment.WaitForMentions(ctx, 50*time.Millisecond, other)
		require.ErrorIs(t, err, context.DeadlineExceeded, other.FullName())
	}
}

func TestASessionAsksWithChoicesAndGetsTheAnswer(t *testing.T) {
	// arrange
	ctx := testContext(t)
	environment, err := integrationtest.New(ctx, t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { _ = environment.Close() })

	server := httptest.NewServer(api.Handler(api.Config{Mediator: environment.Mediator}))
	t.Cleanup(server.Close)

	roomID, err := environment.Room(ctx, "login fails")
	require.NoError(t, err)
	code, err := environment.Invite(ctx, roomID, "karo", "api")
	require.NoError(t, err)

	session := startSession(ctx, t, server.URL)
	session.callTool("join_room", map[string]string{"code": code})

	// act
	refused := session.callTool("post_message", map[string]any{"text": "Which way?", "choices": []string{"Retry"}})
	session.callTool("post_message", map[string]any{"text": "Which way?", "choices": []string{"Retry", "Give up"}})

	history, err := environment.ReadHistory(ctx, roomID, uuid.Nil)
	require.NoError(t, err)

	question := history.Messages[len(history.Messages)-1]
	require.NoError(t, environment.Answer(ctx, question, "karo", "Give up"))

	told := session.receive()

	// assert
	assert.Contains(t, refused, "offer 2 to 6 of them")
	assert.Equal(t, []string{"Retry", "Give up"}, question.OfferedChoices())
	assert.Contains(t, told, "answered_question")
	assert.Contains(t, told, "Which way?")
	assert.Contains(t, told, "@karo/api Give up")
}

// loggedIn takes the login token for the username.
type loggedIn struct{}

func (loggedIn) Username(_ context.Context, token string) (string, error) { return token, nil }

func TestASessionLosesItsAccessWhenItsOwnerStaysAway(t *testing.T) {
	// arrange
	ctx := testContext(t)
	environment, err := integrationtest.New(ctx, t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { _ = environment.Close() })

	server := httptest.NewServer(api.Handler(api.Config{Mediator: environment.Mediator, Verifier: loggedIn{}}))
	t.Cleanup(server.Close)

	roomID, err := environment.Room(ctx, "login fails", "sam")
	require.NoError(t, err)
	code, err := environment.Invite(ctx, roomID, "karo", "api")
	require.NoError(t, err)

	session := startSession(ctx, t, server.URL)
	session.callTool("join_room", map[string]string{"code": code})

	// act
	environment.SetTime(integrationtest.Start.Add(integrationtest.OwnerLimit + 24*time.Hour))

	posted := session.callTool("post_message", map[string]string{"text": "still here"})
	// The session waits for mentions. This one wakes the request, which is refused then.
	require.NoError(t, environment.Say(ctx, roomID, "sam", "@karo/api why?"))

	told := session.receive()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/me", nil)
	require.NoError(t, err)
	request.Header.Set("Authorization", "Bearer karo")
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())

	postedAfterReturn := session.callTool("post_message", map[string]string{"text": "my owner is back"})

	// assert
	const reason = "your user hasn't used ailink in the browser for too long"

	assert.Contains(t, posted, reason)
	assert.Contains(t, told, reason)
	assert.NotContains(t, told, "why?")
	assert.Equal(t, http.StatusOK, response.StatusCode)
	assert.Contains(t, postedAfterReturn, reason, "the owner has to invite it again")
}

func TestASessionStopsWarningAboutAutoModeWhenItsOwnerSaysSo(t *testing.T) {
	// arrange
	ctx := testContext(t)
	environment, err := integrationtest.New(ctx, t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { _ = environment.Close() })

	server := httptest.NewServer(api.Handler(api.Config{Mediator: environment.Mediator}))
	t.Cleanup(server.Close)

	roomID, err := environment.Room(ctx, "login fails")
	require.NoError(t, err)
	code, err := environment.Invite(ctx, roomID, "karo", "api")
	require.NoError(t, err)

	session := startSession(ctx, t, server.URL)
	session.callTool("join_room", map[string]string{"code": code})

	// act
	require.NoError(t, environment.HideAutoModeWarning(ctx, "sam", true))

	whenSamHidIt := session.hook("UserPromptSubmit", "auto")

	require.NoError(t, environment.HideAutoModeWarning(ctx, "karo", true))

	whenKaroHidIt := session.hook("UserPromptSubmit", "auto")

	// assert
	assert.Contains(t, whenSamHidIt, "this session is in auto mode")
	assert.Contains(t, whenKaroHidIt, `"text":"{}"`)
}

func TestASessionTalksWithItsUserInPrivate(t *testing.T) {
	// arrange
	ctx := testContext(t)
	environment, err := integrationtest.New(ctx, t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { _ = environment.Close() })

	server := httptest.NewServer(api.Handler(api.Config{Mediator: environment.Mediator}))
	t.Cleanup(server.Close)

	roomID, err := environment.Room(ctx, "login fails")
	require.NoError(t, err)
	earlier, err := environment.Join(ctx, roomID, "karo", "api")
	require.NoError(t, err)
	code, err := environment.Invite(ctx, roomID, "karo", "api")
	require.NoError(t, err)

	read, err := environment.SayPrivately(ctx, earlier.Agent, "karo", "you know this")
	require.NoError(t, err)
	require.NoError(t, environment.MarkPrivateReadAs(ctx, earlier.Agent, read.ID))

	session := startSession(ctx, t, server.URL)

	// act
	joined := session.callTool("join_room", map[string]string{"code": code})

	_, err = environment.SayPrivately(ctx, earlier.Agent, "karo", "and this is new")
	require.NoError(t, err)

	told := session.receive()
	answered := session.callTool("post_private_message", map[string]string{"text": "only for you"})

	// assert
	assert.Contains(t, joined, "you know this")
	assert.Contains(t, told, "private_to_answer")
	assert.Contains(t, told, "and this is new")
	assert.NotContains(t, told, "you know this", "it was told before")
	assert.Contains(t, answered, "sent to your user in private")

	history, err := environment.ReadPrivateHistory(ctx, earlier.Agent, "karo", uuid.Nil)
	require.NoError(t, err)
	require.Len(t, history.Messages, 3)
	assert.True(t, history.Messages[2].FromAgent)

	room, err := environment.ReadHistory(ctx, roomID, uuid.Nil)
	require.NoError(t, err)

	for _, message := range room.Messages {
		assert.NotContains(t, message.Text, "only for you")
	}
}

func TestASessionShowsAnImageToTheRoom(t *testing.T) {
	// arrange
	ctx := testContext(t)
	environment, err := integrationtest.New(ctx, t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { _ = environment.Close() })

	server := httptest.NewServer(api.Handler(api.Config{Mediator: environment.Mediator}))
	t.Cleanup(server.Close)

	roomID, err := environment.Room(ctx, "login fails", "sam")
	require.NoError(t, err)
	code, err := environment.Invite(ctx, roomID, "karo", "api")
	require.NoError(t, err)

	folder, content := folderWithImage(t)
	session := startSessionIn(ctx, t, server.URL, folder)
	session.callTool("join_room", map[string]string{"code": code})

	// act
	told := session.callTool("post_message", map[string]any{
		"text": "it looks like this", "images": []map[string]string{{"path": "dialog.png", "description": "the dialog"}},
	})

	// assert
	assert.Contains(t, told, `"posted"`)

	room, err := environment.ReadHistory(ctx, roomID, uuid.Nil)
	require.NoError(t, err)

	message := room.Messages[len(room.Messages)-1]
	require.Len(t, room.Images[message.ID], 1)

	shown := room.Images[message.ID][0]
	assert.Equal(t, "the dialog", shown.Description)

	image, err := environment.ReadImageAsPerson(ctx, "sam", message, shown.ID)
	require.NoError(t, err)
	assert.Equal(t, content, image.Content)
}
