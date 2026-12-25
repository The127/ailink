package migrations

import "github.com/The127/golinq/migrate"

// Every entry of a thread says what it is, and the database checks it. SQLite can't
// add a check to a table that exists, so the table is built again.
func init() {
	migrate.Register(migrate.Migration{
		ID: "20261225134830_add_entry_kinds",
		Up: func(m *migrate.Builder) {
			rebuildMessages(m, func() {
				m.CreateTable("messages", func(t *migrate.TableBuilder) {
					messageColumns(t)
					t.Column("kind", migrate.String)
				})
				m.AddCheck("ck_messages_kind", "messages", "(((((((((({{kind}} IN ('message', 'answer', 'approval', 'event', 'deletion')) AND (({{answers}} IS NOT NULL) = ({{kind}} = 'answer'))) AND (({{approves}} IS NOT NULL) = ({{kind}} = 'approval'))) AND (({{approves_for}} IS NOT NULL) = ({{kind}} = 'approval'))) AND (({{event}} IS NOT NULL) = ({{kind}} = 'event'))) AND (({{deletes}} IS NOT NULL) = ({{kind}} = 'deletion'))) AND (({{choice}} = '') OR ({{kind}} = 'answer'))) AND ((({{choices}} = '') AND ({{replies_to}} IS NULL)) OR ({{kind}} = 'message'))) AND (((NOT {{deleted}}) OR ({{kind}} = 'message')) OR ({{kind}} = 'answer'))) AND (((({{text}} = '') AND ({{waits_for}} = '')) AND ({{let_through_to}} = '')) OR (({{kind}} <> 'event') AND ({{kind}} <> 'deletion'))))")
				m.Sql(`INSERT INTO messages (` + messageColumnNames + `, kind) SELECT ` + messageColumnNames + `, CASE WHEN event IS NOT NULL THEN 'event' WHEN deletes IS NOT NULL THEN 'deletion' WHEN approves IS NOT NULL THEN 'approval' WHEN answers IS NOT NULL THEN 'answer' ELSE 'message' END FROM old_messages`)
			})
		},
		Down: func(m *migrate.Builder) {
			rebuildMessages(m, func() {
				m.CreateTable("messages", messageColumns)
				m.Sql(`INSERT INTO messages (` + messageColumnNames + `) SELECT ` + messageColumnNames + ` FROM old_messages`)
			})
		},
	})
}

const messageColumnNames = `position, id, room_id, author, text, sent_at, waits_for, let_through_to, approves, approves_for, event, deleted, deletes, choices, answers, choice, replies_to`

// rebuildMessages drops the table and lets createAndFill make it again from its copy,
// old_messages. Images and ignored questions refer to messages. Their foreign keys
// are only checked at the end of the migration, when the messages are back under the
// same positions. Renaming the old table instead would take the foreign keys along.
func rebuildMessages(m *migrate.Builder, createAndFill func()) {
	m.Sql(`PRAGMA defer_foreign_keys = ON`)
	m.Sql(`CREATE TABLE old_messages AS SELECT * FROM messages`)
	m.Sql(`DROP TABLE messages`)
	createAndFill()
	m.CreateIndex("ix_messages_answers", "messages", "answers").Unique()
	m.CreateIndex("ix_messages_approves_approves_for", "messages", "approves", "approves_for").Unique()
	m.CreateIndex("ix_messages_deletes", "messages", "deletes").Unique()
	m.CreateIndex("ix_messages_id", "messages", "id").Unique()
	m.CreateIndex("ix_messages_room_id_position", "messages", "room_id", "position")
	m.AddForeignKey("fk_messages_room_id_rooms", "messages", []string{"room_id"}, "rooms", []string{"id"})
	m.Sql(`DROP TABLE old_messages`)
}

// messageColumns are those from before the kind, with the defaults that earlier
// migrations gave them and rely on.
func messageColumns(t *migrate.TableBuilder) {
	t.Column("position", migrate.Int).Identity()
	t.Column("id", migrate.UUID)
	t.Column("room_id", migrate.UUID)
	t.Column("author", migrate.String)
	t.Column("text", migrate.String)
	t.Column("sent_at", migrate.Time)
	t.Column("waits_for", migrate.String).Default("''")
	t.Column("let_through_to", migrate.String).Default("''")
	t.Column("approves", migrate.UUID).Null()
	t.Column("approves_for", migrate.String).Null()
	t.Column("event", migrate.String).Null()
	t.Column("deleted", migrate.Bool).Default("false")
	t.Column("deletes", migrate.UUID).Null()
	t.Column("choices", migrate.String).Default("''")
	t.Column("answers", migrate.UUID).Null()
	t.Column("choice", migrate.String).Default("''")
	t.Column("replies_to", migrate.UUID).Null()
	t.PrimaryKey("position")
}
