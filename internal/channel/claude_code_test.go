package channel_test

import (
	"ailink/internal/channel"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// claudeCode speaks JSON-RPC the way Claude Code does. The SDK's client would
// drop the channel notifications, because they aren't part of MCP.
type claudeCode struct {
	t          *testing.T
	ctx        context.Context
	connection mcp.Connection
}

func startSession(ctx context.Context, t *testing.T, baseURL string) claudeCode {
	sessionSide, serverSide := mcp.NewInMemoryTransports()
	go func() { _ = channel.Serve(ctx, serverSide, baseURL, "") }()

	connection, err := sessionSide.Connect(ctx)
	if err != nil {
		t.Fatal(err)
	}

	session := claudeCode{t: t, ctx: ctx, connection: connection}
	session.send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`)

	if reply := session.receive(); !strings.Contains(reply, `"claude/channel":{}`) {
		t.Fatalf("no channel capability in %s", reply)
	}

	session.send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)

	return session
}

func (c claudeCode) send(line string) {
	message, err := jsonrpc.DecodeMessage([]byte(line))
	if err != nil {
		c.t.Fatal(err)
	}

	if err := c.connection.Write(c.ctx, message); err != nil {
		c.t.Fatal(err)
	}
}

func (c claudeCode) receive() string {
	message, err := c.connection.Read(c.ctx)
	if err != nil {
		c.t.Fatal(err)
	}

	line, err := jsonrpc.EncodeMessage(message)
	if err != nil {
		c.t.Fatal(err)
	}

	return string(line)
}

func (c claudeCode) callTool(name string, arguments map[string]string) string {
	params, err := json.Marshal(map[string]any{"name": name, "arguments": arguments})
	if err != nil {
		c.t.Fatal(err)
	}

	c.send(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":` + string(params) + `}`)

	return c.receive()
}
