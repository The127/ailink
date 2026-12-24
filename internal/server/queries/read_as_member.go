package queries

import (
	"ailink/internal/server/models"
	"context"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// readAsMember runs read for someone who is in the room. It is one transaction, so
// everything that read finds was there while they were in it.
func readAsMember(ctx context.Context, db *linq.DB, roomID uuid.UUID, person string, read func(ctx context.Context, transaction *linq.DB) error) error {
	return db.Transaction(ctx, func(ctx context.Context, transaction *linq.DB) error {
		if _, err := models.ReadMember(ctx, transaction.NewSession(), roomID, person); err != nil {
			return err
		}

		return read(ctx, transaction)
	})
}
