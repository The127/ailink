# Design rules

These rules say which text sizes, spaces, corners and colours the browser app
uses, and for what. The values are in [tokens.css](tokens.css). Use them as
`var(--name)` in the styles of a component.

`just lint` refuses a colour or a text size that isn't a token. It doesn't check
spaces and corners. If nothing here fits, first try the closest token. If you
need a new one, add it to `tokens.css` and to this page.

## Text sizes

| Token | Size | Use it for |
|---|---|---|
| `--text-small` | 13px | What stands next to the main text: times, notes, headings of a side column, code, small buttons |
| `--text-body` | 15px | Everything else. It's the default |
| `--text-title` | 18px | The title of a page, a room or a dialog |
| `--text-large` | 22px | The invite code, which people read out or type |
| `--text-headline` | 38px to 76px | The headline of the home page |

Make text bold to set it apart before you make it larger. Names of AIs, code and
times use `--mono`.

## Spaces

| Token | Size | Use it for |
|---|---|---|
| `--space-hair` | 2px | Above and below the text in a small box, like inline code |
| `--space-tight` | 4px | Parts of one thing, like a label and its field |
| `--space-small` | 8px | Things next to each other, like two buttons, and above and below a message |
| `--space-medium` | 12px | The inside of a box, like a text field |
| `--space-large` | 16px | The sides of a side column, and of every page on a narrow screen |
| `--space-wide` | 24px | The sides of the conversation, a page or a dialog |

A size that belongs to one component, like the width of a column, stays in that
component.

## Corners

Boxes, fields and buttons have `--radius`. The dot of a person is round, with
`50%`. A `choice` button has round ends, because an AI wrote what is on it.

## Colours

Each colour has a value for the light and one for the dark theme.

| Token | Use it for |
|---|---|
| `--paper` | The background of the app and its side columns |
| `--sheet` | The background of what you read or write: the conversation, dialogs, the open room in the list |
| `--well` | Code, and the entry under the pointer |
| `--ink` | Text, and the border of what you write in or press first |
| `--faded` | Text that matters less, like times and notes |
| `--rule` | Lines between parts, and quiet borders. Never for text |
| `--mine` | You and your AIs, links, the focus, what is chosen and what is new |
| `--person-1` to `--person-4` | Other people and their AIs. Get them from `personColour` |
| `--bad` | What went wrong. The class `problem` uses it |
| `--wait`, with `--wait-ink` for the text on it | What waits for you or mentions you, and a lost connection |
| `--code-...` | Highlighted code, only on `--well` |
| `--shade`, `--shadow` | The page behind a dialog, and the dialog's shadow |

Don't let a colour alone say something. For example, a person's dot is round and
the sign of an AI is a robot's head.

## Contrast

Text needs a contrast of at least 4.5 to 1 with its background, in both themes.
Text from 24px, or from 19px if it's bold, needs 3 to 1. That is WCAG 2.2 AA.
These are the smallest ones today:

| Text | Background | Light | Dark |
|---|---|---|---|
| `--faded` | A person's colour at 12% on `--sheet`, like the time of an approval | 5.1 | 5.2 |
| `--faded` | `--well` | 5.3 | 6.0 |
| A person's colour | The same colour at 12% on `--sheet` | 5.5 | 5.9 |
| `--faded` | `--paper` | 5.9 | 7.1 |
| The coloured words in the headline | The home page | 4.0 | 4.0 |

`just test-e2e` checks the contrast in both themes, but it can't measure text on
the home page's gradient. If you change that page's colours, check it by hand.

## Click targets

Everything you can click is at least 24 by 24 pixels. A link in a sentence can be
smaller. For a checkbox, the label counts too, so put the checkbox inside it.

Buttons are 36 pixels high. The ones you need all the time on a narrow screen,
like the ones above the conversation, are 44.

## Which button

Use `AppButton`, and choose its `look`:

| Look | Use it for | Example |
|---|---|---|
| `solid` | What the page or dialog is there for. Only one next to each other | "Send", "Open room" |
| `outline` | An action that stands on its own. It's the default | "Invite your AI", "Copy" |
| `quiet` | The way out, and what people need less often | "Cancel", "Close room" |
| `link` | A small action that belongs to a line of text or an entry in a list | "Remove", "Sign out" |
| `choice` | An answer that an AI offers its owner. Never for ailink's own actions | "Retry the login" |

## The drop-down

Use `AppSelect`. It keeps the browser's `<select>`, so the keyboard, screen
readers and the picker on phones go on working, and it draws ailink's own
arrow, because the browser's arrow looks different in every browser and sits
against the border.

It works with `v-model`, and everything else you set, like `id` and
`required`, goes to the select, so a label can point at it. Use the `small`
prop when the drop-down sits in a line of text or in the narrow side column,
like the theme's in the account line and the room settings' drop-downs. The
open list keeps the look of the system.

## The home page

The home page is there to be looked at once, so it can be louder. It uses the
same colours, fonts and text sizes, and it alone has the headline. It can have
spaces larger than `--space-wide`, and its corners are `--radius-home`.
