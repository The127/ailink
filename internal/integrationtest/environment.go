//go:build integration

// Package integrationtest sets up the handlers against a real database.
package integrationtest

import (
	"ailink/internal/commands"
	"ailink/internal/db"
	"ailink/internal/hub"
	"ailink/internal/models"
	"ailink/internal/setup"
	"context"
	"path/filepath"
	"sync"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/go-random"
	"github.com/The127/golinq/linq"
	"github.com/The127/mediatr"
)

// Start is when the clock of every environment starts.
var Start = time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

// Environment is a fresh ailink without HTTP.
type Environment struct {
	DB       *linq.DB
	Clock    clock.Service
	SetTime  clock.TimeSetterFn
	Hub      *hub.Hub
	Mediator mediatr.Mediator
	Provider *Provider
	Close    func() error
}

// New creates an environment whose database lives in dir.
func New(ctx context.Context, dir string) (*Environment, error) {
	database, closeDatabase, err := db.Open(ctx, filepath.Join(dir, "ailink.db"))
	if err != nil {
		return nil, err
	}

	clockService, setTime := clock.NewMockClock(Start)
	env := &Environment{DB: database, Clock: clockService, SetTime: setTime, Hub: hub.New(clockService), Close: closeDatabase}
	env.Provider = &Provider{clock: clockService}
	env.Mediator = setup.Mediator(setup.Services{
		DB: database, Clock: clockService, Random: random.NewCryptoRandom(), Hub: env.Hub, Renewer: env.Provider,
	})

	return env, nil
}

// Room opens a room and returns its ID.
func (e *Environment) Room(ctx context.Context, name string) (uuid.UUID, error) {
	result, err := mediatr.Send[commands.OpenRoomResult](ctx, e.Mediator, commands.OpenRoom{Name: name, OpenedBy: "karo"})
	return result.Room.ID, err
}

// Say posts a message.
func (e *Environment) Say(ctx context.Context, roomID uuid.UUID, author, text string) error {
	_, err := mediatr.Send[commands.PostMessageResult](ctx, e.Mediator, commands.PostMessage{RoomID: roomID, Author: author, Text: text})
	return err
}

// Invite returns a code for owner/name.
func (e *Environment) Invite(ctx context.Context, roomID uuid.UUID, owner, name string) (string, error) {
	result, err := mediatr.Send[commands.InviteAgentResult](ctx, e.Mediator, commands.InviteAgent{RoomID: roomID, Owner: owner, Name: name})
	return result.Code, err
}

// Join invites owner/name and joins with the code.
func (e *Environment) Join(ctx context.Context, roomID uuid.UUID, owner, name string) (commands.JoinRoomResult, error) {
	code, err := e.Invite(ctx, roomID, owner, name)
	if err != nil {
		return commands.JoinRoomResult{}, err
	}

	return mediatr.Send[commands.JoinRoomResult](ctx, e.Mediator, commands.JoinRoom{Code: code})
}

// Provider renews logins without a network.
type Provider struct {
	clock clock.Service

	mu sync.Mutex
	// Err is what Renew fails with.
	Err error
	// Hold, if set, keeps Renew waiting until it is closed.
	Hold    chan struct{}
	Renewed []string
	Revoked []string
}

// Renew returns a login that is good for an hour, with the next refresh token.
func (p *Provider) Renew(_ context.Context, refreshToken, _ string) (models.Login, error) {
	p.mu.Lock()
	p.Renewed = append(p.Renewed, refreshToken)
	hold, err := p.Hold, p.Err
	p.mu.Unlock()

	if hold != nil {
		<-hold
	}

	if err != nil {
		return models.Login{}, err
	}

	return models.Login{RefreshToken: refreshToken + "+", ValidUntil: p.clock.Now().Add(time.Hour)}, nil
}

// Revoke notes the token.
func (p *Provider) Revoke(_ context.Context, refreshToken string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.Revoked = append(p.Revoked, refreshToken)

	return nil
}

// Renewals is how often Renew was asked.
func (p *Provider) Renewals() int {
	p.mu.Lock()
	defer p.mu.Unlock()

	return len(p.Renewed)
}
