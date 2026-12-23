package commands

import (
	"context"
	"errors"
	"fmt"

	"github.com/The127/golinq/linq"
)

// saveWithRetry saves what change did with the session. If someone else wrote
// one of its rows in between, it starts over with a new session, so change sees
// the rows as they are now. Each such conflict means that another save got
// through, so the tries can't block each other for ever.
//
// An error of change passes through as it is, unless it is a conflict too. If the save itself fails, the
// error starts with action, like "removing the AI".
func saveWithRetry(ctx context.Context, db *linq.DB, action string, change func(session *linq.Session) error) error {
	for {
		session := db.NewSession()

		err := change(session)
		if err != nil && !errors.Is(err, linq.ErrConcurrencyConflict) {
			return err
		}

		if err == nil {
			err = session.SaveChanges(ctx)
		}

		if err == nil {
			return nil
		}

		if !errors.Is(err, linq.ErrConcurrencyConflict) || ctx.Err() != nil {
			return fmt.Errorf("%s: %w", action, err)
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
