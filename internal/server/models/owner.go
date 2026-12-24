package models

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/The127/golinq/linq"
)

// OwnerUseInterval is how old Owner.LastUsedAt gets before it is stored again,
// because the browser asks all the time.
const OwnerUseInterval = 24 * time.Hour

// Owner is a person who used ailink with their own login. Everyone who can have
// an AI has one, because it takes a login to invite an AI. Someone who was only
// invited into a room has none.
type Owner struct {
	Name string
	// LastUsedAt is in Unix seconds. The person may have used ailink up to
	// OwnerUseInterval later.
	LastUsedAt int64
}

// OwnerAwaySince is the last LastUsedAt with which an owner's AIs lose their
// access at now. It allows for the uses that weren't stored, so that nobody
// loses an AI before limit is over.
func OwnerAwaySince(now time.Time, limit time.Duration) int64 {
	return now.Add(-limit - OwnerUseInterval).Unix()
}

// AgentHasAccess matches the AIs whose owner used ailink after awaySince and
// whose session wasn't ended. An owner without a stored use counts as away. It
// is one condition, so that an owner who comes back in between can't mix the
// old state with the new one.
func AgentHasAccess(db *linq.DB, awaySince int64) linq.Predicate[Agent] {
	return linq.NewPredicate(func(agent Agent) bool {
		return !agent.Session.Row.Ended && db.Source[Owner]().Any(func(owner Owner) bool {
			return owner.Name == agent.Owner && owner.LastUsedAt > awaySince
		})
	})
}

// AgentAccessError is what a handler returns if it needs the wanted AI to have
// access and reading it failed with err.
func AgentAccessError(ctx context.Context, db *linq.DB, wanted linq.Predicate[Agent], err error) error {
	if !errors.Is(err, linq.ErrNotFound) {
		return AgentReadError(err)
	}

	found, err := db.Source[Agent]().Where(wanted).Exists(ctx)
	if err != nil {
		return fmt.Errorf("reading the AI: %w", err)
	}

	if !found {
		return ErrNoAgent
	}

	return ErrOwnerAway
}
