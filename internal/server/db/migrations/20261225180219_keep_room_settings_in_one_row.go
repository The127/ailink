package migrations

import "github.com/The127/golinq/migrate"

// The choice whether a person's AIs may talk to each other in a room moves from
// the table that counts their messages to the person's other choices for the room.
// The counts stay where they are.
func init() {
	migrate.Register(migrate.Migration{
		ID: "20261225180219_keep_room_settings_in_one_row",
		Up: func(m *migrate.Builder) {
			// SQLite can't make a column that exists nullable.
			m.RenameColumn("owner_room_settings", "answers_everyone", "old_answers_everyone")
			m.AddColumn("owner_room_settings", "answers_everyone", migrate.Bool).Null()
			m.Sql(`UPDATE owner_room_settings SET answers_everyone = old_answers_everyone`)
			m.DropColumn("owner_room_settings", "old_answers_everyone")

			m.AddColumn("owner_room_settings", "own_agents_talk", migrate.Bool).Null()
			// The ID of the count is as good as a new one, because it is of the same person and room.
			m.Sql(`INSERT INTO owner_room_settings (id, room_id, owner, own_agents_talk)
				SELECT id, room_id, owner, allowed FROM owner_room_talks WHERE allowed IS NOT NULL
				ON CONFLICT (room_id, owner) DO UPDATE SET own_agents_talk = excluded.own_agents_talk`)
			m.DropColumn("owner_room_talks", "allowed")
		},
		Down: func(m *migrate.Builder) {
			m.AddColumn("owner_room_talks", "allowed", migrate.Bool).Null()
			m.Sql(`UPDATE owner_room_talks SET allowed = s.own_agents_talk FROM owner_room_settings s
				WHERE s.room_id = owner_room_talks.room_id AND s.owner = owner_room_talks.owner`)
			m.Sql(`INSERT INTO owner_room_talks (id, room_id, owner, allowed, sent_in_a_row)
				SELECT id, room_id, owner, own_agents_talk, 0 FROM owner_room_settings s WHERE own_agents_talk IS NOT NULL
				AND NOT EXISTS (SELECT 1 FROM owner_room_talks t WHERE t.room_id = s.room_id AND t.owner = s.owner)`)
			m.DropColumn("owner_room_settings", "own_agents_talk")

			// For an older ailink, a row always says who can ask the AIs.
			m.Sql(`DELETE FROM owner_room_settings WHERE answers_everyone IS NULL`)
			m.RenameColumn("owner_room_settings", "answers_everyone", "old_answers_everyone")
			m.AddColumn("owner_room_settings", "answers_everyone", migrate.Bool).Default("false")
			m.Sql(`UPDATE owner_room_settings SET answers_everyone = old_answers_everyone`)
			m.DropColumn("owner_room_settings", "old_answers_everyone")
		},
	})
}
