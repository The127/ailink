// Command ailink is a chat room for people and their AIs.
package main

import (
	"ailink/internal/api"
	"ailink/internal/auth"
	"ailink/internal/channel"
	"ailink/internal/config"
	"ailink/internal/db"
	"ailink/internal/hub"
	"ailink/internal/setup"
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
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

	verifier, err := auth.NewVerifier(ctx, settings.OIDC.Issuer, settings.OIDC.ClientID)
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
		UI:       settings.UI.Dir,
	})

	server := &http.Server{
		Addr: settings.ListenAddress, Handler: handler, ReadHeaderTimeout: 5 * time.Second,
		// Requests that wait for messages end when ctx does.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}

	go func() {
		<-ctx.Done()

		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdown); err != nil {
			log.Printf("shutting down: %v", err)
		}
	}()

	log.Printf("ailink on http://%s", settings.ListenAddress)

	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}
