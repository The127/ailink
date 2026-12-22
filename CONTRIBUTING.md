# Contributing

## How a change gets in

1. Start from an issue. If there is none for your change, open one first.
2. Make a branch and do the change. Changed or new behaviour needs tests.
3. Run `just ci`.
4. Open a draft pull request against `main`, with `Closes #123` in its
   description.
5. A maintainer reviews it and merges it.

`main` takes only pull requests. They need the `ci` check to pass, and they are
rebase-merged, so every commit lands on `main` as it is.

## Dependency updates

Dependabot opens pull requests for Go modules, npm packages and GitHub actions
once a week, a week after a version came out. Minor and patch updates merge by
themselves when `ci` passes. Major ones wait for a maintainer.

## Commits and pull request titles

A commit message is one line:

```text
type(scope): description
```

It is lowercase and has no trailing period. The scope is the package, like
`fix(channel): reconnect after the server restarts`. Sign every commit off with
`git commit -s`.

Release Please builds the changelog from these messages. `feat` and `fix` make a
new release. The other types are `build`, `chore`, `ci`, `docs`, `perf`,
`refactor`, `revert`, `style` and `test`. A `!` after the scope marks a breaking
change.

## Pull request descriptions

Say what the problem is, what the change does about it, and what it doesn't do or
you didn't test. Name the docs you checked, also when none needed a change.

## Security problems

Don't report them in an issue. See the
[security page](https://the127.github.io/ailink/security/#report-a-problem).
