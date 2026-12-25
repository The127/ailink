// Package server puts the server together and runs it.
package server

import (
	"ailink/internal/server/api"
	"ailink/internal/server/auth"
	"ailink/internal/server/commands"
	"ailink/internal/server/config"
	"ailink/internal/server/db"
	"ailink/internal/server/httpserver"
	"ailink/internal/server/hub"
	"ailink/internal/server/setup"
	"ailink/internal/server/systemd"
	"ailink/ui"
	"context"
	"errors"
	"io/fs"
	"log"
	"net"
	"os"
	"sync"
	"time"

	"github.com/Masterminds/semver/v3"
	"github.com/The127/go-clock"
	"github.com/The127/go-random"
)

// oldestProgram is the oldest version of the AIs' program that the server still
// understands. It is nil as long as that is every version.
var oldestProgram *semver.Version

// Serve runs the server with the settings in environ until ctx is done. version
// is the one it tells its users.
func Serve(ctx context.Context, version string, environ []string) error {
	settings, err := config.Load(environ)
	if err != nil {
		return err
	}

	app, err := browserApp(settings.UI.Dir, ui.App())
	if err != nil {
		return err
	}

	verifier, err := auth.NewVerifier(ctx, settings.OIDC.Issuer, settings.OIDC.Audience, settings.OIDC.UsernameClaim)
	if err != nil {
		return err
	}

	database, err := db.Open(ctx, settings.Database.Path)
	if err != nil {
		return err
	}

	defer func() { _ = database.Close() }()

	clockService := clock.NewSystemClock()
	// One waiting value is enough, because the command erases all deleted rooms.
	roomDeleted := make(chan struct{}, 1)
	mediator := setup.Mediator(setup.Services{
		DB: database.DB, Clock: clockService, Random: random.NewCryptoRandom(), Hub: hub.New(clockService),
		OwnerLimit:   time.Duration(settings.Agents.DaysWithoutOwner) * 24 * time.Hour,
		ImageSpace:   settings.Images.MegabytesPerPerson << 20,
		EraseDeleted: database.EraseDeleted,
		EraseRooms: func() {
			select {
			case roomDeleted <- struct{}{}:
			default:
			}
		},

		SuggestsEveryone: settings.People.SuggestEveryone,
	})
	handler := api.Handler(api.Config{
		Mediator: mediator,
		Verifier: verifier,
		Issuer:   settings.OIDC.Issuer,
		ClientID: settings.OIDC.ClientID,
		Scopes:   settings.OIDC.Scopes,
		UI:       app,

		Version:       version,
		OldestProgram: oldestProgram,
	})

	var listening net.ListenConfig

	listener, err := listening.Listen(ctx, "tcp", settings.ListenAddress)
	if err != nil {
		return err
	}

	notifier, err := systemd.Open()
	if err != nil {
		return err
	}

	defer func() { _ = notifier.Close() }()

	erasing, stopErasing := context.WithCancel(ctx)

	var background sync.WaitGroup

	background.Go(func() {
		eraseRegularly[commands.EraseClosedPermissionRequestsResult](erasing, mediator, commands.EraseClosedPermissionRequests{}, eraseInterval, nil)
	})
	// On its own, because a large room must not hold up the other one.
	background.Go(func() {
		eraseRegularly[commands.EraseDeletedRoomsResult](erasing, mediator, commands.EraseDeletedRooms{}, eraseInterval, roomDeleted)
	})

	// Before the database closes.
	defer func() {
		stopErasing()
		background.Wait()
	}()

	log.Printf("ailink on http://%s", listener.Addr())

	return httpserver.Serve(ctx, notifier, listener, handler, 10*time.Second)
}

// browserApp is the app the server shows: the one in folder, if that is set, or
// else the one built into the program.
func browserApp(folder string, builtIn fs.FS) (fs.FS, error) {
	if folder != "" {
		return os.DirFS(folder), nil
	}

	if builtIn == nil {
		return nil, errors.New("this program has no browser app built in: build it with `just build`, or set AILINK__UI__DIR")
	}

	return builtIn, nil
}
