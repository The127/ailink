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

	"ailink/internal/auth"
	"ailink/internal/rooms"
	"ailink/internal/web"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("ailink", flag.ContinueOnError)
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
