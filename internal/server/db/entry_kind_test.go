package db_test

import (
	"ailink/internal/server/db"
	"ailink/internal/server/models"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/The127/golinq/linq"
)

func TestTheDatabaseTakesOnlyEntriesWhoseFieldsFitTheirKind(t *testing.T) {
	t.Parallel()

	// arrange
	database, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "ailink.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	room := &models.Room{ID: uuid.Must(uuid.NewV7()), Name: "login", OpenedBy: "karo", OpenedAt: time.Now()}
	session := database.NewSession()
	require.NoError(t, session.Add(room))
	require.NoError(t, session.SaveChanges(t.Context()))

	store := func(entry models.Message) error {
		entry.ID, entry.RoomID, entry.Author, entry.SentAt = uuid.Must(uuid.NewV7()), room.ID, "karo", time.Now()

		session := database.NewSession()
		require.NoError(t, session.Add(&entry))

		return session.SaveChanges(t.Context())
	}
	reference := func() *uuid.UUID {
		id := uuid.Must(uuid.NewV7())
		return &id
	}
	joined, agentName := models.Joined, "karo/api"

	// Each has only the fields that make up its kind. They are made anew each time,
	// because a question is approved, answered and deleted once.
	fitting := map[models.EntryKind]func() models.Message{
		models.WrittenEntry:  func() models.Message { return models.Message{} },
		models.AnswerEntry:   func() models.Message { return models.Message{Answers: reference()} },
		models.ApprovalEntry: func() models.Message { return models.Message{Approves: reference(), ApprovesFor: &agentName} },
		models.EventEntry:    func() models.Message { return models.Message{Event: &joined} },
		models.DeletionEntry: func() models.Message { return models.Message{Deletes: reference()} },
	}
	extras := []struct {
		name      string
		add       func(entry *models.Message)
		allowedIn []models.EntryKind
	}{
		{"text", func(entry *models.Message) { entry.Text = "hi" }, []models.EntryKind{models.WrittenEntry, models.AnswerEntry, models.ApprovalEntry}},
		{"waits for", func(entry *models.Message) { entry.WaitsFor = "sam/web" }, []models.EntryKind{models.WrittenEntry, models.AnswerEntry, models.ApprovalEntry}},
		{"let through to", func(entry *models.Message) { entry.LetThroughTo = "karo/ci" }, []models.EntryKind{models.WrittenEntry, models.AnswerEntry, models.ApprovalEntry}},
		{"over the limit for", func(entry *models.Message) { entry.OverLimitFor = "karo/ci" }, []models.EntryKind{models.WrittenEntry}},
		{"deleted", func(entry *models.Message) { entry.Deleted = true }, []models.EntryKind{models.WrittenEntry, models.AnswerEntry}},
		{"choices", func(entry *models.Message) { entry.Choices = "a\nb" }, []models.EntryKind{models.WrittenEntry}},
		{"replies to", func(entry *models.Message) { entry.RepliesTo = reference() }, []models.EntryKind{models.WrittenEntry}},
		{"choice", func(entry *models.Message) { entry.Choice = "a" }, []models.EntryKind{models.AnswerEntry}},
		{"answers", func(entry *models.Message) { entry.Answers = reference() }, []models.EntryKind{models.AnswerEntry}},
		{"approves", func(entry *models.Message) { entry.Approves = reference() }, []models.EntryKind{models.ApprovalEntry}},
		{"approves for", func(entry *models.Message) { entry.ApprovesFor = &agentName }, []models.EntryKind{models.ApprovalEntry}},
		{"event", func(entry *models.Message) { entry.Event = &joined }, []models.EntryKind{models.EventEntry}},
		{"deletes", func(entry *models.Message) { entry.Deletes = reference() }, []models.EntryKind{models.DeletionEntry}},
	}

	for kind, newEntry := range fitting {
		// act
		entry := newEntry()
		entry.Kind = kind
		errFitting := store(entry)

		// assert
		require.NoError(t, errFitting, kind)

		for _, extra := range extras {
			// act
			entry := newEntry()
			entry.Kind = kind
			extra.add(&entry)
			errExtra := store(entry)

			// assert
			if slices.Contains(extra.allowedIn, kind) {
				require.NoError(t, errExtra, "%s with %s", kind, extra.name)
			} else {
				require.ErrorIs(t, errExtra, linq.ErrCheckViolation, "%s with %s", kind, extra.name)
			}
		}

		if kind != models.WrittenEntry {
			require.ErrorIs(t, store(models.Message{Kind: kind}), linq.ErrCheckViolation, "%s without its fields", kind)
		}
	}

	assert.ErrorIs(t, store(models.Message{Text: "hi"}), linq.ErrCheckViolation, "no kind")
	assert.ErrorIs(t, store(models.Message{Kind: "poll", Text: "hi"}), linq.ErrCheckViolation, "an unknown kind")
	assert.ErrorIs(t, store(models.Message{Kind: models.ApprovalEntry, Approves: reference()}), linq.ErrCheckViolation, "an approval for no AI")
}
