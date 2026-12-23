package channel

import (
	"context"
	"encoding/json"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// notify writes to the connection directly, because the SDK has no way to send
// a notification that is not part of MCP.
func (roomSession *session) notify(ctx context.Context, content string) error {
	if roomSession.codex != nil {
		return roomSession.codex.deliver(ctx, content)
	}

	params, err := json.Marshal(map[string]any{"content": content})
	if err != nil {
		return err
	}

	return roomSession.connection.Write(ctx, &jsonrpc.Request{Method: "notifications/claude/channel", Params: params})
}

// openTransport gives the SDK a connection that is already open, because the
// session writes its notifications to the same one.
type openTransport struct {
	connection mcp.Connection
}

func (transport openTransport) Connect(context.Context) (mcp.Connection, error) {
	return transport.connection, nil
}
