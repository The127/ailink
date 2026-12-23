package channel

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCodexReadOnce(t *testing.T) {
	t.Parallel()
	// arrange
	consumed := make(chan struct{})
	inbox := codexInbox{pending: "room data", consumed: consumed}

	// act
	got := inbox.read()

	// assert
	assert.Equal(t, "room data", got)
	assert.Equal(t, "No pending mentions.", inbox.read())

	select {
	case <-consumed:
	default:
		t.Fatal("listener still waiting")
	}
}

func TestCodexRejoin(t *testing.T) {
	t.Parallel()
	// arrange
	old, cancel := context.WithCancel(t.Context())
	defer cancel()

	inbox := codexInbox{listening: old, pending: "old room", consumed: make(chan struct{})}

	// act
	inbox.reset(t.Context())
	err := inbox.deliver(old, "late message")

	// assert
	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, "No pending mentions.", inbox.read())
}

func TestCodexThreadsAreIsolated(t *testing.T) {
	t.Parallel()
	// arrange
	lookup := codexSessions(t.Context(), "0.4.0", "https://example.org", "/unused")
	request := func(id string) *mcp.CallToolRequest {
		return &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Meta: mcp.Meta{"threadId": id}}}
	}
	first := request("01a2a2fc-a618-73b1-b28c-e9843ecfdd57")
	second := request("01a2a2fc-a618-73b1-b28c-e9843ecfdd58")
	lookup(first).room = &joinedRoom{}

	// act
	other := lookup(second)

	// assert
	assert.Nil(t, other.currentRoom())
	assert.NotNil(t, lookup(first).currentRoom())
	assert.Nil(t, lookup(request("")))
	assert.Nil(t, lookup(request("invalid")))
}
