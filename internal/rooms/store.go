package rooms

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/The127/golinq/dialect/sqlite"
	"github.com/The127/golinq/linq"
	_ "modernc.org/sqlite" // registers the "sqlite" driver

	_ "ailink/internal/rooms/migrations" // registers the schema changes
)

// ErrNoRoom says that there is no room with that ID.
var ErrNoRoom = errors.New("there is no such room")

// Store keeps rooms in SQLite. It is safe for concurrent use.
type Store struct {
	connection *sql.DB
	db         *linq.DB

	mutex sync.Mutex
	// posted is closed and replaced on every post to wake all readers.
	posted chan struct{}
	// lastHeard is when each AI last waited for mentions.
	lastHeard map[int]time.Time
}

// Open opens the database in the file at path, and creates it first if there is none.
func Open(ctx context.Context, path string) (*Store, error) {
	connection, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", path, err)
	}
	// SQLite takes one writer at a time, so more connections only wait on each other.
	connection.SetMaxOpenConns(1)
	db := linq.Open(connection, sqlite.Dialect{})
	if err := ConfigureModel(db); err != nil {
		_ = connection.Close()
		return nil, err
	}
	if err := db.Migrate(ctx); err != nil {
		_ = connection.Close()
		return nil, fmt.Errorf("migrating %s: %w", path, err)
	}
	return &Store{connection: connection, db: db, posted: make(chan struct{}), lastHeard: map[int]time.Time{}}, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.connection.Close() }

// OpenRoom creates a room.
func (s *Store) OpenRoom(ctx context.Context, name, openedBy string) (Room, error) {
	room := &Room{Name: name, OpenedBy: openedBy, OpenedAt: time.Now().UTC()}
	if err := insert(ctx, s.db, room); err != nil {
		return Room{}, fmt.Errorf("opening the room: %w", err)
	}
	return *room, nil
}

// Rooms returns every room, the newest first.
func (s *Store) Rooms(ctx context.Context) ([]Room, error) {
	return s.db.Source[Room]().OrderByDescending(func(r Room) any { return r.ID }).ToList(ctx)
}

// Post appends a message to a room's thread.
func (s *Store) Post(ctx context.Context, roomID int, author, text string) (Message, error) {
	message := &Message{RoomID: roomID, Author: author, Text: text, SentAt: time.Now().UTC()}
	err := insert(ctx, s.db, message)
	if errors.Is(err, linq.ErrForeignKeyViolation) {
		return Message{}, ErrNoRoom
	}
	if err != nil {
		return Message{}, fmt.Errorf("storing the message: %w", err)
	}
	s.wakeReaders()
	return *message, nil
}

// Messages returns what was said in the room after the message afterID. If there
// is nothing yet, it waits until there is or until ctx is done.
func (s *Store) Messages(ctx context.Context, roomID, afterID int) ([]Message, error) {
	if err := s.requireRoom(ctx, roomID); err != nil {
		return nil, err
	}
	for {
		// Taken before reading, so that a post in between still wakes this reader.
		posted := s.nextPost()
		messages, err := s.db.Source[Message]().
			Where(func(m Message) bool { return m.RoomID == roomID && m.ID > afterID }).
			OrderBy(func(m Message) any { return m.ID }).
			ToList(ctx)
		if err != nil || len(messages) > 0 {
			return messages, err
		}
		select {
		case <-posted:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func (s *Store) requireRoom(ctx context.Context, roomID int) error {
	_, err := findRoom(ctx, s.db, roomID)
	return err
}

func findRoom(ctx context.Context, db *linq.DB, roomID int) (Room, error) {
	found, err := db.Source[Room]().Where(func(r Room) bool { return r.ID == roomID }).ToList(ctx)
	if err == nil && len(found) == 0 {
		return Room{}, ErrNoRoom
	}
	if err != nil {
		return Room{}, err
	}
	return found[0], nil
}

func insert[T any](ctx context.Context, db *linq.DB, entity *T) error {
	session := db.NewSession()
	if err := session.Add(entity); err != nil {
		return err
	}
	return session.SaveChanges(ctx)
}

func (s *Store) nextPost() <-chan struct{} {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.posted
}

func (s *Store) wakeReaders() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	close(s.posted)
	s.posted = make(chan struct{})
}
