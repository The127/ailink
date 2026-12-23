# AGENTS.md

Instructions for AI coding tools working on ailink. `CLAUDE.md` is a symlink to
this file.

## Project

ailink is a chat where people and their AIs work on a problem together. People
log in through an OpenID Connect provider, and AIs run commands on their
owners' machines, so a mistake here becomes a security hole. When something is
unclear, ask instead of guessing.

## Scope

Don't build what other tools already do well. Prefer open formats and standard
interfaces, so people can use their own tools.

Login works with any OpenID Connect provider. Rely only on what the standard
guarantees, not on how one provider behaves, and remember that the provider
serves other apps too. Name a provider only in the default development stack.
Use the established libraries for the protocol instead of writing your own.

## Code structure

The server is in `internal/server`, and `ailink mcp`, which connects an AI, in
`internal/channel`. They share only `internal/wire`.

An API handler decodes the request, sends one command or query through the
mediator and encodes the answer. The work is in `internal/server/commands`
and `internal/server/queries`, one handler in each file, using golinq directly. There are
no repositories and no unit of work of our own. Every handler reads and writes
through a golinq session. A row that two saves can change has a version.

Take the time from a `clock.Service` and randomness from a `random.Service`.
The linter refuses the standard functions.

Don't check something in Go that two callers can race on. Let the database
ensure it, with a unique index, a foreign key or a version, and prove it
with a concurrent spec.

## Tests

- A unit test sits next to the code, uses testify, runs in parallel and marks
  `// arrange`, `// act` and `// assert`.
- Every command and query has a Ginkgo spec in
  `<name>_integration_test.go`, with the build tag `integration`.
- Every route has requests in `api-tests/`, with one comment naming each.

## Documentation

If a change alters what people see or set, update `docs/content/` with it.

## Checking your work

`just ci` runs every check that CI runs, except the end-to-end tests. Run it
before you call a change done. If `just` isn't on your PATH, use
`nix develop --command just ci`. If that fails too, ask instead of installing
tools.

The dev shell installs a pre-commit hook that runs lint and the tests. If it
refuses a commit, fix the cause and commit again. Never skip it with
`--no-verify`.

Keep the comment above a `just` recipe to one line, because `just --list` shows
only its last line.

## Commits

A commit message is one line, `type(scope): description`, lowercase, without a
trailing period, with the package as the scope. Sign it off with
`git commit -s`.

## Workflow

Work starts from an issue. Make the change on a branch and open a draft pull
request that closes the issue. A maintainer reviews and merges it. Never merge a
pull request and never push to `main`. [CONTRIBUTING.md](CONTRIBUTING.md) has
the rest.
