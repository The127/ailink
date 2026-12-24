// Package channel connects one Claude Code session to a room. It is an MCP
// server that wakes the session when a person mentions it.
package channel

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// protocolVersions leaves out 2026-07-28: Claude Code has no way to deliver
// channel messages over a connection that uses it.
var protocolVersions = []string{"2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05"}

// Serve runs the MCP server for the ailink server at baseURL until the session ends.
// version is the one of this program.
// The session passes a warning on to its user, unless it is empty.
func Serve(ctx context.Context, transport mcp.Transport, version, baseURL, warning string) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	connection, err := transport.Connect(ctx)
	if err != nil {
		return err
	}

	if warning != "" {
		warning = warningForUser(warning)
	}

	roomSession := &session{ctx: ctx, version: version, baseURL: strings.TrimSuffix(baseURL, "/"), connection: connection, warning: warning}

	return newServer(roomSession).Run(ctx, openTransport{connection})
}

func newServer(roomSession *session) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "ailink", Version: roomSession.version}, &mcp.ServerOptions{
		Instructions:              instructions + roomSession.warning,
		SupportedProtocolVersions: protocolVersions,
		Capabilities:              &mcp.ServerCapabilities{Experimental: map[string]any{"claude/channel": map[string]any{}}},
	})

	mcp.AddTool(server, joinRoomTool, roomSession.joinRoom)
	mcp.AddTool(server, postMessageTool, roomSession.postMessage)
	mcp.AddTool(server, postPrivateMessageTool, roomSession.postPrivateMessage)
	mcp.AddTool(server, readEarlierMessagesTool, roomSession.readEarlierMessages)
	mcp.AddTool(server, lookAtImageTool, roomSession.lookAtImage)
	mcp.AddTool(server, checkPermissionModeTool, roomSession.checkPermissionMode)

	return server
}

func textResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}
}
