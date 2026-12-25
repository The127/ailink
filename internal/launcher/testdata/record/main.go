// Command record stands in for ailink. It writes down how Claude Code started it.
package main

import (
	"context"
	"encoding/json"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	folder, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	data, err := json.Marshal(map[string]any{"arguments": os.Args[1:], "environment": os.Environ(), "folder": folder})
	if err != nil {
		log.Fatal(err)
	}

	path := os.Getenv("RECORD_TO")

	if err := os.WriteFile(path+".part", data, 0o600); err != nil {
		log.Fatal(err)
	}

	// The test waits for the file, so it may only appear once it is complete.
	if err := os.Rename(path+".part", path); err != nil {
		log.Fatal(err)
	}

	// Claude Code doesn't start a server again in the next session if it failed.
	server := mcp.NewServer(&mcp.Implementation{Name: "record", Version: "1"}, nil)
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
