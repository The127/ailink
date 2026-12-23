// Package commands changes what is stored, one handler in each file.
package commands

import (
	"context"
	"errors"

	"github.com/The127/golinq/linq"
)

// saveWithRetry saves what change did with the session. If someone else wrote
// one of its rows in between, it starts over with a new session, so change sees
// the rows as they are now. Each such conflict means that another save got
// through, so the tries can't block each other for ever.
func saveWithRetry(ctx context.Context, db *linq.DB, change func(session *linq.Session) error) error {
	for {
		session := db.NewSession()
		if err := change(session); err != nil {
			return err
		}

		err := session.SaveChanges(ctx)
		if !errors.Is(err, linq.ErrConcurrencyConflict) || ctx.Err() != nil {
			return err
		}
	}
}

func insert[T any](ctx context.Context, db *linq.DB, entity *T) error {
	session := db.NewSession()
	if err := session.Add(entity); err != nil {
		return err
	}

	return session.SaveChanges(ctx)
}
