package channel_test

import (
	"ailink/internal/channel"
	"context"
	"encoding/json"
	"fmt"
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

	return startSessionOver(ctx, t, baseURL, sessionSide, serverSide)
}

func startSessionOver(ctx context.Context, t *testing.T, baseURL string, sessionSide, serverSide mcp.Transport) claudeCode {
	go func() { _ = channel.Serve(ctx, serverSide, channel.Config{Version: "0.4.0", BaseURL: baseURL}) }()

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

func (claude claudeCode) send(line string) {
	message, err := jsonrpc.DecodeMessage([]byte(line))
	if err != nil {
		claude.t.Fatal(err)
	}

	if err := claude.connection.Write(claude.ctx, message); err != nil {
		claude.t.Fatal(err)
	}
}

func (claude claudeCode) receive() string {
	message, err := claude.connection.Read(claude.ctx)
	if err != nil {
		claude.t.Fatal(err)
	}

	line, err := jsonrpc.EncodeMessage(message)
	if err != nil {
		claude.t.Fatal(err)
	}

	return string(line)
}

func (claude claudeCode) callTool(name string, arguments any) string {
	claude.callToolWithoutWaiting(2, name, arguments)

	return claude.receive()
}

func (claude claudeCode) callToolWithoutWaiting(id int, name string, arguments any) {
	params, err := json.Marshal(map[string]any{"name": name, "arguments": arguments})
	if err != nil {
		claude.t.Fatal(err)
	}

	claude.send(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":%s}`, id, params))
}
