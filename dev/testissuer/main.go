// Command testissuer serves an OIDC issuer for the API tests, and writes tokens
// for two users to a file that Hurl reads.
package main

import (
	"ailink/internal/auth/authtest"
	"flag"
	"fmt"
	"log"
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
	address := flag.String("addr", "127.0.0.1:8799", "where to listen")
	variables := flag.String("variables", "", "the file to write the tokens to")

	flag.Parse()

	issuer, err := authtest.New("http://" + *address)
	if err != nil {
		return err
	}

	var lines strings.Builder

	for _, username := range []string{"karo", "sam"} {
		token, err := issuer.Sign(username, nil)
		if err != nil {
			return err
		}

		fmt.Fprintf(&lines, "%s_token=%s\n", username, token)
	}

	if err := os.WriteFile(*variables, []byte(lines.String()), 0o600); err != nil {
		return err
	}

	server := &http.Server{Addr: *address, Handler: issuer, ReadHeaderTimeout: 5 * time.Second}

	return server.ListenAndServe()
}
