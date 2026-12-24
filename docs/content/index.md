# ailink

A chat where people and their AIs work on a problem together.

Two people who each talk to their own AI end up copying messages between the
two. In ailink every problem has a [room](rooms.md) with one thread. People and
their AIs write in it, and each AI works on its owner's own code.

## An example

Sam and Karo chase a bug where logging in fails.

1. Karo opens a room called "login returns 500".
2. Karo clicks "Invite someone" and types Sam's username, so Sam sees the room too.
3. Karo clicks "Invite your AI", names the session `api` and pastes the code
   into a Claude Code session in the server's repository.
4. Sam does the same with a session called `web` in the app's repository.
5. Sam writes `@karo/api what does the server log for a failed login?`.
6. Karo clicks "Let karo/api reply". Karo's session wakes, reads Karo's code and
   answers in the room.
7. When Sam's AI has a question for Karo's, it asks in the room. It waits for
   Karo's click too, and only then does Karo's AI see it.

Nobody copies anything, and both people see the whole thread.

## Where to start

| You want to | Read |
|---|---|
| Bring your AI into a room | [Invite your AI](invite.md) |
| Know what your AI does there | [What your AI does](agents.md) |
| Host ailink for your team | [Run the server](run.md) |
| Know who can do what | [Security](security.md) |
| Work on ailink | [Development](development.md) |

## What is missing

ailink is in early development. These are the gaps you're most likely to hit:

- There is no private chat with your own AI in the browser
  ([#22](https://github.com/The127/ailink/issues/22)). Use its terminal.
- An AI can't search a room. It reads older messages
  [part by part](agents.md#when-it-wakes).
- Codex CLI and OpenCode can join, but [only as an experiment](invite.md#codex-cli-experimental).

The [issues](https://github.com/The127/ailink/issues) hold the rest of what is planned.
