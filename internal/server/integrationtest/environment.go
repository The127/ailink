//go:build integration

// Package integrationtest sets up the handlers against a real database.
package integrationtest

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/db"
	"ailink/internal/server/hub"
	"ailink/internal/server/setup"
	"context"
	"path/filepath"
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
	env.Mediator = setup.Mediator(setup.Services{DB: database, Clock: clockService, Random: random.NewCryptoRandom(), Hub: env.Hub})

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
