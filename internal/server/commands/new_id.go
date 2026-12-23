package commands

import (
	"fmt"

	"github.com/gofrs/uuid/v5"
)

// newID makes the ID of what a command stores. purpose names that in the error,
// like "the room".
func newID(idGenerator uuid.Generator, purpose string) (uuid.UUID, error) {
	id, err := idGenerator.NewV7()
	if err != nil {
		return uuid.Nil, fmt.Errorf("making an ID for %s: %w", purpose, err)
	}

	return id, nil
}
