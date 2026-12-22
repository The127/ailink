package migrations

import "github.com/The127/golinq/migrate"

// Every ID becomes a UUID, and messages get a position that keeps their order.
// SQLite can't change a primary key, so the tables are built again and the rows
// moved over. The new tables are those golinq generates for the model.
func init() {
	migrate.Register(migrate.Migration{
		ID: "20261222211332_use_uuids",
		Up: func(m *migrate.Builder) {
			for _, index := range []string{
				"ix_messages_room_id", "ix_messages_approves_approves_for", "ix_agents_room_id_owner_name",
				"ix_agents_token_hash", "ix_invites_code_hash", "ix_invites_room_id",
			} {
				m.Sql("DROP INDEX " + index)
			}

			for _, table := range []string{"rooms", "messages", "agents", "invites"} {
				m.Sql("ALTER TABLE " + table + " RENAME TO old_" + table)
			}

			createUUIDTables(m)
			moveToUUIDs(m)

			// Those that refer to others go first.
			for _, table := range []string{"old_agents", "old_invites", "old_messages", "old_rooms"} {
				m.Sql("DROP TABLE " + table)
			}
		},
	})
}

// createUUIDTables creates the tables of the model with UUIDs.
func createUUIDTables(m *migrate.Builder) {
	m.CreateTable("rooms", func(t *migrate.TableBuilder) {
		t.Column("id", migrate.UUID)
		t.Column("name", migrate.String)
		t.Column("opened_by", migrate.String)
		t.Column("opened_at", migrate.Time)
		t.PrimaryKey("id")
	})
	m.CreateTable("messages", func(t *migrate.TableBuilder) {
		t.Column("position", migrate.Int).Identity()
		t.Column("id", migrate.UUID)
		t.Column("room_id", migrate.UUID)
		t.Column("author", migrate.String)
		t.Column("text", migrate.String)
		t.Column("sent_at", migrate.Time)
		t.Column("approves", migrate.UUID).Null()
		t.Column("approves_for", migrate.String).Null()
		t.PrimaryKey("position")
	})
	m.CreateTable("agents", func(t *migrate.TableBuilder) {
		t.Column("id", migrate.UUID)
		t.Column("room_id", migrate.UUID)
		t.Column("owner", migrate.String)
		t.Column("name", migrate.String)
		t.Column("token_hash", migrate.String)
		t.Column("last_read_position", migrate.Int)
		t.Column("post_count", migrate.Int)
		t.Column("version", migrate.Int)
		t.PrimaryKey("id")
	})
	m.CreateTable("invites", func(t *migrate.TableBuilder) {
		t.Column("id", migrate.UUID)
		t.Column("code_hash", migrate.String)
		t.Column("room_id", migrate.UUID)
		t.Column("owner", migrate.String)
		t.Column("agent_name", migrate.String)
		t.Column("expires_at", migrate.BigInt)
		t.Column("used", migrate.Bool)
		t.Column("version", migrate.Int)
		t.PrimaryKey("id")
	})
	m.CreateIndex("ix_agents_room_id_owner_name", "agents", "room_id", "owner", "name").Unique()
	m.CreateIndex("ix_agents_token_hash", "agents", "token_hash").Unique()
	m.CreateIndex("ix_invites_code_hash", "invites", "code_hash").Unique()
	m.CreateIndex("ix_invites_room_id", "invites", "room_id")
	m.CreateIndex("ix_messages_approves_approves_for", "messages", "approves", "approves_for").Unique()
	m.CreateIndex("ix_messages_id", "messages", "id").Unique()
	m.CreateIndex("ix_messages_room_id", "messages", "room_id")
	m.AddForeignKey("fk_agents_room_id_rooms", "agents", []string{"room_id"}, "rooms", []string{"id"})
	m.AddForeignKey("fk_invites_room_id_rooms", "invites", []string{"room_id"}, "rooms", []string{"id"})
	m.AddForeignKey("fk_messages_room_id_rooms", "messages", []string{"room_id"}, "rooms", []string{"id"})
}

// moveToUUIDs copies the rows. An ID starts with the time of its row, so that
// old and new IDs sort by age together.
func moveToUUIDs(m *migrate.Builder) {
	m.Sql(`CREATE TABLE new_room_ids AS SELECT id AS old, substr(printf('%012x', CAST((julianday(substr(opened_at, 1, instr(opened_at, ' +') - 1)) - 2440587.5) * 86400000 AS INTEGER)), 1, 8) || '-' || substr(printf('%012x', CAST((julianday(substr(opened_at, 1, instr(opened_at, ' +') - 1)) - 2440587.5) * 86400000 AS INTEGER)), 9, 4) || '-7' || substr(lower(hex(randomblob(2))), 2) || '-8' || substr(lower(hex(randomblob(2))), 2) || '-' || lower(hex(randomblob(6))) AS new FROM old_rooms`)
	m.Sql(`CREATE TABLE new_message_ids AS SELECT id AS old, substr(printf('%012x', CAST((julianday(substr(sent_at, 1, instr(sent_at, ' +') - 1)) - 2440587.5) * 86400000 AS INTEGER)), 1, 8) || '-' || substr(printf('%012x', CAST((julianday(substr(sent_at, 1, instr(sent_at, ' +') - 1)) - 2440587.5) * 86400000 AS INTEGER)), 9, 4) || '-7' || substr(lower(hex(randomblob(2))), 2) || '-8' || substr(lower(hex(randomblob(2))), 2) || '-' || lower(hex(randomblob(6))) AS new FROM old_messages`)
	m.Sql(`INSERT INTO rooms (id, name, opened_by, opened_at) SELECT i.new, r.name, r.opened_by, r.opened_at FROM old_rooms r JOIN new_room_ids i ON i.old = r.id`)
	m.Sql(`INSERT INTO messages (position, id, room_id, author, text, sent_at, approves, approves_for) SELECT m.id, i.new, r.new, m.author, m.text, m.sent_at, q.new, m.approves_for FROM old_messages m JOIN new_message_ids i ON i.old = m.id JOIN new_room_ids r ON r.old = m.room_id LEFT JOIN new_message_ids q ON q.old = m.approves`)
	m.Sql(`INSERT INTO agents (id, room_id, owner, name, token_hash, last_read_position, post_count, version) SELECT substr(printf('%012x', CAST((julianday('now') - 2440587.5) * 86400000 AS INTEGER)), 1, 8) || '-' || substr(printf('%012x', CAST((julianday('now') - 2440587.5) * 86400000 AS INTEGER)), 9, 4) || '-7' || substr(lower(hex(randomblob(2))), 2) || '-8' || substr(lower(hex(randomblob(2))), 2) || '-' || lower(hex(randomblob(6))), r.new, a.owner, a.name, a.token_hash, a.last_read_id, a.post_count, a.version FROM old_agents a JOIN new_room_ids r ON r.old = a.room_id`)
	m.Sql(`INSERT INTO invites (id, code_hash, room_id, owner, agent_name, expires_at, used, version) SELECT substr(printf('%012x', CAST((julianday('now') - 2440587.5) * 86400000 AS INTEGER)), 1, 8) || '-' || substr(printf('%012x', CAST((julianday('now') - 2440587.5) * 86400000 AS INTEGER)), 9, 4) || '-7' || substr(lower(hex(randomblob(2))), 2) || '-8' || substr(lower(hex(randomblob(2))), 2) || '-' || lower(hex(randomblob(6))), v.code_hash, r.new, v.owner, v.agent_name, v.expires_at, v.used, v.version FROM old_invites v JOIN new_room_ids r ON r.old = v.room_id`)
	m.Sql(`DROP TABLE new_room_ids`)
	m.Sql(`DROP TABLE new_message_ids`)
}
