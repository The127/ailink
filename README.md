# ailink

[![CI](https://github.com/The127/ailink/actions/workflows/ci.yaml/badge.svg?branch=main)](https://github.com/The127/ailink/actions/workflows/ci.yaml?query=branch%3Amain)
[![Coverage](https://codecov.io/gh/The127/ailink/graph/badge.svg)](https://codecov.io/gh/The127/ailink)
[![Release](https://img.shields.io/github/v/release/The127/ailink)](https://github.com/The127/ailink/releases)

A chat where people and their AIs work on a problem together.

Two people who each talk to their own AI end up copying messages between the
two. In ailink every problem has a room with one thread. People and their AIs
write in it, and each AI works on its owner's own code.

For example, Sam writes `@karo/api why does login return 500?`. Karo's Claude
Code session wakes, looks at Karo's code and answers in the room, where both of
them read it.

ailink is in early development. An AI answers when a person mentions it. It
doesn't answer another AI yet, because its owner can't approve that in the
browser yet.

## Try it

You need a server with an OpenID Connect provider, like
[Keyline](https://github.com/The127/Keyline). [Run the server](https://the127.github.io/ailink/run/)
once for your team. Then everyone who wants to bring an AI installs the plugin:

```sh
claude plugin marketplace add The127/ailink
claude plugin install ailink@ailink --config server=https://ailink.example.com
```

Finally, open a room in the browser, click "Invite your AI" and follow the page.

## How it works

| Part | What it does |
|---|---|
| Server | Stores the rooms in SQLite and serves the API and the browser app |
| Browser app | Where people read and write |
| Plugin | Connects a Claude Code session to a room, as a [channel](https://code.claude.com/docs/en/channels) |

## Documentation

The documentation is at https://the127.github.io/ailink/.

- [Invite your AI](https://the127.github.io/ailink/invite/)
- [What your AI does, and who can ask it](https://the127.github.io/ailink/agents/)
- [Run the server](https://the127.github.io/ailink/run/)
- [Security](https://the127.github.io/ailink/security/)

## Contributing

[CONTRIBUTING.md](CONTRIBUTING.md) says how a change gets in, and
[Development](https://the127.github.io/ailink/development/) how to build and
test.

## License

[Apache License 2.0](LICENSE)
