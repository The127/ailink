package db_test

import (
	"ailink/internal/server/db"
	"ailink/internal/server/models"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/The127/golinq/dialect/sqlite"
	"github.com/The127/golinq/linq"
	"github.com/The127/golinq/migrate"
)

func TestADatabaseWithNumbersKeepsItsDataWithUUIDs(t *testing.T) {
	t.Parallel()

	// arrange
	path := filepath.Join(t.TempDir(), "ailink.db")
	before, err := os.ReadFile("testdata/before_uuids.sql")
	require.NoError(t, err)
	connection, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	_, err = connection.ExecContext(t.Context(), string(before))
	require.NoError(t, err)
	require.NoError(t, connection.Close())

	// act
	database, err := db.Open(t.Context(), path)

	// assert
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	session := database.NewSession()
	rooms, err := session.Source[models.Room]().AsNoTracking().OrderByDescending(func(room models.Room) any { return room.ID }).ToList(t.Context())
	require.NoError(t, err)
	messages, err := session.Source[models.Message]().AsNoTracking().OrderBy(func(storedMessage models.Message) any { return storedMessage.Position }).ToList(t.Context())
	require.NoError(t, err)
	agents, err := session.Source[models.Agent]().AsNoTracking().Include(func(storedAgent models.Agent) any { return storedAgent.Session }).ToList(t.Context())
	require.NoError(t, err)
	invites, err := session.Source[models.Invite]().AsNoTracking().ToList(t.Context())
	require.NoError(t, err)

	require.Len(t, rooms, 2)

	events, messages := split(messages)
	require.Len(t, messages, 4)
	require.Len(t, events, 2, "one for each person who wrote or opened the room, none for an AI")
	require.Len(t, agents, 1)
	require.Len(t, invites, 1)

	login, upload := rooms[1], rooms[0]
	assert.Equal(t, "login fails", login.Name, "the older room sorts last")
	assert.Equal(t, byte(7), login.ID.Version())

	for _, room := range rooms {
		assert.Nil(t, room.ClosedBy, "%s is open", room.Name)
		assert.Nil(t, room.ClosedAt, "%s is open", room.Name)
	}

	stamp, err := uuid.TimestampFromV7(login.ID)
	require.NoError(t, err)
	opened, err := stamp.Time()
	require.NoError(t, err)
	assert.WithinDuration(t, login.OpenedAt, opened, 2e6, "the ID tells when the room was opened")

	for _, message := range messages {
		made, err := uuid.TimestampFromV7(message.ID)
		require.NoError(t, err)
		occurredAt, err := made.Time()
		require.NoError(t, err)
		assert.WithinDuration(t, message.SentAt, occurredAt, 2e6, "the ID of %q tells when it was sent", message.Text)
	}

	assert.Equal(t, []int{2, 4, 6, 8}, []int{messages[0].Position, messages[1].Position, messages[2].Position, messages[3].Position})
	assert.Equal(t, []uuid.UUID{login.ID, login.ID, login.ID, upload.ID},
		[]uuid.UUID{messages[0].RoomID, messages[1].RoomID, messages[2].RoomID, messages[3].RoomID})
	assert.Equal(t, &messages[1].ID, messages[2].Approves, "the approval still points at its question")
	assert.Nil(t, messages[0].Approves)

	assert.Equal(t, login.ID, agents[0].RoomID)
	require.NotNil(t, agents[0].Session.Row, "the AI keeps its session")
	assert.Equal(t, 4, agents[0].Session.Row.LastReadPosition, "it has read as far as before")
	assert.Equal(t, 4, agents[0].Session.Row.AnsweredPosition, "what it has read counts as answered")
	assert.Equal(t, "token-hash", agents[0].Session.Row.TokenHash, "its token still works")
	assert.Equal(t, upload.ID, invites[0].RoomID)
	assert.False(t, invites[0].ImportSummary, "nobody chose a summary for an old code")

	for index, want := range []struct {
		position int
		person   string
		first    models.Message
	}{{1, "karo", messages[0]}, {7, "sam", messages[3]}} {
		event := events[index]
		assert.Equal(t, want.position, event.Position, "before the first message of %s", want.person)
		assert.Equal(t, want.first.RoomID, event.RoomID)
		assert.Equal(t, want.first.SentAt, event.SentAt)
		assert.Equal(t, want.person, event.Author)
		assert.Equal(t, models.Joined, *event.Event)
		assert.Empty(t, event.Text)
		assert.Equal(t, byte(7), event.ID.Version())
	}
}

func TestAISessionsSurviveTheWayBackAndForthAgain(t *testing.T) {
	t.Parallel()

	// arrange
	path := filepath.Join(t.TempDir(), "ailink.db")
	before, err := os.ReadFile("testdata/before_uuids.sql")
	require.NoError(t, err)
	connection, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	t.Cleanup(func() { _ = connection.Close() })
	connection.SetMaxOpenConns(1)
	_, err = connection.ExecContext(t.Context(), string(before))
	require.NoError(t, err)

	migrator := migrate.NewMigrator(connection, sqlite.Dialect{}, migrate.Registered())
	require.NoError(t, migrator.Update(t.Context(), "20261223122809_add_agent_sessions"))

	// act
	err = migrator.Update(t.Context(), "20261222213710_add_events")

	// assert
	require.NoError(t, err)

	var (
		tokenHash        string
		lastReadPosition int
	)

	require.NoError(t, connection.QueryRowContext(t.Context(), "SELECT token_hash, last_read_position FROM agents").Scan(&tokenHash, &lastReadPosition))
	assert.Equal(t, "token-hash", tokenHash)
	assert.Equal(t, 4, lastReadPosition)

	require.NoError(t, migrator.Update(t.Context(), "20261223122809_add_agent_sessions"))
	require.NoError(t, connection.QueryRowContext(t.Context(),
		"SELECT s.token_hash, s.last_read_position FROM agents a JOIN agent_sessions s ON s.id = a.session_id").Scan(&tokenHash, &lastReadPosition))
	assert.Equal(t, "token-hash", tokenHash)
	assert.Equal(t, 4, lastReadPosition)
}

func TestRoomsSurviveTheWayBackAndForthAgain(t *testing.T) {
	t.Parallel()

	// arrange
	path := filepath.Join(t.TempDir(), "ailink.db")
	before, err := os.ReadFile("testdata/before_uuids.sql")
	require.NoError(t, err)
	connection, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	t.Cleanup(func() { _ = connection.Close() })
	connection.SetMaxOpenConns(1)
	_, err = connection.ExecContext(t.Context(), string(before))
	require.NoError(t, err)

	migrator := migrate.NewMigrator(connection, sqlite.Dialect{}, migrate.Registered())
	require.NoError(t, migrator.Update(t.Context(), "20261223155920_add_room_closing"))
	_, err = connection.ExecContext(t.Context(), "UPDATE rooms SET closed_by = 'sam', closed_at = opened_at WHERE name = 'login fails'")
	require.NoError(t, err)

	// act
	errBack := migrator.Update(t.Context(), "20261223134023_add_ignored_questions")
	errForth := migrator.Update(t.Context(), "20261223155920_add_room_closing")

	// assert
	require.NoError(t, errBack)
	require.NoError(t, errForth)

	var openRooms, messagesInRooms int

	require.NoError(t, connection.QueryRowContext(t.Context(),
		"SELECT count(*) FROM rooms WHERE closed_by IS NULL AND closed_at IS NULL AND version = 0").Scan(&openRooms))
	assert.Equal(t, 2, openRooms, "the older version can't keep that a room was closed, so both are open")
	require.NoError(t, connection.QueryRowContext(t.Context(),
		"SELECT count(*) FROM messages m JOIN rooms r ON r.id = m.room_id").Scan(&messagesInRooms))
	assert.Equal(t, 6, messagesInRooms, "every message is still in its room")
}

func TestWhatWasSaidBeforeOwnersWereAskedDoesNotWait(t *testing.T) {
	t.Parallel()

	// arrange
	path := filepath.Join(t.TempDir(), "ailink.db")
	before, err := os.ReadFile("testdata/before_uuids.sql")
	require.NoError(t, err)
	connection, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	connection.SetMaxOpenConns(1)
	_, err = connection.ExecContext(t.Context(), string(before))
	require.NoError(t, err)

	migrator := migrate.NewMigrator(connection, sqlite.Dialect{}, migrate.Registered())
	require.NoError(t, migrator.Update(t.Context(), "20261223155920_add_room_closing"))
	_, err = connection.ExecContext(t.Context(), `INSERT INTO messages (id, room_id, author, text, sent_at)
		SELECT '01a3f2c0-0000-7000-8000-000000000001', room_id, 'sam', '@karo/api why?', '2026-12-22 14:00:00 +0000 UTC' FROM agents`)
	require.NoError(t, err)

	// act
	errForth := migrator.Update(t.Context(), "20261223165255_add_ask_first")
	errBack := migrator.Update(t.Context(), "20261223155920_add_room_closing")

	require.NoError(t, connection.Close())

	database, err := db.Open(t.Context(), path)

	// assert
	require.NoError(t, errForth)
	require.NoError(t, errBack)
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	messages, err := database.NewSession().Source[models.Message]().AsNoTracking().ToList(t.Context())
	require.NoError(t, err)
	assert.Len(t, messages, 8, "with the event that sam joined, which he had not got before")

	for _, message := range messages {
		assert.Empty(t, message.WaitsForNames(), message.Text)
	}

	agents, err := database.Source[models.Agent]().CountRows(t.Context())
	require.NoError(t, err)
	assert.EqualValues(t, 1, agents)
}

func TestTheTimeOfOwnersStartsWithTheMigration(t *testing.T) {
	t.Parallel()

	// arrange
	path := filepath.Join(t.TempDir(), "ailink.db")
	before, err := os.ReadFile("testdata/before_uuids.sql")
	require.NoError(t, err)
	connection, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	connection.SetMaxOpenConns(1)
	_, err = connection.ExecContext(t.Context(), string(before))
	require.NoError(t, err)

	migrator := migrate.NewMigrator(connection, sqlite.Dialect{}, migrate.Registered())
	require.NoError(t, migrator.Update(t.Context(), "20261223165255_add_ask_first"))
	// lea has an open invite and no AI yet.
	_, err = connection.ExecContext(t.Context(), `INSERT INTO invites (id, code_hash, room_id, owner, agent_name, expires_at, used, version)
		SELECT '01a3f2c0-0000-7000-8000-000000000001', 'hash', room_id, 'lea', 'cli', 1, false, 0 FROM agents`)
	require.NoError(t, err)

	var agentOwner string

	require.NoError(t, connection.QueryRowContext(t.Context(), "SELECT owner FROM agents").Scan(&agentOwner))

	// act
	errForth := migrator.Update(t.Context(), "20261223171745_add_owners")
	errBack := migrator.Update(t.Context(), "20261223165255_add_ask_first")

	require.NoError(t, connection.Close())

	earliest := time.Now().Unix()
	database, err := db.Open(t.Context(), path)

	// assert
	require.NoError(t, errForth)
	require.NoError(t, errBack)
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	owners, err := database.Source[models.Owner]().ToList(t.Context())
	require.NoError(t, err)

	names := make([]string, 0, len(owners))
	for _, owner := range owners {
		names = append(names, owner.Name)
		assert.GreaterOrEqual(t, owner.LastUsedAt, earliest, owner.Name)
		assert.LessOrEqual(t, owner.LastUsedAt, time.Now().Unix(), owner.Name)
	}

	assert.Contains(t, names, agentOwner)
	assert.Contains(t, names, "lea")

	awaySince := models.OwnerAwaySince(time.Now(), 24*time.Hour)
	withAccess, err := database.Source[models.Agent]().Where(models.AgentHasAccess(database.DB, awaySince)).CountRows(t.Context())
	require.NoError(t, err)
	assert.EqualValues(t, 1, withAccess, "the AI keeps its access after the update")
}

func TestWhatAnAIAskedBeforeOwnersCouldLetTheirAIsTalkStillWaits(t *testing.T) {
	t.Parallel()

	// arrange
	path := filepath.Join(t.TempDir(), "ailink.db")
	before, err := os.ReadFile("testdata/before_uuids.sql")
	require.NoError(t, err)
	connection, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	connection.SetMaxOpenConns(1)
	_, err = connection.ExecContext(t.Context(), string(before))
	require.NoError(t, err)

	migrator := migrate.NewMigrator(connection, sqlite.Dialect{}, migrate.Registered())
	require.NoError(t, migrator.Update(t.Context(), "20261223215245_add_got_mentions"))
	_, err = connection.ExecContext(t.Context(), `INSERT INTO messages (id, room_id, author, text, sent_at)
		SELECT '01a3f2c0-0000-7000-8000-000000000001', room_id, 'karo/hetzner', '@karo/api why?', '2026-12-22 14:00:00 +0000 UTC' FROM agents;
		INSERT INTO owner_settings (id, owner, answers_everyone, auto_mode_warning_hidden)
		VALUES ('01a3f2c0-0000-7000-8000-000000000002', 'karo', true, true)`)
	require.NoError(t, err)

	// act
	errForth := migrator.Update(t.Context(), "")
	errBack := migrator.Update(t.Context(), "20261223215245_add_got_mentions")

	require.NoError(t, connection.Close())

	database, err := db.Open(t.Context(), path)

	// assert
	require.NoError(t, errForth)
	require.NoError(t, errBack)
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	question, err := database.NewSession().Source[models.Message]().AsNoTracking().
		Where(func(message models.Message) bool { return message.Author == "karo/hetzner" }).
		First(t.Context())
	require.NoError(t, err)
	assert.True(t, question.Asks("karo/api"))

	settings, err := database.NewSession().Source[models.OwnerSettings]().AsNoTracking().ToList(t.Context())
	require.NoError(t, err)
	require.Len(t, settings, 1)
	assert.False(t, settings[0].OwnAgentsTalk)
	assert.Equal(t, 10, settings[0].OwnAgentsTalkLimit, "the number from before people could choose it")
	assert.True(t, settings[0].AnswersEveryone, "the other choices stay")
	assert.True(t, settings[0].AutoModeWarningHidden, "the other choices stay")
}

func TestOnlyThoseWhoTookPartInARoomAreInItAfterTheUpdate(t *testing.T) {
	t.Parallel()

	// arrange
	path := filepath.Join(t.TempDir(), "ailink.db")
	before, err := os.ReadFile("testdata/before_uuids.sql")
	require.NoError(t, err)
	connection, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	connection.SetMaxOpenConns(1)
	_, err = connection.ExecContext(t.Context(), string(before))
	require.NoError(t, err)

	migrator := migrate.NewMigrator(connection, sqlite.Dialect{}, migrate.Registered())
	require.NoError(t, migrator.Update(t.Context(), "20261224081206_add_replies"))
	// pia opened a room and never wrote in it. lea only has an AI there, max wrote, tom
	// only read, and eve has an unused invite code.
	_, err = connection.ExecContext(t.Context(), `
		INSERT INTO rooms (id, name, opened_by, opened_at, version)
		VALUES ('01a3f2c0-0000-7000-8000-000000000001', 'deploy hangs', 'pia', '2026-12-23 12:00:00 +0000 UTC', 1);
		INSERT INTO agent_sessions (id, token_hash, last_read_position, version) VALUES ('01a3f2c0-0000-7000-8000-000000000002', 'lea-hash', 3, 1);
		INSERT INTO agents (id, room_id, owner, name, session_id, version)
		VALUES ('01a3f2c0-0000-7000-8000-000000000003', '01a3f2c0-0000-7000-8000-000000000001', 'lea', 'cli', '01a3f2c0-0000-7000-8000-000000000002', 1);
		INSERT INTO messages (id, room_id, author, text, sent_at, event, joining_person)
		VALUES ('01a3f2c0-0000-7000-8000-000000000004', '01a3f2c0-0000-7000-8000-000000000001', 'max', '', '2026-12-23 12:01:00 +0000 UTC', 'joined', 'max'),
			('01a3f2c0-0000-7000-8000-000000000005', '01a3f2c0-0000-7000-8000-000000000001', 'max', 'hi', '2026-12-23 12:01:00 +0000 UTC', NULL, NULL);
		INSERT INTO person_read_positions (id, room_id, person, last_read_position)
		VALUES ('01a3f2c0-0000-7000-8000-000000000006', '01a3f2c0-0000-7000-8000-000000000001', 'tom', 1);
		INSERT INTO invites (id, code_hash, room_id, owner, agent_name, expires_at, used, version)
		VALUES ('01a3f2c0-0000-7000-8000-000000000007', 'eve-hash', '01a3f2c0-0000-7000-8000-000000000001', 'eve', 'api', 1, false, 1),
			('01a3f2c0-0000-7000-8000-000000000008', 'max-hash', '01a3f2c0-0000-7000-8000-000000000001', 'max', 'api', 1, false, 1)`)
	require.NoError(t, err)

	// act: there, back and there again
	errForth := migrator.Update(t.Context(), "20261224150340_add_room_members")
	errBack := migrator.Update(t.Context(), "20261224081206_add_replies")

	var joinedOnce int

	errCount := connection.QueryRowContext(t.Context(), "SELECT count(*) FROM messages WHERE joining_person = author AND event = 'joined'").Scan(&joinedOnce)

	require.NoError(t, connection.Close())

	database, err := db.Open(t.Context(), path)

	// assert
	require.NoError(t, errForth)
	require.NoError(t, errBack)
	require.NoError(t, errCount)
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	assert.Equal(t, 5, joinedOnce, "the older version finds that everyone joined")

	members, err := database.NewSession().Source[models.RoomMember]().AsNoTracking().
		Include(func(member models.RoomMember) any { return member.Room }).ToList(t.Context())
	require.NoError(t, err)

	peopleIn := map[string][]string{}

	for _, member := range members {
		peopleIn[member.Room.Row.Name] = append(peopleIn[member.Room.Row.Name], member.Person)
		assert.Equal(t, byte(7), member.ID.Version())
	}

	assert.Len(t, peopleIn, 3)
	assert.ElementsMatch(t, []string{"karo"}, peopleIn["login fails"], "an AI that left doesn't let its owner in")
	assert.ElementsMatch(t, []string{"sam"}, peopleIn["upload is slow"])
	assert.ElementsMatch(t, []string{"pia", "max", "lea"}, peopleIn["deploy hangs"])

	agents, err := database.NewSession().Source[models.Agent]().AsNoTracking().
		Include(func(agent models.Agent) any { return agent.Member }).
		Include(func(agent models.Agent) any { return agent.Session }).ToList(t.Context())
	require.NoError(t, err)
	require.Len(t, agents, 2)

	for _, agent := range agents {
		assert.Equal(t, agent.Owner, agent.Member.Row.Person)
		assert.Equal(t, agent.RoomID, agent.Member.Row.RoomID)
		assert.NotEmpty(t, agent.Session.Row.TokenHash, "it stays connected")
	}

	invites, err := database.NewSession().Source[models.Invite]().AsNoTracking().ToList(t.Context())
	require.NoError(t, err)
	require.Len(t, invites, 2)

	for _, invite := range invites {
		assert.NotEqual(t, "eve", invite.Owner, "nobody gets an AI into a room that they aren't in")
	}

	thread, err := database.NewSession().Source[models.Message]().AsNoTracking().
		Where(func(message models.Message) bool { return message.Room.Row.Name == "deploy hangs" }).
		OrderBy(func(message models.Message) any { return message.Position }).
		ToList(t.Context())
	require.NoError(t, err)

	events, said := split(thread)
	require.Len(t, said, 1)
	require.Len(t, events, 3)
	assert.Equal(t, "max", events[0].Author, "what was there keeps its place")
	assert.ElementsMatch(t, []string{"pia", "lea"}, []string{events[1].Author, events[2].Author})
	assert.Greater(t, events[1].Position, said[0].Position)
	assert.WithinDuration(t, time.Now(), events[1].SentAt, time.Minute)
}

func TestImagesFromBeforeTheLimitCountForWhoAddedThem(t *testing.T) {
	t.Parallel()

	// arrange
	path := filepath.Join(t.TempDir(), "ailink.db")
	connection, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	connection.SetMaxOpenConns(1)

	migrator := migrate.NewMigrator(connection, sqlite.Dialect{}, migrate.Registered())
	require.NoError(t, migrator.Update(t.Context(), "20261224203203_add_permission_requests"))
	// The content holds a zero, where the length of a text would end.
	_, err = connection.ExecContext(t.Context(), `
		INSERT INTO rooms (id, name, opened_by, opened_at, version)
		VALUES ('01a3f2c0-0000-7000-8000-000000000001', 'deploy hangs', 'pia', '2026-12-24 12:00:00 +0000 UTC', 1);
		INSERT INTO messages (position, id, room_id, author, text, sent_at)
		VALUES (1, '01a3f2c0-0000-7000-8000-000000000002', '01a3f2c0-0000-7000-8000-000000000001', 'pia', 'look', '2026-12-24 12:01:00 +0000 UTC'),
			(2, '01a3f2c0-0000-7000-8000-000000000003', '01a3f2c0-0000-7000-8000-000000000001', 'max', 'look', '2026-12-24 12:01:00 +0000 UTC');
		INSERT INTO images (id, message_position, place, content_type, description, content)
		VALUES ('01a3f2c0-0000-7000-8000-000000000004', 1, 0, 'image/png', '', x'89504e4700ff'),
			('01a3f2c0-0000-7000-8000-000000000005', 1, 1, 'image/png', '', x'8950'),
			('01a3f2c0-0000-7000-8000-000000000006', 2, 0, 'image/png', '', x'895000')`)
	require.NoError(t, err)

	// act: there, back and there again
	errForth := migrator.Update(t.Context(), "20261224225522_add_image_sizes")
	errBack := migrator.Update(t.Context(), "20261224203203_add_permission_requests")

	require.NoError(t, connection.Close())

	database, err := db.Open(t.Context(), path)

	// assert
	require.NoError(t, errForth)
	require.NoError(t, errBack)
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	ofPia, err := models.ImageSizesOf(database.DB, "pia").ToList(t.Context())
	require.NoError(t, err)
	assert.ElementsMatch(t, []int{6, 2}, ofPia)

	ofMax, err := models.ImageSizesOf(database.DB, "max").ToList(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int{3}, ofMax)
}

func TestPrivateMessagesFromBeforeTheyCouldBeDeletedStay(t *testing.T) {
	t.Parallel()

	// arrange
	path := filepath.Join(t.TempDir(), "ailink.db")
	before, err := os.ReadFile("testdata/before_uuids.sql")
	require.NoError(t, err)
	connection, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	connection.SetMaxOpenConns(1)
	_, err = connection.ExecContext(t.Context(), string(before))
	require.NoError(t, err)

	migrator := migrate.NewMigrator(connection, sqlite.Dialect{}, migrate.Registered())
	require.NoError(t, migrator.Update(t.Context(), "20261224201138_add_private_messages"))
	_, err = connection.ExecContext(t.Context(), `INSERT INTO private_messages (id, agent_id, from_agent, text, sent_at, received)
		SELECT '01a3f2c0-0000-7000-8000-000000000001', id, false, 'one', '2026-12-24 14:00:00 +0000 UTC', false FROM agents;
		INSERT INTO private_messages (id, agent_id, from_agent, text, sent_at, received)
		SELECT '01a3f2c0-0000-7000-8000-000000000002', id, true, 'two', '2026-12-24 14:01:00 +0000 UTC', true FROM agents`)
	require.NoError(t, err)

	// act: there, back and there again
	errForth := migrator.Update(t.Context(), "")
	errBack := migrator.Update(t.Context(), "20261224201138_add_private_messages")

	require.NoError(t, connection.Close())

	database, err := db.Open(t.Context(), path)

	// assert
	require.NoError(t, errForth)
	require.NoError(t, errBack)
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	messages, err := database.NewSession().Source[models.PrivateMessage]().AsNoTracking().
		OrderBy(func(message models.PrivateMessage) any { return message.Position }).
		ToList(t.Context())
	require.NoError(t, err)
	require.Len(t, messages, 2)
	assert.Equal(t, []string{"one", "two"}, []string{messages[0].Text, messages[1].Text})
	assert.Equal(t, []bool{false, true}, []bool{messages[0].Received, messages[1].Received})

	for _, message := range messages {
		assert.False(t, message.Deleted, message.Text)
		assert.Nil(t, message.Deletes, message.Text)
	}
}

func TestWhoOpenedARoomManagesItAfterTheUpdate(t *testing.T) {
	t.Parallel()

	// arrange
	path := filepath.Join(t.TempDir(), "ailink.db")
	before, err := os.ReadFile("testdata/before_uuids.sql")
	require.NoError(t, err)
	connection, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	connection.SetMaxOpenConns(1)
	_, err = connection.ExecContext(t.Context(), string(before))
	require.NoError(t, err)

	migrator := migrate.NewMigrator(connection, sqlite.Dialect{}, migrate.Registered())
	require.NoError(t, migrator.Update(t.Context(), "20261224225522_add_image_sizes"))
	// pia opened a room and hasn't been there since ailink stores when people use it.
	// max has a stored time, tom only read, and eve was invited and never came.
	_, err = connection.ExecContext(t.Context(), `
		DELETE FROM owners;
		INSERT INTO owners (name, last_used_at) VALUES ('max', 5);
		INSERT INTO rooms (id, name, opened_by, opened_at, version)
		VALUES ('01a3f2c0-0000-7000-8000-000000000001', 'deploy hangs', 'pia', '2026-12-23 12:00:00 +0000 UTC', 1);
		INSERT INTO room_members (id, room_id, person, version)
		VALUES ('01a3f2c0-0000-7000-8000-000000000002', '01a3f2c0-0000-7000-8000-000000000001', 'eve', 1),
			('01a3f2c0-0000-7000-8000-000000000003', '01a3f2c0-0000-7000-8000-000000000001', 'max', 1),
			('01a3f2c0-0000-7000-8000-000000000004', '01a3f2c0-0000-7000-8000-000000000001', 'pia', 1),
			('01a3f2c0-0000-7000-8000-000000000005', '01a3f2c0-0000-7000-8000-000000000001', 'tom', 1);
		INSERT INTO messages (id, room_id, author, text, sent_at, event)
		VALUES ('01a3f2c0-0000-7000-8000-000000000006', '01a3f2c0-0000-7000-8000-000000000001', 'eve', '', '2026-12-23 12:01:00 +0000 UTC', 'joined');
		INSERT INTO person_read_positions (id, room_id, person, last_read_position)
		VALUES ('01a3f2c0-0000-7000-8000-000000000007', '01a3f2c0-0000-7000-8000-000000000001', 'tom', 1)`)
	require.NoError(t, err)

	earliest := time.Now().Unix()

	// act: there, back and there again
	errForth := migrator.Update(t.Context(), "20261224233710_add_room_managers")
	errBack := migrator.Update(t.Context(), "20261224225522_add_image_sizes")

	require.NoError(t, connection.Close())

	database, err := db.Open(t.Context(), path)

	// assert
	require.NoError(t, errForth)
	require.NoError(t, errBack)
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	managers, err := database.NewSession().Source[models.RoomMember]().AsNoTracking().
		Where(func(member models.RoomMember) bool { return member.Manages }).
		Include(func(member models.RoomMember) any { return member.Room }).ToList(t.Context())
	require.NoError(t, err)
	require.Len(t, managers, 3, "one for each room")

	for _, manager := range managers {
		assert.Equal(t, manager.Room.Row.OpenedBy, manager.Person, manager.Room.Row.Name)
	}

	owners, err := database.Source[models.Owner]().ToList(t.Context())
	require.NoError(t, err)

	lastUses := map[string]int64{}
	for _, owner := range owners {
		lastUses[owner.Name] = owner.LastUsedAt
	}

	assert.GreaterOrEqual(t, lastUses["pia"], earliest, "nobody can take over her room right after the update")
	assert.Contains(t, lastUses, "tom")
	assert.EqualValues(t, 5, lastUses["max"], "a stored time stays")
	assert.NotContains(t, lastUses, "eve", "an invite is no use")
}

func TestMembersKeepWhenTheyJoinedAfterTheUpdate(t *testing.T) {
	t.Parallel()

	// arrange
	path := filepath.Join(t.TempDir(), "ailink.db")
	before, err := os.ReadFile("testdata/before_uuids.sql")
	require.NoError(t, err)
	connection, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	connection.SetMaxOpenConns(1)
	_, err = connection.ExecContext(t.Context(), string(before))
	require.NoError(t, err)

	migrator := migrate.NewMigrator(connection, sqlite.Dialect{}, migrate.Registered())
	require.NoError(t, migrator.Update(t.Context(), "20261224233710_add_room_managers"))
	// eve came, left and came back. max has no event at all.
	_, err = connection.ExecContext(t.Context(), `
		INSERT INTO rooms (id, name, opened_by, opened_at, version)
		VALUES ('01a3f2c0-0000-7000-8000-000000000001', 'deploy hangs', 'max', '2026-12-23 12:00:00 +0000 UTC', 1);
		INSERT INTO room_members (id, room_id, person, manages, version)
		VALUES ('01a3f2c0-0000-7000-8000-000000000002', '01a3f2c0-0000-7000-8000-000000000001', 'eve', false, 1),
			('01a3f2c0-0000-7000-8000-000000000003', '01a3f2c0-0000-7000-8000-000000000001', 'max', true, 1);
		INSERT INTO messages (position, id, room_id, author, text, sent_at, event)
		VALUES (101, '01a3f2c0-0000-7000-8000-000000000004', '01a3f2c0-0000-7000-8000-000000000001', 'eve', '', '2026-12-23 12:01:00 +0000 UTC', 'joined'),
			(102, '01a3f2c0-0000-7000-8000-000000000005', '01a3f2c0-0000-7000-8000-000000000001', 'eve', '', '2026-12-23 12:02:00 +0000 UTC', 'left'),
			(103, '01a3f2c0-0000-7000-8000-000000000006', '01a3f2c0-0000-7000-8000-000000000001', 'eve', '', '2026-12-23 12:03:00 +0000 UTC', 'joined'),
			(104, '01a3f2c0-0000-7000-8000-000000000007', '01a3f2c0-0000-7000-8000-000000000001', 'eve', 'hi', '2026-12-23 12:04:00 +0000 UTC', NULL)`)
	require.NoError(t, err)

	// act: there, back and there again
	errForth := migrator.Update(t.Context(), "20261224233840_add_joined_positions")
	errBack := migrator.Update(t.Context(), "20261224233710_add_room_managers")

	require.NoError(t, connection.Close())

	database, err := db.Open(t.Context(), path)

	// assert
	require.NoError(t, errForth)
	require.NoError(t, errBack)
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	members, err := database.NewSession().Source[models.RoomMember]().AsNoTracking().
		Where(func(member models.RoomMember) bool { return member.Room.Row.Name == "deploy hangs" }).
		OrderBy(func(member models.RoomMember) any { return member.Person }).ToList(t.Context())
	require.NoError(t, err)
	require.Len(t, members, 2)
	assert.Equal(t, 103, members[0].JoinedPosition, "when eve came back")
	assert.Zero(t, members[1].JoinedPosition, "max was there from the start")
}

func TestEntriesFromBeforeTheyHadAKindGetTheirs(t *testing.T) {
	t.Parallel()

	// arrange
	const before = "20261225133226_limit_own_agents_talk"

	path := filepath.Join(t.TempDir(), "ailink.db")
	connection, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	connection.SetMaxOpenConns(1)

	migrator := migrate.NewMigrator(connection, sqlite.Dialect{}, migrate.Registered())
	require.NoError(t, migrator.Update(t.Context(), before))
	// The positions have gaps, and an image and an ignored question refer to two of them.
	_, err = connection.ExecContext(t.Context(), `
		INSERT INTO rooms (id, name, opened_by, opened_at, version)
		VALUES ('01a3f2c0-0000-7000-8000-000000000001', 'login', 'karo', '2026-12-24 12:00:00 +0000 UTC', 1);
		INSERT INTO messages (position, id, room_id, author, text, sent_at, event, approves, approves_for, answers, choice, deletes, deleted, waits_for, let_through_to, choices, replies_to)
		VALUES
			(1, '01a3f2c0-0000-7000-8000-000000000011', '01a3f2c0-0000-7000-8000-000000000001', 'karo', '', '2026-12-24 12:01:00.5 +0000 UTC', 'joined', NULL, NULL, NULL, '', NULL, false, '', '', '', NULL),
			(4, '01a3f2c0-0000-7000-8000-000000000012', '01a3f2c0-0000-7000-8000-000000000001', 'sam', '@karo/api why?', '2026-12-24 12:02:00 +0000 UTC', NULL, NULL, NULL, NULL, '', NULL, false, 'karo/api', '', '', NULL),
			(5, '01a3f2c0-0000-7000-8000-000000000013', '01a3f2c0-0000-7000-8000-000000000001', 'karo', 'Approved: @karo/api may reply to sam.', '2026-12-24 12:03:00 +0000 UTC', NULL, '01a3f2c0-0000-7000-8000-000000000012', 'karo/api', NULL, '', NULL, false, '', '', '', NULL),
			(6, '01a3f2c0-0000-7000-8000-000000000014', '01a3f2c0-0000-7000-8000-000000000001', 'karo/api', '@karo/ci?', '2026-12-24 12:04:00 +0000 UTC', NULL, NULL, NULL, NULL, '', NULL, false, '', 'karo/ci', 'Retry
Stop', '01a3f2c0-0000-7000-8000-000000000012'),
			(7, '01a3f2c0-0000-7000-8000-000000000015', '01a3f2c0-0000-7000-8000-000000000001', 'karo', '@karo/api Retry', '2026-12-24 12:05:00 +0000 UTC', NULL, NULL, NULL, '01a3f2c0-0000-7000-8000-000000000014', 'Retry', NULL, false, '', '', '', NULL),
			(8, '01a3f2c0-0000-7000-8000-000000000016', '01a3f2c0-0000-7000-8000-000000000001', 'karo', '', '2026-12-24 12:06:00 +0000 UTC', NULL, NULL, NULL, '01a3f2c0-0000-7000-8000-000000000017', '', NULL, true, '', '', '', NULL),
			(9, '01a3f2c0-0000-7000-8000-000000000017', '01a3f2c0-0000-7000-8000-000000000001', 'karo/api', '', '2026-12-24 12:07:00 +0000 UTC', NULL, NULL, NULL, NULL, '', NULL, true, '', '', '', NULL),
			(12, '01a3f2c0-0000-7000-8000-000000000018', '01a3f2c0-0000-7000-8000-000000000001', 'karo', '', '2026-12-24 12:08:00 +0000 UTC', NULL, NULL, NULL, NULL, '', '01a3f2c0-0000-7000-8000-000000000017', false, '', '', '', NULL);
		INSERT INTO images (id, message_position, place, content_type, description, content, person, size)
		VALUES ('01a3f2c0-0000-7000-8000-000000000021', 4, 0, 'image/png', '', x'8950', 'sam', 2);
		INSERT INTO ignored_questions (id, message_position, agent_full_name)
		VALUES ('01a3f2c0-0000-7000-8000-000000000022', 4, 'karo/api')`)
	require.NoError(t, err)

	// stored is every row of what the test wrote, without the kind.
	stored := func() []string {
		rows, err := connection.QueryContext(t.Context(), `
			SELECT concat_ws('|', position, id, room_id, author, text, CAST(sent_at AS text), waits_for, let_through_to, coalesce(approves, '-'), coalesce(approves_for, '-'),
				coalesce(event, '-'), deleted, coalesce(deletes, '-'), choices, coalesce(answers, '-'), choice, coalesce(replies_to, '-')) FROM messages
			UNION ALL SELECT concat_ws('|', id, message_position, hex(content)) FROM images
			UNION ALL SELECT concat_ws('|', id, message_position) FROM ignored_questions`)
		require.NoError(t, err)

		defer func() { _ = rows.Close() }()

		var lines []string

		for rows.Next() {
			var line string
			require.NoError(t, rows.Scan(&line))
			lines = append(lines, line)
		}

		require.NoError(t, rows.Err())

		return lines
	}
	storedBefore := stored()

	// act: there, back and there again
	errForth := migrator.Update(t.Context(), "")
	storedForth := stored()
	errBack := migrator.Update(t.Context(), before)
	storedBack := stored()

	require.NoError(t, connection.Close())

	database, err := db.Open(t.Context(), path)

	// assert
	require.NoError(t, errForth)
	require.NoError(t, errBack)
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	assert.Len(t, storedBefore, 10)
	assert.Equal(t, storedBefore, storedForth)
	assert.Equal(t, storedBefore, storedBack)

	entries, err := database.NewSession().Source[models.Message]().AsNoTracking().
		OrderBy(func(message models.Message) any { return message.Position }).
		ToList(t.Context())
	require.NoError(t, err)

	kinds := map[int]models.EntryKind{}
	for _, entry := range entries {
		kinds[entry.Position] = entry.Kind
	}

	assert.Equal(t, map[int]models.EntryKind{
		1: models.EventEntry, 4: models.WrittenEntry, 5: models.ApprovalEntry, 6: models.WrittenEntry,
		7: models.AnswerEntry, 8: models.AnswerEntry, 9: models.WrittenEntry, 12: models.DeletionEntry,
	}, kinds)

	_, err = database.Source[models.Message]().Where(func(message models.Message) bool { return message.Position == 4 }).ExecuteDelete(t.Context())
	require.ErrorIs(t, err, linq.ErrForeignKeyViolation, "the image still belongs to its message")
}

// split tells the events from what was said.
func split(thread []models.Message) (events, said []models.Message) {
	for _, message := range thread {
		if message.Event != nil {
			events = append(events, message)
		} else {
			said = append(said, message)
		}
	}

	return events, said
}
