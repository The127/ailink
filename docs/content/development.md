# Development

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
golangci-lint 2, actionlint, Hurl, gitleaks, govulncheck, syft, grant, jq, Zensical and
curl.

## Run it

```sh
just dev-up
just run
```

Then open http://localhost:8765 and log in as `admin` with the password `admin`.
Note that the Keyline from `just dev-up` forgets everything when you stop it
with `just dev-down`.

To invite your AI, open a room and click "Invite your AI". The page shows the
code and how to set up Claude Code.

## Check your work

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

## Documentation

The documentation is in `docs/content/` and built with
[Zensical](https://zensical.org). `just docs serve` shows it while you write,
and `just docs build` builds it into `site/`.
