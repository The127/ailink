package queries

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/The127/golinq/linq"
)

// ListPrivateNews asks which of a person's own AIs wrote to them in private, in every
// room, as long as the person hasn't read it.
type ListPrivateNews struct {
	Owner string
}

// ListPrivateNewsResult holds one entry for each AI, the one with the oldest last message first.
type ListPrivateNewsResult struct {
	News []models.PrivateNews
}

// ListPrivateNewsHandler handles ListPrivateNews.
type ListPrivateNewsHandler struct {
	db *linq.DB
}

// NewListPrivateNewsHandler returns the handler.
func NewListPrivateNewsHandler(db *linq.DB) *ListPrivateNewsHandler {
	return &ListPrivateNewsHandler{db: db}
}

// Handle reads the news.
func (handler *ListPrivateNewsHandler) Handle(ctx context.Context, query ListPrivateNews) (ListPrivateNewsResult, error) {
	news, err := privateNewsOf(handler.db, query.Owner).
		OrderBy(func(news models.PrivateNews) any { return news.NewestMessageID }).
		ToList(ctx)
	if err != nil {
		return ListPrivateNewsResult{}, fmt.Errorf("listing what is new in private: %w", err)
	}

	return ListPrivateNewsResult{News: news}, nil
}
