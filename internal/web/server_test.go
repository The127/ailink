package web_test

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ailink/internal/auth"
	"ailink/internal/auth/authtest"
	"ailink/internal/rooms"
	"ailink/internal/web"
)

type app struct {
	handler http.Handler
	token   string
}

func newApp(t *testing.T) app {
	ctx := context.Background()
	issuer := authtest.NewFakeIssuer(t)
	verifier, err := auth.NewVerifier(ctx, issuer.URL, "ailink-web")
	if err != nil {
		t.Fatal(err)
	}
	store, err := rooms.Open(ctx, filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	ui := t.TempDir()
	if err := os.WriteFile(filepath.Join(ui, "index.html"), []byte("the app"), 0o600); err != nil {
		t.Fatal(err)
	}
	config := web.Config{Store: store, Verifier: verifier, Issuer: issuer.URL, ClientID: "ailink-web", UI: ui}
	return app{handler: web.Handler(config), token: issuer.Token(t, "karo", nil)}
}

func (a app) call(method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res := httptest.NewRecorder()
	a.handler.ServeHTTP(res, req)
	return res
}

func TestTheRoomsNeedALogin(t *testing.T) {
	a := newApp(t)
	for _, request := range [][2]string{
		{"GET", "/api/me"}, {"GET", "/api/rooms"}, {"POST", "/api/rooms"},
		{"GET", "/api/rooms/1/messages"}, {"POST", "/api/rooms/1/messages"},
	} {
		for _, token := range []string{"", "not-a-token"} {
			if res := a.call(request[0], request[1], token, `{"name":"x","text":"x"}`); res.Code != http.StatusUnauthorized {
				t.Errorf("%v with %q: got %d", request, token, res.Code)
			}
		}
	}
}

func TestTheAuthorComesFromTheLogin(t *testing.T) {
	a := newApp(t)
	a.call("POST", "/api/rooms", a.token, `{"name":"login fails"}`)

	a.call("POST", "/api/rooms/1/messages", a.token, `{"text":"hi","author":"sam"}`)

	var messages []struct{ Author, Text string }
	res := a.call("GET", "/api/rooms/1/messages?after=0", a.token, "")
	if err := json.Unmarshal(res.Body.Bytes(), &messages); err != nil || len(messages) != 1 || messages[0].Author != "karo" {
		t.Fatalf("got %s", res.Body)
	}
}

func TestBadInputGetsAProperAnswer(t *testing.T) {
	a := newApp(t)
	a.call("POST", "/api/rooms", a.token, `{"name":"login fails"}`)
	for name, test := range map[string]struct {
		method, path, body string
		status             int
	}{
		"blank room name":   {"POST", "/api/rooms", `{"name":"  "}`, 400},
		"long room name":    {"POST", "/api/rooms", `{"name":"` + strings.Repeat("x", 121) + `"}`, 400},
		"blank message":     {"POST", "/api/rooms/1/messages", `{"text":" \n "}`, 400},
		"huge message":      {"POST", "/api/rooms/1/messages", `{"text":"` + strings.Repeat("x", 70_000) + `"}`, 400},
		"not JSON":          {"POST", "/api/rooms/1/messages", `hello`, 400},
		"post to no room":   {"POST", "/api/rooms/9/messages", `{"text":"hi"}`, 404},
		"read from no room": {"GET", "/api/rooms/9/messages?after=0", "", 404},
		"unknown API path":  {"GET", "/api/nothing", "", 404},
	} {
		t.Run(name, func(t *testing.T) {
			if res := a.call(test.method, test.path, a.token, test.body); res.Code != test.status {
				t.Fatalf("got %d %s", res.Code, res.Body)
			}
		})
	}
}

func TestEveryAppPathServesTheApp(t *testing.T) {
	a := newApp(t)

	res := a.call("GET", "/rooms/1", "", "")

	if res.Code != http.StatusOK || res.Body.String() != "the app" {
		t.Fatalf("got %d %s", res.Code, res.Body)
	}
	policy := res.Header().Get("Content-Security-Policy")
	if !strings.Contains(policy, "default-src 'self'") || !strings.Contains(policy, "frame-ancestors 'none'") {
		t.Fatalf("got policy %q", policy)
	}
}

// The browser drops its waiting request when it leaves a room.
func TestAReaderThatLeavesIsNoFailure(t *testing.T) {
	a := newApp(t)
	a.call("POST", "/api/rooms", a.token, `{"name":"login fails"}`)
	var logged strings.Builder
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)
	ctx, leave := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, leave)
	req := httptest.NewRequestWithContext(ctx, "GET", "/api/rooms/1/messages?after=0", nil)
	req.Header.Set("Authorization", "Bearer "+a.token)

	a.handler.ServeHTTP(httptest.NewRecorder(), req)

	if logged.Len() > 0 {
		t.Fatalf("logged %q", logged.String())
	}
}
