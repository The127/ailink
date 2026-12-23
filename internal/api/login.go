package api

import (
	"ailink/internal/auth"
	"ailink/internal/commands"
	"ailink/internal/models"
	"ailink/internal/queries"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/The127/mediatr"
)

// userHandler is a request by someone who is logged in.
type userHandler func(w http.ResponseWriter, r *http.Request, username string)

// agentHandler is a request by an AI session in a room.
type agentHandler func(w http.ResponseWriter, r *http.Request, agent models.Agent)

func (s server) asUser(next userHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(s.cookieName(sessionCookie))
		if err != nil {
			writeError(w, models.ErrNoSession)
			return
		}

		result, err := mediatr.Send[commands.UseSessionResult](r.Context(), s.mediator, commands.UseSession{Token: cookie.Value})
		if err != nil {
			writeError(w, err)
			return
		}

		next(w, r, result.Username)
	}
}

func (s server) asAgent(next agentHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, found := bearerToken(r)
		if !found {
			http.Error(w, "join with an invite code first", http.StatusUnauthorized)
			return
		}

		result, err := mediatr.Send[queries.FindAgentResult](r.Context(), s.mediator, queries.FindAgent{Token: token})
		if errors.Is(err, models.ErrNoAgent) {
			http.Error(w, "join with an invite code first", http.StatusUnauthorized)
			return
		}

		if err != nil {
			writeError(w, err)
			return
		}

		next(w, r, result.Agent)
	}
}

func bearerToken(r *http.Request) (string, bool) {
	token, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return token, found && token != ""
}

const (
	sessionCookie = "ailink_session"
	attemptCookie = "ailink_login"
	// attemptSeconds is how long someone has to log in at the provider.
	attemptSeconds = 600
)

// attempt is what the browser carries to the provider and back.
type attempt struct {
	auth.Attempt
	// ReturnTo is the page the browser came from.
	ReturnTo string
}

// cookieName adds the prefix that makes a browser take a cookie only from this
// host over TLS. A browser refuses it on plain http, which is for development.
func (s server) cookieName(name string) string {
	if s.secureCookies() {
		return "__Host-" + name
	}

	return name
}

func (s server) secureCookies() bool { return strings.HasPrefix(s.config.PublicURL, "https://") }

func (s server) setCookie(w http.ResponseWriter, name, value string, maxAge int, sameSite http.SameSite) {
	// Secure is off only on a loopback address over http.
	http.SetCookie(w, &http.Cookie{ //nolint:gosec
		Name: s.cookieName(name), Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: s.secureCookies(), SameSite: sameSite,
	})
}

func (s server) startLogin(w http.ResponseWriter, r *http.Request) {
	started := attempt{
		Attempt: auth.Attempt{
			State: s.config.Random.Text(), Nonce: s.config.Random.Text(),
			// PKCE wants at least 43 characters.
			Verifier: s.config.Random.Text() + s.config.Random.Text(),
		},
		ReturnTo: ownPath(r.URL.Query().Get("return")),
	}

	encoded, err := json.Marshal(started)
	if err != nil {
		writeError(w, err)
		return
	}

	// Lax, because the browser has to send it when the provider sends it back.
	s.setCookie(w, attemptCookie, base64.RawURLEncoding.EncodeToString(encoded), attemptSeconds, http.SameSiteLaxMode)
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, s.config.Provider.LoginURL(started.Attempt), http.StatusFound)
}

// ownPath keeps a login from sending the browser to another site.
func ownPath(path string) string {
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || strings.ContainsAny(path, "\\\t\r\n") {
		return "/"
	}

	return path
}

func (s server) finishLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	started, found := s.readAttempt(r)
	if !found || started.State == "" || r.URL.Query().Get("state") != started.State {
		loginFailed(w, http.StatusBadRequest, "That login took too long or didn't start here.")
		return
	}

	s.setCookie(w, attemptCookie, "", -1, http.SameSiteLaxMode)

	code := r.URL.Query().Get("code")
	if code == "" {
		loginFailed(w, http.StatusForbidden, "The login provider didn't log you in.")
		return
	}

	login, err := s.config.Provider.Exchange(r.Context(), code, started.Attempt)

	var badName *auth.UsernameError
	if errors.As(err, &badName) {
		loginFailed(w, http.StatusForbidden, "Your account has no username ailink can use: "+badName.Error()+".")
		return
	}

	if err != nil {
		log.Print(err)
		loginFailed(w, http.StatusBadGateway, "The login failed, see the server's log.")

		return
	}

	result, err := mediatr.Send[commands.StartSessionResult](r.Context(), s.mediator, commands.StartSession{Login: login})
	if err != nil {
		writeError(w, err)
		return
	}

	s.setCookie(w, sessionCookie, result.Token, int(models.SessionLifetime.Seconds()), http.SameSiteStrictMode)
	http.Redirect(w, r, ownPath(started.ReturnTo), http.StatusFound)
}

func (s server) readAttempt(r *http.Request) (attempt, bool) {
	var started attempt

	cookie, err := r.Cookie(s.cookieName(attemptCookie))
	if err != nil {
		return started, false
	}

	decoded, err := base64.RawURLEncoding.DecodeString(cookie.Value)
	if err != nil {
		return started, false
	}

	return started, json.Unmarshal(decoded, &started) == nil
}

func loginFailed(w http.ResponseWriter, status int, reason string) {
	http.Error(w, reason+" Open ailink again to retry.", status)
}

// logout ends the session and says where the browser has to go to leave the
// provider too.
func (s server) logout(w http.ResponseWriter, r *http.Request) {
	var ended commands.EndSessionResult

	if cookie, err := r.Cookie(s.cookieName(sessionCookie)); err == nil {
		ended, err = mediatr.Send[commands.EndSessionResult](r.Context(), s.mediator, commands.EndSession{Token: cookie.Value})
		if err != nil {
			writeError(w, err)
			return
		}
	}

	s.setCookie(w, sessionCookie, "", -1, http.SameSiteStrictMode)
	writeJSON(w, map[string]string{"redirect": s.config.Provider.LogoutURL(ended.IDToken)})
}

func (s server) getMe(w http.ResponseWriter, _ *http.Request, username string) {
	writeJSON(w, map[string]string{"username": username})
}
