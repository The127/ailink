package channel_test

import (
	"ailink/internal/channel"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewestProtocolVersionIsNotOffered(t *testing.T) {
	t.Parallel()

	// arrange: Claude Code delivers channel messages only over older versions
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()

	sessionSide, serverSide := mcp.NewInMemoryTransports()
	go func() {
		_ = channel.Serve(ctx, serverSide, channel.Config{Version: "0.4.0", BaseURL: "http://127.0.0.1:0"})
	}()

	connection, err := sessionSide.Connect(ctx)
	require.NoError(t, err)
	session := claudeCode{t: t, ctx: ctx, connection: connection}

	// act
	session.send(`{"jsonrpc":"2.0","id":1,"method":"server/discover","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientInfo":{"name":"t","version":"1"},"io.modelcontextprotocol/clientCapabilities":{}}}}`)
	reply := session.receive()

	// assert
	assert.False(t, strings.Contains(reply, `"supportedVersions":["2026-07-28"`), reply)
}

func TestTheSessionIsToldToPassAWarningToItsUser(t *testing.T) {
	t.Parallel()

	// arrange
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()

	sessionSide, serverSide := mcp.NewInMemoryTransports()
	go func() {
		_ = channel.Serve(ctx, serverSide, channel.Config{Version: "0.4.0", BaseURL: "http://127.0.0.1:0", Warning: "the download is unchecked"})
	}()

	connection, err := sessionSide.Connect(ctx)
	require.NoError(t, err)
	session := claudeCode{t: t, ctx: ctx, connection: connection}

	// act
	session.send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`)
	reply := session.receive()

	// assert
	assert.Contains(t, reply, "Tell your user this warning: the download is unchecked")
}

func TestTheSessionIsToldTheVersionOfTheProgram(t *testing.T) {
	t.Parallel()

	// arrange
	ctx := testContext(t)
	sessionSide, serverSide := mcp.NewInMemoryTransports()

	go func() {
		_ = channel.Serve(ctx, serverSide, channel.Config{Version: "0.4.0", BaseURL: "http://127.0.0.1:0"})
	}()

	connection, err := sessionSide.Connect(ctx)
	require.NoError(t, err)
	session := claudeCode{t: t, ctx: ctx, connection: connection}

	// act
	session.send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`)
	reply := session.receive()

	// assert
	assert.Contains(t, reply, `"serverInfo":{"name":"ailink","version":"0.4.0"}`)
}

func TestOnlyEncryptedOrLocalServers(t *testing.T) {
	for url, allowed := range map[string]bool{
		"https://ailink.karo.gay": true,
		"http://localhost:8765":   true,
		"http://127.0.0.1:8765":   true,
		"http://ailink.karo.gay":  false,
		"ailink.karo.gay":         false,
		"":                        false,
	} {
		if err := channel.CheckServerURL(url); (err == nil) != allowed {
			t.Errorf("%q: %v", url, err)
		}
	}
}
