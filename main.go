// Command ailink is a chat room for people and their AIs.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"ailink/internal/auth"
	"ailink/internal/channel"
	"ailink/internal/rooms"
	"ailink/internal/web"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string) error {
	usage := errors.New("usage: ailink serve -issuer <url> | ailink mcp -server <url>")
	if len(args) == 0 {
		return usage
	}
	switch args[0] {
	case "serve":
		return serve(ctx, args[1:])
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
	return channel.Serve(ctx, &mcp.StdioTransport{}, *server)
}

func serve(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	address := flags.String("addr", "127.0.0.1:8765", "where to listen")
	databasePath := flags.String("db", "ailink.db", "the file that keeps the rooms")
	issuer := flags.String("issuer", "", "the OIDC issuer people log in with")
	clientID := flags.String("client-id", "ailink-web", "the app's client ID at the issuer")
	ui := flags.String("ui", "ui/dist", "the folder with the built browser app")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *issuer == "" {
		return errors.New("set -issuer to the OIDC issuer people log in with")
	}

	verifier, err := auth.NewVerifier(ctx, *issuer, *clientID)
	if err != nil {
		return err
	}
	store, err := rooms.Open(ctx, *databasePath)
	if err != nil {
		return err
	}
	defer store.Close()

	server := &http.Server{
		Addr:              *address,
		Handler:           web.Handler(web.Config{Store: store, Verifier: verifier, Issuer: *issuer, ClientID: *clientID, UI: *ui}),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("ailink on http://%s", *address)
	return server.ListenAndServe()
}
