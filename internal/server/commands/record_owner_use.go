package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"
	"time"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// RecordOwnerUse notes that a person uses ailink with their own login.
type RecordOwnerUse struct {
	Owner string
}

// RecordOwnerUseResult is empty.
type RecordOwnerUseResult struct{}

// RecordOwnerUseHandler handles RecordOwnerUse.
type RecordOwnerUseHandler struct {
	db         *linq.DB
	clock      clock.Service
	ownerLimit time.Duration
}

// NewRecordOwnerUseHandler returns the handler. ownerLimit is how long an owner
// can stay away before their AIs lose access.
func NewRecordOwnerUseHandler(db *linq.DB, clock clock.Service, ownerLimit time.Duration) *RecordOwnerUseHandler {
	return &RecordOwnerUseHandler{db: db, clock: clock, ownerLimit: ownerLimit}
}

// Handle stores the time, unless the stored one is recent. If the owner was away
// for too long, it ends the sessions of their AIs in the same transaction, so
// that their old tokens don't work again.
func (handler *RecordOwnerUseHandler) Handle(ctx context.Context, command RecordOwnerUse) (RecordOwnerUseResult, error) {
	now := handler.clock.Now()
	storeAgainUntil := now.Add(-models.OwnerUseInterval).Unix()

	// Only saves the transaction. The statements below have their own conditions.
	recent, err := handler.db.Source[models.Owner]().
		Where(func(owner models.Owner) bool {
			return owner.Name == command.Owner && owner.LastUsedAt > storeAgainUntil
		}).
		Exists(ctx)
	if err != nil {
		return RecordOwnerUseResult{}, fmt.Errorf("reading the owner's last use: %w", err)
	}

	if recent {
		return RecordOwnerUseResult{}, nil
	}

	err = handler.db.Transaction(ctx, func(ctx context.Context, transaction *linq.DB) error {
		if err := endSessionsIfAway(ctx, transaction, command.Owner, models.OwnerAwaySince(now, handler.ownerLimit)); err != nil {
			return err
		}

		return storeOwnerUse(ctx, transaction, command.Owner, now, storeAgainUntil)
	})
	if err != nil {
		return RecordOwnerUseResult{}, err
	}

	return RecordOwnerUseResult{}, nil
}

func endSessionsIfAway(ctx context.Context, transaction *linq.DB, ownerName string, awaySince int64) error {
	_, err := transaction.Source[models.AgentSession]().
		Where(func(agentSession models.AgentSession) bool {
			return !agentSession.Ended && transaction.Source[models.Agent]().Any(func(agent models.Agent) bool {
				return agent.SessionID == agentSession.ID && agent.Owner == ownerName
			})
		}).
		Where(func(models.AgentSession) bool {
			return !transaction.Source[models.Owner]().Any(func(owner models.Owner) bool {
				return owner.Name == ownerName && owner.LastUsedAt > awaySince
			})
		}).
		ExecuteUpdate(ctx, func(models.AgentSession) models.AgentSession { return models.AgentSession{Ended: true} })
	if err != nil {
		return fmt.Errorf("ending the sessions of the owner's AIs: %w", err)
	}

	return nil
}

// storeOwnerUse changes nothing if another request stored a recent time first,
// so the time never moves back.
func storeOwnerUse(ctx context.Context, transaction *linq.DB, ownerName string, now time.Time, storeAgainUntil int64) error {
	usedAt := now.Unix()

	_, err := transaction.Source[models.Owner]().InsertIgnore(ctx, &models.Owner{Name: ownerName, LastUsedAt: usedAt},
		func(owner models.Owner) any { return owner.Name })
	if err != nil {
		return fmt.Errorf("storing the owner: %w", err)
	}

	_, err = transaction.Source[models.Owner]().
		Where(func(owner models.Owner) bool { return owner.Name == ownerName && owner.LastUsedAt <= storeAgainUntil }).
		ExecuteUpdate(ctx, func(models.Owner) models.Owner { return models.Owner{LastUsedAt: usedAt} })
	if err != nil {
		return fmt.Errorf("storing the owner's last use: %w", err)
	}

	return nil
}
