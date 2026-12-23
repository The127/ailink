// Command testissuer serves an OIDC issuer for the API tests, and writes its
// address to a file that Hurl reads.
package main

import (
	"ailink/internal/auth/authtest"
	"context"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	address := flag.String("addr", "127.0.0.1:0", "where to listen, with port 0 for a free one")
	variables := flag.String("variables", "", "the file to write its address to")
	clientKey := flag.String("client-key", "", "the file to write the client's private key to")

	flag.Parse()

	var listening net.ListenConfig

	listener, err := listening.Listen(context.Background(), "tcp", *address)
	if err != nil {
		return err
	}

	url := "http://" + listener.Addr().String()

	issuer, err := authtest.New(url)
	if err != nil {
		return err
	}

	if err := os.WriteFile(*clientKey, issuer.ClientKey(), 0o600); err != nil {
		return err
	}

	// Last, so that whoever reads this line finds the key too.
	if err := os.WriteFile(*variables, []byte("issuer="+url+"\n"), 0o600); err != nil {
		return err
	}

	server := &http.Server{Handler: issuer, ReadHeaderTimeout: 5 * time.Second}

	return server.Serve(listener)
}
