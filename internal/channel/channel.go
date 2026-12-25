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

// Config is what Serve needs.
type Config struct {
	// Version is the one of this program.
	Version string
	// BaseURL is the address of the ailink server.
	BaseURL string
	// Folder is where the session runs. It can only send images from there.
	Folder string
	// Warning is passed on to the session's user, unless it is empty.
	Warning string
	// PermissionsInBrowser lets the owner allow and deny the session's tool calls in
	// the browser too. Only the session's user can turn it on, on their machine. It
	// has no effect in a Claude Code that lets a repository turn it on.
	PermissionsInBrowser bool
}

// Serve runs the MCP server until the session ends.
func Serve(ctx context.Context, transport mcp.Transport, config Config) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	connection, err := transport.Connect(ctx)
	if err != nil {
		return err
	}

	warning := config.Warning
	if warning != "" {
		warning = warningForUser(warning)
	}

	roomSession := &session{ctx: ctx, version: config.Version, baseURL: strings.TrimSuffix(config.BaseURL, "/"), connection: connection, workingFolder: config.Folder, warning: warning}
	capabilities := map[string]any{"claude/channel": map[string]any{}}

	// Without this, the SDK drops every permission request, whatever Claude Code sends.
	if config.PermissionsInBrowser {
		capabilities["claude/channel/permission"] = map[string]any{}
		connection = newRelayingConnection(connection, roomSession)
	}

	return newServer(roomSession, capabilities).Run(ctx, openTransport{connection})
}

func newServer(roomSession *session, capabilities map[string]any) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "ailink", Version: roomSession.version}, &mcp.ServerOptions{
		Instructions:              instructions + roomSession.warning,
		SupportedProtocolVersions: protocolVersions,
		Capabilities:              &mcp.ServerCapabilities{Experimental: capabilities},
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
