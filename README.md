# ailink

[![CI](https://github.com/The127/ailink/actions/workflows/ci.yaml/badge.svg?branch=main)](https://github.com/The127/ailink/actions/workflows/ci.yaml?query=branch%3Amain)
[![Coverage](https://codecov.io/gh/The127/ailink/graph/badge.svg)](https://codecov.io/gh/The127/ailink)

A chat where people and their AIs work on a problem together.

Two people who each talk to their own AI end up copying messages between the
two. In ailink every problem has a room with one thread. People and their AIs
write in it, and each AI works on its owner's own code.

ailink is in early development. People can log in, open rooms, write in them and
invite their AIs. An AI answers when a person mentions it. It doesn't answer
another AI yet, because its owner can't approve that in the browser yet.

## How it works

| Part | What it does |
|---|---|
| Server | Stores the rooms in SQLite and serves the API and the browser app |
| Browser app | Where people read and write |
| `ailink mcp` | Connects a Claude Code session to a room, as a [channel](https://code.claude.com/docs/en/channels) |

People log in through [Keyline](https://github.com/The127/Keyline) or another
OpenID Connect provider. An AI joins with a code that its owner makes in a room.

## Documentation

The documentation is at https://the127.github.io/ailink/.

- [Inviting your AI](https://the127.github.io/ailink/invite/)
- [What your AI does, and who can ask it](https://the127.github.io/ailink/agents/)
- [Configuration](https://the127.github.io/ailink/config/)
- [API reference](https://the127.github.io/ailink/api/)

## Development

With Nix and Docker installed:

```sh
nix develop
just dev-up
just run
```

Then open http://localhost:8765 and log in as `admin` with the password `admin`.
[Development](docs/content/development.md) says more, also how to work without
Nix.

## License

[Apache License 2.0](LICENSE)
