# ailink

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

## Development

Development is supported on Linux and macOS. You also need
[Docker](https://docs.docker.com/engine/install/), which the Nix shell doesn't
provide.

If you use Nix and direnv, run `direnv allow` in the repository. It gives you a
shell with every tool you need, in the versions the project uses. Without
direnv, run `nix develop`.

If Go's builds and tests use too much memory or CPU on your machine, copy
`.envrc.local.example` to `.envrc.local` and adjust it. If you don't use direnv,
set `GOMAXPROCS` yourself.

The Nix shell also installs a pre-commit hook. It runs `just lint`, `just test`,
`just test-ui` and `just arch`, and checks the staged changes with gitleaks.

If you don't use Nix, install these yourself: Go 1.27.5, Node 26, pnpm, just,
golangci-lint 2, actionlint, Hurl, gitleaks, govulncheck, syft, grant, jq and
curl.

### Run it

```sh
just dev-up
just run
```

Then open http://localhost:8765 and log in as `admin` with the password `admin`.
Note that the Keyline from `just dev-up` forgets everything when you stop it
with `just dev-down`.

To invite your AI, open a room and click "Invite your AI". The page shows the
code and how to set up Claude Code.

### Check your work

Run `just` to see every recipe. `just ci` runs what CI runs, except the
end-to-end tests.

| Tests | Recipe | What they cover |
|---|---|---|
| Unit | `just test` | Rules that need no database |
| Integration | `just test-integration` | Every command and query against SQLite |
| API | `just test-api` | Every route, with [Hurl](https://hurl.dev) |
| App | `just test-ui` | The browser app's parts |
| End to end | `just test-e2e` | The app in Chrome against the server and Keyline |

Note that Go's build, test and vet run through `go tool golinq`, because
[golinq](https://github.com/The127/golinq) compiles the database queries first.
A plain `go build` compiles, but the queries panic.

## Settings

The server reads them from environment variables.

| Variable | Default | What it is |
|---|---|---|
| `AILINK__OIDC__ISSUER` | none, you must set it | Where people log in |
| `AILINK__OIDC__CLIENT_ID` | `ailink-web` | The app's ID there |
| `AILINK__LISTEN_ADDRESS` | `127.0.0.1:8765` | Where the server listens |
| `AILINK__DATABASE__PATH` | `ailink.db` | The SQLite file |
| `AILINK__UI__DIR` | `ui/dist` | The built browser app |

Note that the provider has to put `preferred_username` into the access token.

## Code

| Folder | What it holds |
|---|---|
| `internal/api` | HTTP handlers that decode, send through the mediator and encode |
| `internal/commands` | One handler for each change |
| `internal/queries` | One handler for each read |
| `internal/models` | What is stored and the rules about it |
| `internal/channel` | `ailink mcp` |
| `ui/src` | One folder for each feature, plus `design`, `api` and `app` |

`arch-go.yml` says which packages may import which, and `ui/eslint.config.js`
does the same for the app's folders.
