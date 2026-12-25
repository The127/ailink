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
	// early holds what arrived while callTool waited for its answer.
	early *[]string
}

func newClaudeCode(ctx context.Context, t *testing.T, connection mcp.Connection) claudeCode {
	return claudeCode{t: t, ctx: ctx, connection: connection, early: &[]string{}}
}

func startSession(ctx context.Context, t *testing.T, baseURL string) claudeCode {
	return startSessionIn(ctx, t, baseURL, "")
}

// startSessionIn starts a session that runs in the folder.
func startSessionIn(ctx context.Context, t *testing.T, baseURL, folder string) claudeCode {
	sessionSide, serverSide := mcp.NewInMemoryTransports()

	return startSessionWith(ctx, t, channel.Config{Version: "0.4.0", BaseURL: baseURL, Folder: folder}, sessionSide, serverSide)
}

func startSessionOver(ctx context.Context, t *testing.T, baseURL string, sessionSide, serverSide mcp.Transport) claudeCode {
	return startSessionWith(ctx, t, channel.Config{Version: "0.4.0", BaseURL: baseURL}, sessionSide, serverSide)
}

func startSessionWith(ctx context.Context, t *testing.T, config channel.Config, sessionSide, serverSide mcp.Transport) claudeCode {
	go func() { _ = channel.Serve(ctx, serverSide, config) }()

	connection, err := sessionSide.Connect(ctx)
	if err != nil {
		t.Fatal(err)
	}

	session := newClaudeCode(ctx, t, connection)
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

// receive returns the next message, first those that callTool passed over.
func (claude claudeCode) receive() string {
	if len(*claude.early) > 0 {
		next := (*claude.early)[0]
		*claude.early = (*claude.early)[1:]

		return next
	}

	return claude.encode(claude.read())
}

func (claude claudeCode) read() jsonrpc.Message {
	message, err := claude.connection.Read(claude.ctx)
	if err != nil {
		claude.t.Fatal(err)
	}

	return message
}

func (claude claudeCode) encode(message jsonrpc.Message) string {
	line, err := jsonrpc.EncodeMessage(message)
	if err != nil {
		claude.t.Fatal(err)
	}

	return string(line)
}

// callTool returns the answer of the tool. A notification can overtake it, for
// example a mention the answer to join_room, and stays for receive.
func (claude claudeCode) callTool(name string, arguments any) string {
	claude.callToolWithoutWaiting(2, name, arguments)

	for {
		message := claude.read()
		if _, isAnswer := message.(*jsonrpc.Response); isAnswer {
			return claude.encode(message)
		}

		*claude.early = append(*claude.early, claude.encode(message))
	}
}

func (claude claudeCode) callToolWithoutWaiting(id int, name string, arguments any) {
	params, err := json.Marshal(map[string]any{"name": name, "arguments": arguments})
	if err != nil {
		claude.t.Fatal(err)
	}

	claude.send(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":%s}`, id, params))
}
