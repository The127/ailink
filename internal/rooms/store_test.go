package rooms_test

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"ailink/internal/rooms"
)

func openStore(t *testing.T, path string) *rooms.Store {
	store, err := rooms.Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func newStore(t *testing.T) *rooms.Store { return openStore(t, filepath.Join(t.TempDir(), "a.db")) }

func within(t *testing.T, wait time.Duration) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	t.Cleanup(cancel)
	return ctx
}

func openRoom(t *testing.T, store *rooms.Store, name string) rooms.Room {
	room, err := store.OpenRoom(context.Background(), name, "karo")
	if err != nil {
		t.Fatal(err)
	}
	return room
}

func TestNewestRoomComesFirst(t *testing.T) {
	store := newStore(t)
	openRoom(t, store, "first")
	openRoom(t, store, "second")

	all, err := store.Rooms(context.Background())

	if err != nil || len(all) != 2 || all[0].Name != "second" || all[0].OpenedBy != "karo" || all[0].OpenedAt.IsZero() {
		t.Fatalf("got %+v, %v", all, err)
	}
}

func TestMessagesStayInTheirRoom(t *testing.T) {
	store := newStore(t)
	login, upload := openRoom(t, store, "login"), openRoom(t, store, "upload")
	if _, err := store.Post(context.Background(), upload.ID, "sam", "elsewhere"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Post(context.Background(), login.ID, "sam", "here"); err != nil {
		t.Fatal(err)
	}

	messages, err := store.Messages(within(t, time.Second), login.ID, 0)

	if err != nil || len(messages) != 1 || messages[0].Text != "here" {
		t.Fatalf("got %+v, %v", messages, err)
	}
}

func TestAMessageNeedsARoom(t *testing.T) {
	_, err := newStore(t).Post(context.Background(), 42, "sam", "hello?")

	if !errors.Is(err, rooms.ErrNoRoom) {
		t.Fatalf("got %v", err)
	}
}

func TestReadingAMissingRoomFails(t *testing.T) {
	_, err := newStore(t).Messages(within(t, time.Second), 42, 0)

	if !errors.Is(err, rooms.ErrNoRoom) {
		t.Fatalf("got %v", err)
	}
}

func TestAWaitingReaderWakesOnAPost(t *testing.T) {
	store := newStore(t)
	room := openRoom(t, store, "login")
	time.AfterFunc(20*time.Millisecond, func() { _, _ = store.Post(context.Background(), room.ID, "sam", "hi") })

	messages, err := store.Messages(within(t, 2*time.Second), room.ID, 0)

	if err != nil || len(messages) != 1 {
		t.Fatalf("got %+v, %v", messages, err)
	}
}

func TestConcurrentPostsAllArriveOnce(t *testing.T) {
	store := newStore(t)
	room := openRoom(t, store, "login")
	var posts sync.WaitGroup
	for range 30 {
		posts.Go(func() {
			if _, err := store.Post(context.Background(), room.ID, "sam", "x"); err != nil {
				t.Error(err)
			}
		})
	}
	posts.Wait()

	messages, err := store.Messages(within(t, time.Second), room.ID, 0)

	seen := map[int]bool{}
	for _, message := range messages {
		seen[message.ID] = true
	}
	if err != nil || len(seen) != 30 {
		t.Fatalf("got %d, %v", len(seen), err)
	}
}

func TestRoomsSurviveARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	before := openStore(t, path)
	openRoom(t, before, "login")
	if err := before.Close(); err != nil {
		t.Fatal(err)
	}

	all, err := openStore(t, path).Rooms(context.Background())

	if err != nil || len(all) != 1 {
		t.Fatalf("got %+v, %v", all, err)
	}
}
