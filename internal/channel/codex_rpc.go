package channel

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func (c *codexInbox) request(ctx context.Context, method string, params any) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	client := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return new(net.Dialer).DialContext(ctx, "unix", c.socket)
	}}}

	conn, _, err := websocket.Dial(ctx, "ws://localhost/", &websocket.DialOptions{HTTPClient: client})
	if err != nil {
		return err
	}

	defer func() { _ = conn.CloseNow() }()

	conn.SetReadLimit(4 << 20)

	if err := callCodex(ctx, conn, 1, "initialize", map[string]any{"clientInfo": map[string]string{"name": "ailink", "version": "1"}}); err != nil {
		return err
	}

	if err := wsjson.Write(ctx, conn, map[string]string{"method": "initialized"}); err != nil {
		return err
	}

	return callCodex(ctx, conn, 2, method, params)
}

func callCodex(ctx context.Context, conn *websocket.Conn, id int, method string, params any) error {
	if err := wsjson.Write(ctx, conn, map[string]any{"id": id, "method": method, "params": params}); err != nil {
		return err
	}

	for {
		var reply struct {
			ID     int
			Method string
			Result json.RawMessage
		}
		if err := wsjson.Read(ctx, conn, &reply); err != nil {
			return err
		}

		if reply.Method != "" || reply.ID != id {
			continue
		}

		if len(reply.Result) == 0 {
			return errors.New("Codex rejected " + method)
		}

		return nil
	}
}
