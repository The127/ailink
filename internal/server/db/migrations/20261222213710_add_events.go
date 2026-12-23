package migrations

import "github.com/The127/golinq/migrate"

func init() {
	migrate.Register(migrate.Migration{
		ID: "20261222213710_add_events",
		Up: func(m *migrate.Builder) {
			m.DropIndex("ix_messages_room_id", "messages")
			m.AddColumn("messages", "event", migrate.String).Null()
			m.AddColumn("messages", "joining_person", migrate.String).Null()
			m.CreateIndex("ix_messages_room_id_joining_person", "messages", "room_id", "joining_person").Unique()
			backfillJoins(m)
		},
		Down: func(m *migrate.Builder) {
			// An older ailink would show the events as empty messages.
			m.Sql("DELETE FROM messages WHERE event IS NOT NULL")
			m.DropIndex("ix_messages_room_id_joining_person", "messages")
			m.DropColumn("messages", "event")
			m.DropColumn("messages", "joining_person")
			m.CreateIndex("ix_messages_room_id", "messages", "room_id")
		},
	})
}

// backfillJoins records that the people who wrote before joined, so that their
// next message doesn't say that they came only now. Each event goes right before
// the person's first message. For that, every position is doubled, which leaves
// a gap before each one. It takes two steps, so that no two rows share one. When
// an AI joined isn't stored anywhere, so AIs get no event.
func backfillJoins(m *migrate.Builder) {
	m.Sql(`UPDATE messages SET position = -position`)
	m.Sql(`UPDATE messages SET position = -position * 2`)
	m.Sql(`UPDATE agents SET last_read_position = last_read_position * 2`)
	m.Sql(`INSERT INTO messages (position, id, room_id, author, text, sent_at, event, joining_person) SELECT position - 1, substr(printf('%012x', CAST((julianday(substr(sent_at, 1, instr(sent_at, ' +') - 1)) - 2440587.5) * 86400000 AS INTEGER)), 1, 8) || '-' || substr(printf('%012x', CAST((julianday(substr(sent_at, 1, instr(sent_at, ' +') - 1)) - 2440587.5) * 86400000 AS INTEGER)), 9, 4) || '-7' || substr(lower(hex(randomblob(2))), 2) || '-8' || substr(lower(hex(randomblob(2))), 2) || '-' || lower(hex(randomblob(6))), room_id, author, '', sent_at, 'joined', author FROM messages WHERE position IN (SELECT min(position) FROM messages WHERE instr(author, '/') = 0 GROUP BY room_id, author)`)
}
