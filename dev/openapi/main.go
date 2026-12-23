// Command openapi prints the OpenAPI document of the API.
package main

import (
	"ailink/internal/server/api"
	"log"
	"os"
)

func main() {
	document, err := api.Document()
	if err != nil {
		log.Fatal(err)
	}

	if _, err := os.Stdout.Write(append(document, '\n')); err != nil {
		log.Fatal(err)
	}
}
