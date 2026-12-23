// Command testissuer serves an OIDC issuer for the API tests, and writes tokens
// for three users and its own address to a file that Hurl reads.
package main

import (
	"ailink/internal/server/auth/authtest"
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	address := flag.String("addr", "127.0.0.1:0", "where to listen, with port 0 for a free one")
	variables := flag.String("variables", "", "the file to write the tokens to")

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

	var lines strings.Builder

	for _, username := range []string{"karo", "sam", "lea"} {
		token, err := issuer.Sign(username, nil)
		if err != nil {
			return err
		}

		fmt.Fprintf(&lines, "%s_token=%s\n", username, token)
	}

	// Last, so that whoever reads this line finds the tokens too.
	fmt.Fprintf(&lines, "issuer=%s\n", url)

	if err := os.WriteFile(*variables, []byte(lines.String()), 0o600); err != nil {
		return err
	}

	server := &http.Server{Handler: issuer, ReadHeaderTimeout: 5 * time.Second}

	return server.Serve(listener)
}
