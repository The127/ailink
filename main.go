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
	"context"
	"errors"
	"flag"
	"fmt"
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
	usage := errors.New("usage: ailink serve | ailink backup > <file> | ailink mcp -server <url>")
	if len(args) == 0 {
		return usage
	}

	switch args[0] {
	case "serve":
		return serve(ctx)
	case "backup":
		return backUp(ctx)
	case "mcp":
		return joinAsAI(ctx, args[1:])
	default:
		return usage
	}
}

func backUp(ctx context.Context) error {
	database, err := config.LoadDatabase(os.Environ())
	if err != nil {
		return err
	}

	return db.Backup(ctx, database.Path, os.Stdout)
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

	provider, err := connectProvider(ctx, settings)
	if err != nil {
		return err
	}

	database, closeDatabase, err := db.Open(ctx, settings.Database.Path)
	if err != nil {
		return err
	}

	defer func() { _ = closeDatabase() }()

	clockService := clock.NewSystemClock()
	randomService := random.NewCryptoRandom()
	handler := api.Handler(api.Config{
		Mediator: setup.Mediator(setup.Services{
			DB: database, Clock: clockService, Random: randomService, Hub: hub.New(clockService), Renewer: provider,
		}),
		Provider:  provider,
		Random:    randomService,
		PublicURL: settings.PublicURL,
		UI:        settings.UI.Dir,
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

func connectProvider(ctx context.Context, settings config.Config) (*auth.Provider, error) {
	var key []byte

	if settings.OIDC.ClientKeyFile != "" {
		var err error

		key, err = os.ReadFile(settings.OIDC.ClientKeyFile)
		if err != nil {
			return nil, fmt.Errorf("reading the client key: %w", err)
		}
	}

	return auth.New(ctx, auth.Settings{
		Issuer: settings.OIDC.Issuer, ClientID: settings.OIDC.ClientID,
		ClientKey: key, ClientKeyID: settings.OIDC.ClientKeyID, ClientSecret: settings.OIDC.ClientSecret,
		UsernameClaim: settings.OIDC.UsernameClaim, PublicURL: settings.PublicURL,
	})
}
