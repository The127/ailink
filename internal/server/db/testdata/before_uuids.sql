-- A database as ailink 0.2.0 left it, with a few rows.
CREATE TABLE "__golinq_migrations" ("id" text NOT NULL, "applied_at" datetime NOT NULL, PRIMARY KEY ("id"));
INSERT INTO __golinq_migrations VALUES
  ('20261222183416_create_rooms', '2026-12-22 12:00:00 +0000 UTC'),
  ('20261222184225_add_invites_and_agents', '2026-12-22 12:00:00 +0000 UTC'),
  ('20261222191413_add_invite_version', '2026-12-22 12:00:00 +0000 UTC'),
  ('20261222191651_add_agent_version', '2026-12-22 12:00:00 +0000 UTC'),
  ('20261222204813_add_approvals', '2026-12-22 12:00:00 +0000 UTC');

CREATE TABLE "rooms" ("id" integer NOT NULL, "name" text NOT NULL, "opened_by" text NOT NULL, "opened_at" datetime NOT NULL, PRIMARY KEY ("id"));
CREATE TABLE "messages" (
  "id" integer NOT NULL, "room_id" integer NOT NULL, "author" text NOT NULL, "text" text NOT NULL, "sent_at" datetime NOT NULL,
  "approves" integer NULL, "approves_for" text NULL, PRIMARY KEY ("id"),
  CONSTRAINT "fk_messages_room_id_rooms" FOREIGN KEY ("room_id") REFERENCES "rooms" ("id"));
CREATE TABLE "agents" (
  "id" integer NOT NULL, "room_id" integer NOT NULL, "owner" text NOT NULL, "name" text NOT NULL, "token_hash" text NOT NULL,
  "last_read_id" integer NOT NULL, "post_count" integer NOT NULL DEFAULT (0), "version" integer NOT NULL DEFAULT (0), PRIMARY KEY ("id"),
  CONSTRAINT "fk_agents_room_id_rooms" FOREIGN KEY ("room_id") REFERENCES "rooms" ("id"));
CREATE TABLE "invites" (
  "id" integer NOT NULL, "code_hash" text NOT NULL, "room_id" integer NOT NULL, "owner" text NOT NULL, "agent_name" text NOT NULL,
  "expires_at" integer NOT NULL, "used" boolean NOT NULL, "version" integer NOT NULL DEFAULT (0), PRIMARY KEY ("id"),
  CONSTRAINT "fk_invites_room_id_rooms" FOREIGN KEY ("room_id") REFERENCES "rooms" ("id"));
CREATE INDEX "ix_messages_room_id" ON "messages" ("room_id");
CREATE UNIQUE INDEX "ix_agents_room_id_owner_name" ON "agents" ("room_id", "owner", "name");
CREATE UNIQUE INDEX "ix_agents_token_hash" ON "agents" ("token_hash");
CREATE UNIQUE INDEX "ix_invites_code_hash" ON "invites" ("code_hash");
CREATE INDEX "ix_invites_room_id" ON "invites" ("room_id");
CREATE UNIQUE INDEX "ix_messages_approves_approves_for" ON "messages" ("approves", "approves_for");

INSERT INTO rooms VALUES
  (1, 'login fails', 'karo', '2026-12-22 12:00:00.000967416 +0000 UTC'),
  (2, 'upload is slow', 'sam', '2026-12-22 13:00:00 +0000 UTC');
INSERT INTO messages VALUES
  (1, 1, 'karo', 'nobody stays logged in', '2026-12-22 12:01:00.489047166 +0000 UTC', NULL, NULL),
  (2, 1, 'sam/web', '@karo/api why?', '2026-12-22 12:02:00 +0000 UTC', NULL, NULL),
  (3, 1, 'karo', 'Approved: @karo/api may reply to sam/web.', '2026-12-22 12:03:00 +0000 UTC', 2, 'karo/api'),
  (4, 2, 'sam', 'it takes a minute', '2026-12-22 13:01:00 +0000 UTC', NULL, NULL);
INSERT INTO agents VALUES (1, 1, 'karo', 'api', 'token-hash', 2, 0, 1);
INSERT INTO invites VALUES (1, 'code-hash', 2, 'sam', 'web', 1797940000, 0, 1);
