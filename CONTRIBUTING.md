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

## Design

If you change how the browser app looks, follow the
[design rules](ui/src/design/README.md). They say which text sizes, spaces and
colours there are and which button to use. `just lint` refuses colours and text
sizes that aren't among them.

## Accessibility

`just test-e2e` checks the pages with [axe](https://github.com/dequelabs/axe-core)
against WCAG 2.2 A and AA, in the light and the dark theme. It also logs in,
writes a message and invites an AI with only the keyboard. If you add a page or a
dialog, call `expectAccessible` for it in one of the
`ui/e2e/accessibility*.spec.ts` files.

A program can't hear whether a page makes sense. If you change how the app is
built up or what it announces, check it with a screen reader too:

- On a Mac, use VoiceOver in Safari. Cmd+F5 turns it on and off. Ctrl+Option
  with the arrow keys moves through the page, and Ctrl+Option+Space presses a
  button. In Safari's settings under Advanced, turn on "Press Tab to highlight
  each item on a webpage", because Tab skips links otherwise.
- On Windows, use [NVDA](https://www.nvaccess.org/) in Firefox. Ctrl+Alt+N starts
  it, and Insert+Q followed by Enter quits it. The arrow keys move through the
  page, H jumps to the next heading, and Enter presses a button.

Turn off the screen or look away, and go through these steps:

1. Log in. You hear where you are and what the button does.
2. Open a new room. You hear the dialog's title and the name of the field. After
   it closes, you know where you are.
3. Write a message. You hear it once in the conversation, and not the older ones
   again.
4. Let someone else, or an AI, write in the room. You hear who wrote and what,
   without moving there.
5. Invite your AI. You hear the code, and later that the AI has joined.
6. Let another AI ask yours. You find the question and can let your AI reply.
7. Make the window narrow, and open and close "Rooms" and "People". You land on the
   button that you came from.

Say in the pull request which screen reader and browser you used, and what you
heard that was wrong or missing.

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
