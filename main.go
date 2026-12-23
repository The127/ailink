// Command ailink is a chat room for people and their AIs.
package main

import (
	"ailink/internal/channel"
	"ailink/internal/server"
	"context"
	"errors"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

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
		return server.Serve(ctx, os.Environ())
	case "mcp":
		return joinAsAI(ctx, args[1:])
	default:
		return usage
	}
}

func joinAsAI(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("mcp", flag.ContinueOnError)

	socket := flags.String("codex-socket", "", "absolute path to the local Codex app-server socket")

	serverURL := flags.String("server", "", "the ailink server, like https://ailink.example.com")
	if err := flags.Parse(args); err != nil {
		return err
	}

	if err := channel.CheckServerURL(*serverURL); err != nil {
		return err
	}

	if *socket != "" {
		return channel.ServeCodex(ctx, &mcp.StdioTransport{}, *serverURL, *socket)
	}

	// The plugin's launcher sets this when it couldn't check the program's signature.
	return channel.Serve(ctx, &mcp.StdioTransport{}, *serverURL, os.Getenv("AILINK_WARNING"))
}
