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

func (a app) invite(t *testing.T, name string) string {
	var invite struct{ Code string }
	res := a.call("POST", "/api/rooms/1/invites", a.token, `{"name":"`+name+`"}`)
	if err := json.Unmarshal(res.Body.Bytes(), &invite); err != nil {
		t.Fatalf("%d %s", res.Code, res.Body)
	}
	return invite.Code
}

func TestAnInvitedAITalksWithItsOwnToken(t *testing.T) {
	a := newApp(t)
	a.call("POST", "/api/rooms", a.token, `{"name":"login fails"}`)
	var joined struct{ Token, Name string }
	res := a.call("POST", "/api/join", "", `{"code":"`+a.invite(t, "api")+`"}`)
	if err := json.Unmarshal(res.Body.Bytes(), &joined); err != nil || joined.Name != "karo/api" {
		t.Fatalf("got %d %s", res.Code, res.Body)
	}

	posted := a.call("POST", "/api/agent/messages", joined.Token, `{"text":"on it"}`)

	if posted.Code != http.StatusOK || !strings.Contains(posted.Body.String(), `"author":"karo/api"`) {
		t.Fatalf("got %d %s", posted.Code, posted.Body)
	}
	agents := a.call("GET", "/api/rooms/1/agents", a.token, "")
	if !strings.Contains(agents.Body.String(), `"name":"api"`) {
		t.Fatalf("got %s", agents.Body)
	}
}

// The two kinds of token must not work in each other's place.
func TestTokensOnlyOpenTheirOwnDoor(t *testing.T) {
	a := newApp(t)
	a.call("POST", "/api/rooms", a.token, `{"name":"login fails"}`)
	var joined struct{ Token string }
	res := a.call("POST", "/api/join", "", `{"code":"`+a.invite(t, "api")+`"}`)
	if err := json.Unmarshal(res.Body.Bytes(), &joined); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct{ method, path, token string }{
		{"GET", "/api/rooms", joined.Token},
		{"POST", "/api/rooms/1/invites", joined.Token},
		{"POST", "/api/agent/messages", a.token},
		{"GET", "/api/agent/messages?after=0", a.token},
		{"GET", "/api/agent/messages?after=0", ""},
		{"DELETE", "/api/rooms/1/agents/1", joined.Token},
	} {
		if res := a.call(test.method, test.path, test.token, `{"name":"x","text":"x"}`); res.Code != http.StatusUnauthorized {
			t.Errorf("%+v: got %d", test, res.Code)
		}
	}
}

func TestInvitesAndRemovalsGetProperAnswers(t *testing.T) {
	a := newApp(t)
	a.call("POST", "/api/rooms", a.token, `{"name":"login fails"}`)
	for name, test := range map[string]struct {
		method, path, token, body string
		status                    int
	}{
		"invite without a login": {"POST", "/api/rooms/1/invites", "", `{"name":"api"}`, 401},
		"name with a slash":      {"POST", "/api/rooms/1/invites", a.token, `{"name":"a/b"}`, 400},
		"name too long":          {"POST", "/api/rooms/1/invites", a.token, `{"name":"abcdefghijklmnopqrstu"}`, 400},
		"invite to no room":      {"POST", "/api/rooms/9/invites", a.token, `{"name":"api"}`, 404},
		"wrong code":             {"POST", "/api/join", "", `{"code":"ABCD-EFGH"}`, 403},
		"remove a stranger":      {"DELETE", "/api/rooms/1/agents/9", a.token, "", 404},
	} {
		t.Run(name, func(t *testing.T) {
			if res := a.call(test.method, test.path, test.token, test.body); res.Code != test.status {
				t.Fatalf("got %d %s", res.Code, res.Body)
			}
		})
	}
}
