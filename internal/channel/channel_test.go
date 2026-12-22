package channel_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"ailink/internal/channel"
	"ailink/internal/rooms"
	"ailink/internal/web"
)

// claudeCode speaks JSON-RPC the way Claude Code does. The SDK's client would
// drop the channel notifications, because they aren't part of MCP.
type claudeCode struct {
	t          *testing.T
	ctx        context.Context
	connection mcp.Connection
}

func startSession(t *testing.T, ctx context.Context, baseURL string) claudeCode {
	sessionSide, serverSide := mcp.NewInMemoryTransports()
	go func() { _ = channel.Serve(ctx, serverSide, baseURL) }()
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

func TestASessionJoinsWithACodeAndIsWokenAndAnswers(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	store, err := rooms.Open(ctx, filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := httptest.NewServer(web.Handler(web.Config{Store: store}))
	defer server.Close()
	room, err := store.OpenRoom(ctx, "login fails", "sam")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Post(ctx, room.ID, "sam", "nobody stays logged in"); err != nil {
		t.Fatal(err)
	}
	code, _, err := store.Invite(ctx, room.ID, "karo", "api")
	if err != nil {
		t.Fatal(err)
	}
	session := startSession(t, ctx, server.URL)

	joined := session.callTool("join_room", map[string]string{"code": code})
	if !strings.Contains(joined, "karo/api") || !strings.Contains(joined, "sam: nobody stays logged in") {
		t.Fatalf("got %s", joined)
	}
	if _, err := store.Post(ctx, room.ID, "sam", "@karo/api why?"); err != nil {
		t.Fatal(err)
	}
	notification := session.receive()
	if !strings.Contains(notification, "notifications/claude/channel") || !strings.Contains(notification, "sam: @karo/api why?") {
		t.Fatalf("got %s", notification)
	}
	session.callTool("post_message", map[string]string{"text": "a unit is wrong"})

	messages, err := store.Messages(ctx, room.ID, 2)
	if err != nil || len(messages) != 1 || messages[0].Author != "karo/api" {
		t.Fatalf("got %+v, %v", messages, err)
	}
}

// Claude Code delivers channel messages only over the older protocol versions.
func TestNewestProtocolVersionIsNotOffered(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	sessionSide, serverSide := mcp.NewInMemoryTransports()
	go func() { _ = channel.Serve(ctx, serverSide, "http://127.0.0.1:0") }()
	connection, err := sessionSide.Connect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	session := claudeCode{t: t, ctx: ctx, connection: connection}

	session.send(`{"jsonrpc":"2.0","id":1,"method":"server/discover","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientInfo":{"name":"t","version":"1"},"io.modelcontextprotocol/clientCapabilities":{}}}}`)

	if reply := session.receive(); strings.Contains(reply, `"supportedVersions":["2026-07-28"`) {
		t.Fatalf("offers the newest version: %s", reply)
	}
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
