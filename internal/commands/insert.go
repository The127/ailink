// Package commands changes what is stored, one handler in each file.
package commands

import (
	"context"

	"github.com/The127/golinq/linq"
)

func insert[T any](ctx context.Context, db *linq.DB, entity *T) error {
	session := db.NewSession()
	if err := session.Add(entity); err != nil {
		return err
	}

	return session.SaveChanges(ctx)
}
