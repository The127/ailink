package migrations

import "github.com/The127/golinq/migrate"

// What a session read before counts as answered. Otherwise the next mention that
// it gets would bring back every old one.
func init() {
	migrate.Register(migrate.Migration{
		ID: "20261223215245_add_got_mentions",
		Up: func(m *migrate.Builder) {
			m.AddColumn("agent_sessions", "last_read_at", migrate.BigInt).Default("0")
			m.AddColumn("agent_sessions", "answered_position", migrate.Int).Default("0")
			m.Sql(`UPDATE agent_sessions SET answered_position = last_read_position`)
		},
		Down: func(m *migrate.Builder) {
			m.DropColumn("agent_sessions", "last_read_at")
			m.DropColumn("agent_sessions", "answered_position")
		},
	})
}
