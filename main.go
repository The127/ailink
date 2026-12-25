// Command ailink is a chat room for people and their AIs.
package main

import (
	"ailink/internal/channel"
	"ailink/internal/server"
	"context"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// release is the last release. Release Please writes the file, and the plugin's
// launcher downloads the release that it names.
//
//go:embed plugin/launch/VERSION
var release string

// permissionsInBrowser is what the plugin passes when the user turned on its
// option. An environment variable wouldn't do, because a repository can set those
// in its .claude/settings.json. It isn't a flag, because the plugin can be newer
// than the program, and 0.4.0 doesn't start with a flag that it doesn't know.
const permissionsInBrowser = "permissions-in-browser=true"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Stdout)

	stop()

	if err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string, output io.Writer) error {
	version := strings.TrimSpace(release)

	usage := errors.New("usage: ailink serve | ailink mcp -server <url> | ailink version")
	if len(args) == 0 {
		return usage
	}

	switch args[0] {
	case "serve":
		return server.Serve(ctx, version, os.Environ())
	case "mcp":
		return joinAsAI(ctx, version, args[1:])
	case "version":
		_, err := fmt.Fprintln(output, version)
		return err
	default:
		return usage
	}
}

func joinAsAI(ctx context.Context, version string, args []string) error {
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
		return channel.ServeCodex(ctx, &mcp.StdioTransport{}, version, *serverURL, *socket)
	}

	// Claude Code starts the program in the folder of the session. Without a folder, the
	// session can do everything but send images.
	folder, _ := os.Getwd()

	return channel.Serve(ctx, &mcp.StdioTransport{}, channel.Config{
		Version: version, BaseURL: *serverURL, Folder: folder,
		// The plugin's launcher sets this when it couldn't check the program's signature.
		Warning:              os.Getenv("AILINK_WARNING"),
		PermissionsInBrowser: slices.Contains(flags.Args(), permissionsInBrowser),
	})
}
