package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// actAsMember lets the session go on only for someone who is in the room. It
// raises the version of their membership, so the save fails if they are removed
// before it, and saveWithRetry then finds that they are gone.
func actAsMember(ctx context.Context, session *linq.Session, roomID uuid.UUID, person string) error {
	member, err := models.ReadMember(ctx, session, roomID, person)
	if err != nil {
		return err
	}

	if err := session.RaiseVersion(member); err != nil {
		return fmt.Errorf("raising the version of the membership: %w", err)
	}

	return nil
}

// inRoomAsMember runs work in one transaction, for someone who is in the room. It
// is for work that doesn't save a session, which actAsMember can't guard. Nobody
// can remove the person while the transaction runs.
func inRoomAsMember(ctx context.Context, db *linq.DB, roomID uuid.UUID, person string, work func(ctx context.Context, transaction *linq.DB) error) error {
	return db.Transaction(ctx, func(ctx context.Context, transaction *linq.DB) error {
		if _, err := models.ReadMember(ctx, transaction.NewSession(), roomID, person); err != nil {
			return err
		}

		return work(ctx, transaction)
	})
}
