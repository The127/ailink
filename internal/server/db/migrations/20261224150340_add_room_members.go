package migrations

import "github.com/The127/golinq/migrate"

// Rooms become private. SQLite can't add a foreign key to a table that exists, so
// the tables of the AIs and the invites are built again.
func init() {
	migrate.Register(migrate.Migration{
		ID: "20261224150340_add_room_members",
		Up: func(m *migrate.Builder) {
			m.CreateTable("room_members", func(t *migrate.TableBuilder) {
				t.Column("id", migrate.UUID)
				t.Column("room_id", migrate.UUID)
				t.Column("person", migrate.String)
				t.Column("version", migrate.Int)
				t.PrimaryKey("id")
			})
			m.CreateIndex("ix_room_members_person", "room_members", "person")
			m.CreateIndex("ix_room_members_room_id_person", "room_members", "room_id", "person").Unique()
			m.AddForeignKey("fk_room_members_room_id_rooms", "room_members", []string{"room_id"}, "rooms", []string{"id"})

			// One event for each time that a person joins needs no column of its own
			// anymore, because the member is stored in the same save.
			m.DropIndex("ix_messages_room_id_joining_person", "messages")
			m.DropColumn("messages", "joining_person")

			addMembersOfExistingRooms(m)
			rebuildWithMembers(m)
		},
		Down: func(m *migrate.Builder) {
			rebuildWithoutMembers(m)
			m.DropTable("room_members")

			// An older ailink records once that a person joined.
			m.AddColumn("messages", "joining_person", migrate.String).Null()
			m.Sql(`UPDATE messages SET joining_person = author WHERE position IN (SELECT min(position) FROM messages WHERE event = 'joined' AND instr(author, '/') = 0 GROUP BY room_id, author)`)
			m.CreateIndex("ix_messages_room_id_joining_person", "messages", "room_id", "joining_person").Unique()
		},
	})
}

// addMembersOfExistingRooms lets in who opened a room, who wrote in it and who has
// an AI in it. Someone who only read there has to be invited. Until now, a person
// joined with their first message, so those who never wrote have no event for it.
// They get one at the end of the thread, because the positions before it say how
// far others have read.
func addMembersOfExistingRooms(m *migrate.Builder) {
	m.Sql(`INSERT INTO room_members (id, room_id, person, version) SELECT ` + newID + `, room_id, person, 1 FROM (SELECT id AS room_id, opened_by AS person FROM rooms UNION SELECT room_id, author FROM messages WHERE instr(author, '/') = 0 UNION SELECT room_id, owner FROM agents)`)
	m.Sql(`INSERT INTO messages (id, room_id, author, text, sent_at, event) SELECT ` + newID + `, room_id, person, '', strftime('%Y-%m-%d %H:%M:%S', 'now') || ' +0000 UTC', 'joined' FROM room_members m WHERE NOT EXISTS (SELECT 1 FROM messages e WHERE e.room_id = m.room_id AND e.author = m.person AND e.event = 'joined')`)
}

// newID is an expression for a UUID of version 7 that says now.
const newID = `substr(printf('%012x', CAST((julianday('now') - 2440587.5) * 86400000 AS INTEGER)), 1, 8) || '-' || substr(printf('%012x', CAST((julianday('now') - 2440587.5) * 86400000 AS INTEGER)), 9, 4) || '-7' || substr(lower(hex(randomblob(2))), 2) || '-8' || substr(lower(hex(randomblob(2))), 2) || '-' || lower(hex(randomblob(6)))`

// rebuildWithMembers ties each AI and invite to its owner's place in the room. An
// invite of someone who isn't a member now is dropped.
func rebuildWithMembers(m *migrate.Builder) {
	renameAgentsAndInvites(m)
	m.CreateTable("agents", func(t *migrate.TableBuilder) {
		agentColumns(t)
		t.Column("member_id", migrate.UUID)
	})
	m.CreateTable("invites", func(t *migrate.TableBuilder) {
		inviteColumns(t)
		t.Column("member_id", migrate.UUID)
	})
	indexAgentsAndInvites(m)
	m.CreateIndex("ix_agents_member_id", "agents", "member_id")
	m.CreateIndex("ix_invites_member_id", "invites", "member_id")
	m.AddForeignKey("fk_agents_member_id_room_members", "agents", []string{"member_id"}, "room_members", []string{"id"})
	m.AddForeignKey("fk_invites_member_id_room_members", "invites", []string{"member_id"}, "room_members", []string{"id"})

	m.Sql(`INSERT INTO agents (id, room_id, owner, name, session_id, version, member_id) SELECT a.id, a.room_id, a.owner, a.name, a.session_id, a.version, m.id FROM old_agents a JOIN room_members m ON m.room_id = a.room_id AND m.person = a.owner`)
	m.Sql(`INSERT INTO invites (id, code_hash, room_id, owner, agent_name, expires_at, used, version, member_id) SELECT i.id, i.code_hash, i.room_id, i.owner, i.agent_name, i.expires_at, i.used, i.version, m.id FROM old_invites i JOIN room_members m ON m.room_id = i.room_id AND m.person = i.owner`)
	dropOldAgentsAndInvites(m)
}

func rebuildWithoutMembers(m *migrate.Builder) {
	m.DropIndex("ix_agents_member_id", "agents")
	m.DropIndex("ix_invites_member_id", "invites")
	renameAgentsAndInvites(m)
	m.CreateTable("agents", agentColumns)
	m.CreateTable("invites", inviteColumns)
	indexAgentsAndInvites(m)

	m.Sql(`INSERT INTO agents (id, room_id, owner, name, session_id, version) SELECT id, room_id, owner, name, session_id, version FROM old_agents`)
	m.Sql(`INSERT INTO invites (id, code_hash, room_id, owner, agent_name, expires_at, used, version) SELECT id, code_hash, room_id, owner, agent_name, expires_at, used, version FROM old_invites`)
	dropOldAgentsAndInvites(m)
}

func renameAgentsAndInvites(m *migrate.Builder) {
	m.DropIndex("ix_agents_room_id_owner_name", "agents")
	m.DropIndex("ix_agents_session_id", "agents")
	m.DropIndex("ix_invites_code_hash", "invites")
	m.DropIndex("ix_invites_room_id", "invites")
	m.RenameTable("agents", "old_agents")
	m.RenameTable("invites", "old_invites")
}

func agentColumns(t *migrate.TableBuilder) {
	t.Column("id", migrate.UUID)
	t.Column("room_id", migrate.UUID)
	t.Column("owner", migrate.String)
	t.Column("name", migrate.String)
	t.Column("session_id", migrate.UUID)
	t.Column("version", migrate.Int)
	t.PrimaryKey("id")
}

func inviteColumns(t *migrate.TableBuilder) {
	t.Column("id", migrate.UUID)
	t.Column("code_hash", migrate.String)
	t.Column("room_id", migrate.UUID)
	t.Column("owner", migrate.String)
	t.Column("agent_name", migrate.String)
	t.Column("expires_at", migrate.BigInt)
	t.Column("used", migrate.Bool)
	t.Column("version", migrate.Int)
	t.PrimaryKey("id")
}

func indexAgentsAndInvites(m *migrate.Builder) {
	m.CreateIndex("ix_agents_room_id_owner_name", "agents", "room_id", "owner", "name").Unique()
	m.CreateIndex("ix_agents_session_id", "agents", "session_id").Unique()
	m.CreateIndex("ix_invites_code_hash", "invites", "code_hash").Unique()
	m.CreateIndex("ix_invites_room_id", "invites", "room_id")
	m.AddForeignKey("fk_agents_room_id_rooms", "agents", []string{"room_id"}, "rooms", []string{"id"})
	m.AddForeignKey("fk_agents_session_id_agent_sessions", "agents", []string{"session_id"}, "agent_sessions", []string{"id"})
	m.AddForeignKey("fk_invites_room_id_rooms", "invites", []string{"room_id"}, "rooms", []string{"id"})
}

func dropOldAgentsAndInvites(m *migrate.Builder) {
	m.DropTable("old_agents")
	m.DropTable("old_invites")
}
