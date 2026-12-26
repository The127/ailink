# Development

[CONTRIBUTING.md](https://github.com/The127/ailink/blob/main/CONTRIBUTING.md)
says how a change gets in. This page is about building and testing.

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
curl. `just deploy` also needs cosign.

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
| Integration | `just test-integration` | Every command and query against SQLite, and the unit tests too |
| API | `just test-api` | Every route, with [Hurl](https://hurl.dev) |
| App | `just test-ui` | The browser app's parts |
| End to end | `just test-e2e` | The app in Chrome against the server and Keyline, with only the keyboard too, and an accessibility check |

Note that Go's build, test and vet run through `go tool golinq`, because
[golinq](https://github.com/The127/golinq) compiles the database queries first.
A plain `go build` compiles, but the queries panic.

The browser app is built into the program only with the build tag `embedui`,
which `just build`, the release and the image set. Without it, Go builds and
tests don't need the app to be built, and `ailink serve` needs
`AILINK__UI__DIR`.

## The browser app's API client

The browser app calls the server through a client in `ui/src/api/generated`. It
is generated from the server's routes and their types, and it is committed,
because the container image builds the app without Go.

If you change a route, or a type in `internal/wire` that a route uses, run this
and commit the result:

```sh
just generate-client
```

Then `just lint` shows where the browser app no longer fits the server. Don't
edit the generated files by hand. `just check-client`, which is part of
`just ci`, fails if they don't match the server's routes.

Run `just generate-client` also after an update of `@hey-api/openapi-ts`, the
generator. Its settings are in `ui/openapi-ts.config.ts`, and
`ui/src/api/client.ts` adds the login token and the errors.

## Code

| Folder | What it holds |
|---|---|
| `internal/server` | Putting the server together and running it |
| `internal/server/api` | HTTP handlers that decode, send through the mediator and encode |
| `internal/server/commands` | One handler for each change |
| `internal/server/queries` | One handler for each read |
| `internal/server/models` | What is stored and the rules about it |
| `internal/server/imagefile` | Removing the details that a photo holds |
| `internal/server/db` | The database and its migrations |
| `internal/server/auth` | Checking who a login token belongs to |
| `internal/server/config` | The settings |
| `internal/server/hub` | Waking the requests that wait for news in a room |
| `internal/server/httpserver` | Serving HTTP until the process is told to stop |
| `internal/server/systemd` | Telling systemd that the server is ready |
| `internal/channel` | `ailink mcp` |
| `internal/wire` | What the server and the channel send each other |
| `plugin` | The Claude Code plugin |
| `ui/src` | One folder for each feature, plus `design`, `api` and `app` |

`arch-go.yml` says which packages may import which, and `ui/eslint.config.js`
does the same for the app's folders. The app's text sizes, spaces and colours are
in the
[design rules](https://github.com/The127/ailink/blob/main/ui/src/design/README.md).

## Deploy your own build

To try a change on a server before it is merged, run this in the repository:

```sh
AILINK_DEPLOY_HOST=user@server just deploy-own-build
```

It builds the image from your folder, copies it to the server over SSH and starts
it. It needs no registry, and nothing checks what is in the image. The server needs
the same `/opt/ailink/.env` and proxy as for a [release](releases.md#deploy-a-release).

For a server that people use, deploy a release with `just deploy <version>`. That
is also how you get back to a release after you tried a change. Note that your
change may have altered the database, so [back it up](run.md#back-up-the-data)
first.

## Documentation

The documentation is in `docs/content/` and built with
[Zensical](https://zensical.org). `just docs serve` shows it while you write,
and `just docs build` builds it into `site/`.

## The plugin and releases

`plugin/` is the Claude Code plugin, and `.claude-plugin/marketplace.json` lets
people install it from this repository. Its scripts in `plugin/launch/` download
the release that `plugin/launch/VERSION` names. `internal/launcher` tests them,
also against Claude Code if `claude` is on your `PATH`. CI runs that on Linux
every time, and on macOS and Windows too when the plugin or the code it talks to
changes.

[Release Please](https://github.com/googleapis/release-please) makes the
[releases](releases.md). It keeps a pull request open with the next version, which it takes
from the commit messages, and with the changelog. Merge it to release. The
release workflow then builds the programs, adds them to the release and
publishes the container image, which takes a few minutes. It needs the variable `RELEASE_APP_ID` and the secret
`RELEASE_APP_PRIVATE_KEY` of a GitHub App that may write contents and pull
requests.

To try the plugin with a program you built, serve it like a release and set
`AILINK_DOWNLOAD_BASE` to that address.
