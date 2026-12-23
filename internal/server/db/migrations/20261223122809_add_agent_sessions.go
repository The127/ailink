package migrations

import "github.com/The127/golinq/migrate"

// What belongs to an AI's session moves from the AI's row to a row of its own.
// SQLite can't add a foreign key to a table that exists, so the table of the AIs
// is built again. Each AI's first session gets the ID of the AI, which saves
// making new ones. Tokens stay the same, so sessions that run stay connected.
func init() {
	migrate.Register(migrate.Migration{
		ID: "20261223122809_add_agent_sessions",
		Up: func(m *migrate.Builder) {
			m.DropIndex("ix_agents_token_hash", "agents")
			m.DropIndex("ix_agents_room_id_owner_name", "agents")
			m.RenameTable("agents", "old_agents")

			m.CreateTable("agent_sessions", func(t *migrate.TableBuilder) {
				t.Column("id", migrate.UUID)
				t.Column("token_hash", migrate.String)
				t.Column("last_read_position", migrate.Int)
				t.Column("version", migrate.Int)
				t.PrimaryKey("id")
			})
			m.CreateTable("agents", func(t *migrate.TableBuilder) {
				t.Column("id", migrate.UUID)
				t.Column("room_id", migrate.UUID)
				t.Column("owner", migrate.String)
				t.Column("name", migrate.String)
				t.Column("session_id", migrate.UUID)
				t.Column("version", migrate.Int)
				t.PrimaryKey("id")
			})
			m.CreateIndex("ix_agent_sessions_token_hash", "agent_sessions", "token_hash").Unique()
			m.CreateIndex("ix_agents_room_id_owner_name", "agents", "room_id", "owner", "name").Unique()
			m.CreateIndex("ix_agents_session_id", "agents", "session_id").Unique()
			m.AddForeignKey("fk_agents_room_id_rooms", "agents", []string{"room_id"}, "rooms", []string{"id"})
			m.AddForeignKey("fk_agents_session_id_agent_sessions", "agents", []string{"session_id"}, "agent_sessions", []string{"id"})

			m.Sql(`INSERT INTO agent_sessions (id, token_hash, last_read_position, version) SELECT id, token_hash, last_read_position, 1 FROM old_agents`)
			m.Sql(`INSERT INTO agents (id, room_id, owner, name, session_id, version) SELECT id, room_id, owner, name, id, version FROM old_agents`)
			m.DropTable("old_agents")
		},
		Down: func(m *migrate.Builder) {
			m.DropIndex("ix_agents_session_id", "agents")
			m.DropIndex("ix_agents_room_id_owner_name", "agents")
			m.RenameTable("agents", "new_agents")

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
			m.CreateIndex("ix_agents_room_id_owner_name", "agents", "room_id", "owner", "name").Unique()
			m.CreateIndex("ix_agents_token_hash", "agents", "token_hash").Unique()
			m.AddForeignKey("fk_agents_room_id_rooms", "agents", []string{"room_id"}, "rooms", []string{"id"})

			m.Sql(`INSERT INTO agents (id, room_id, owner, name, token_hash, last_read_position, post_count, version) SELECT a.id, a.room_id, a.owner, a.name, s.token_hash, s.last_read_position, 0, a.version FROM new_agents a JOIN agent_sessions s ON s.id = a.session_id`)
			m.DropTable("new_agents")
			m.DropTable("agent_sessions")
		},
	})
}
