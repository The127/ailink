// Command ailink is a chat room for people and their AIs.
package main

import (
	"ailink/internal/api"
	"ailink/internal/auth"
	"ailink/internal/channel"
	"ailink/internal/config"
	"ailink/internal/db"
	"ailink/internal/hub"
	"ailink/internal/server"
	"ailink/internal/setup"
	"ailink/internal/systemd"
	"ailink/ui"
	"context"
	"errors"
	"flag"
	"io/fs"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/The127/go-clock"
	"github.com/The127/go-random"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])

	stop()

	if err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string) error {
	usage := errors.New("usage: ailink serve | ailink mcp -server <url>")
	if len(args) == 0 {
		return usage
	}

	switch args[0] {
	case "serve":
		return serve(ctx)
	case "mcp":
		return joinAsAI(ctx, args[1:])
	default:
		return usage
	}
}

func joinAsAI(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("mcp", flag.ContinueOnError)

	server := flags.String("server", "", "the ailink server, like https://ailink.example.com")
	if err := flags.Parse(args); err != nil {
		return err
	}

	if err := channel.CheckServerURL(*server); err != nil {
		return err
	}

	// The plugin's launcher sets this when it couldn't check the program's signature.
	return channel.Serve(ctx, &mcp.StdioTransport{}, *server, os.Getenv("AILINK_WARNING"))
}

func serve(ctx context.Context) error {
	settings, err := config.Load(os.Environ())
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

	database, closeDatabase, err := db.Open(ctx, settings.Database.Path)
	if err != nil {
		return err
	}

	defer func() { _ = closeDatabase() }()

	clockService := clock.NewSystemClock()
	handler := api.Handler(api.Config{
		Mediator: setup.Mediator(setup.Services{DB: database, Clock: clockService, Random: random.NewCryptoRandom(), Hub: hub.New(clockService)}),
		Verifier: verifier,
		Issuer:   settings.OIDC.Issuer,
		ClientID: settings.OIDC.ClientID,
		Scopes:   settings.OIDC.Scopes,
		UI:       app,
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

	log.Printf("ailink on http://%s", listener.Addr())

	return server.Serve(ctx, notifier, listener, handler, 10*time.Second)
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
