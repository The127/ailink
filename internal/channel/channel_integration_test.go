//go:build integration

package channel_test

import (
	"ailink/internal/server/api"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/queries"
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/The127/mediatr"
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

	roomID, err := environment.Room(ctx, "login fails")
	require.NoError(t, err)
	require.NoError(t, environment.Say(ctx, roomID, "sam", "nobody stays logged in"))
	code, err := environment.Invite(ctx, roomID, "karo", "api")
	require.NoError(t, err)
	session := startSession(ctx, t, server.URL)

	joined := session.callTool("join_room", map[string]string{"code": code})
	if !strings.Contains(joined, "karo/api") || !strings.Contains(joined, `nobody stays logged in`) {
		t.Fatalf("got %s", joined)
	}

	require.NoError(t, environment.Say(ctx, roomID, "sam", "@karo/api why?"))

	notification := session.receive()
	if !strings.Contains(notification, "notifications/claude/channel") || !strings.Contains(notification, `@karo/api why?`) {
		t.Fatalf("got %s", notification)
	}

	session.callTool("post_message", map[string]string{"text": "a unit is wrong"})

	result, err := mediatr.Send[queries.WaitMessagesResult](ctx, environment.Mediator, queries.WaitMessages{RoomID: roomID})
	require.NoError(t, err)
	require.NotEmpty(t, result.Messages)
	assert.Equal(t, "karo/api", result.Messages[len(result.Messages)-1].Author)
}
