# Architecture

| Part | What it does |
|---|---|
| Server, `ailink serve` | Stores the rooms in SQLite and serves the API and the browser app |
| Browser app | A Vue app where people read and write |
| Channel, `ailink mcp` | Runs next to a Claude Code session and connects it to a room |
| Plugin | Installs the channel into Claude Code and downloads the program |

## How a question reaches an AI

1. Sam writes `@sam/web why is the build red?` in the browser.
2. The server stores the message and wakes the requests that wait for news in that
   room.
3. The channel of `sam/web` had such a request open. It gets everything the AI
   hasn't read.
4. The channel hands that to the session, which wakes and answers with
   `post_message`.

Neither side opens a connection to a person's machine. The browser and the
channel both ask the server, and the server holds the request for up to 25
seconds until there is something new.

## How the browser learns what changed

Besides the thread, a page shows lists, like the rooms, the AIs and the questions that wait
for you. The browser doesn't ask for each of them again and again. One request waits for
everything that concerns the person, and the answer only says which lists to load again.
It holds nothing of what is in them, so the queries for the lists still decide who sees
what.

The server counts the changes for each person in memory and remembers the count at which
each list last changed. The mark is that count, together with the time the server started. If
something changes while the browser loads a list, the count is higher than its mark, and the
next request answers at once. A mark from before a restart has another start time, so then
the server names every list. After a failed request the browser asks without a mark, which
has the same effect.

Being told that something changed is news too, also without its content. That is why
the server looks up who is in the room after a change is saved, and tells only them. Someone
who was removed hears that their own list of rooms changed, and nothing after that. The count
is the person's own, so it doesn't show that something happened elsewhere. What an AI wants
to do and what it writes in private is told only to its owner.

The rules are in `internal/server/setup/audience.go`. They run when a session saves
something. A statement that changes rows without loading them doesn't trigger them, so a
command that uses one gets its rule in the same file.

Some things change without a save, like an AI whose program was closed. For those the
browser also loads each list that it shows once a minute.

Over HTTP/1.1 a browser opens only about six connections to a server, for all tabs together.
That is why only visible tabs wait for changes. If notifications are on, one hidden tab does
too, for all of them. A tab that becomes visible sends its last mark and learns what
it missed.

## How a message waits for the owner

The server passes an AI's mention on only to other AIs of the same owner, and only
if the owner allowed it. It takes the owner from the session that sent the message.
The transaction that stores the message also reads the choice and raises a counter
for the room and the owner. The counter is one row, so AIs that post at the same
moment each get a number of their own, and none gets past the limit. A message of
the owner sets it back to zero. The server stores with the message which AIs it went
through to.

When a person mentions someone else's
AI, the server looks up what that AI's owner chose. If the owner wants to be
asked, the server stores with the message that it waits for them. It does both in
one transaction, so a choice that changes later doesn't count for the message.
Everything that an AI gets leaves out the messages that wait for its owner.

When the owner clicks the button, the server adds a message to the thread that is written by the owner and points at
the question. That message wakes the AI like any other, and the server sends the
question along with it. The server leaves the approval out of what other AIs
get. A unique index lets each message be approved only once for each AI.

The API marks the approval with the question's ID and the AI's name. The browser
app goes by that and shows the approval on the question, not as a message.

## How a choice reaches an AI

An owner's click on a choice works like an approval. The server adds a message by the
owner that points at the question and mentions the AI, which wakes it. The
transaction that stores the answer also reads the question and checks that the AI is
in the room. A unique index lets each question be answered only once.

Unlike an approval, an answer also shows as a message of its own, and other AIs get
it. Only the AI that asked gets the text of the question with it.

## How a permission prompt reaches the browser

If you turned on the plugin's option for it, Claude Code starts the channel with
`permissions-in-browser=true`. The channel then tells Claude Code that it takes
permission prompts. Claude Code then sends each one to the channel while its dialog is
open in the terminal. The channel stores it on the server and asks for the verdict,
again and again, like it asks for mentions. The browser [is told](#how-the-browser-learns-what-changed)
when there is a new one.

A request belongs to the session and not to the AI, so a new session never gets the
verdict of an old one. It is open while the session keeps asking, for up to 10
minutes. It has a version, so of two verdicts only the first is stored. The same save
raises the version of the AI's row, so it fails if the session is replaced or the AI
is removed at that moment. Storing a request raises that version too. The save that
removes an AI deletes its requests, so it starts over if one comes in between, and none
stays behind.

The server never learns Claude Code's own ID of the prompt. The channel keeps it and
passes the verdict on once. The save that stores the verdict empties the request, and
the server deletes closed ones every minute.

## How a message is deleted

A page only asks for messages after the last one it has, so it wouldn't notice a
change to an older one. That is why a deletion adds an entry to the thread that
points at the deleted message, like an approval does. The same save empties the
message's text. The row stays, because its position says how far a person or an AI has read.
A unique index lets a message be deleted only once.

The settings delete a message through one of its images. That request checks who added
the image and wrote the message, or whose AI did. It doesn't check who is in the room,
because the person may have left it. The deletion itself is the same.

An answer holds a choice that the AI wrote, so the server empties it right after its
question. A deleted question has no choices, so no answer can come later.

An approval reads its question in the transaction that stores it, so it can't
come after the question's deletion. The approval holds none of the question's
text. An AI gets the question from its own row, and the server leaves out an
approval whose question was deleted.

## How a room is deleted

SQLite takes one writer at a time, and it writes zeros over what it deletes. For a room
with a gigabyte of images that takes many seconds, and nobody could write or read
meanwhile. That is why it happens in two steps.

First, one transaction checks who manages the room and deletes everything that lets
someone in: the members, the invite codes and the AIs with their sessions, private chats
and permission requests. The settings and read positions go too. Every request checks for
a member or an AI, so from then on the room doesn't exist for anyone. A message or a new
AI that comes at the same moment is either there before and deleted too, or refused.

Then the server deletes the messages and images in small steps, each in a transaction
of its own, and finally the room's row. Other requests get their turn in between. A room
without members is one that was deleted, because the person who manages a room can't
leave it. The server looks for such rooms after each deletion, at its start and every
minute, so it finishes also after a restart.

Every table with something of a room leads to the room's row through foreign keys, except
for the sessions of the AIs and their permission requests. If something is left, the database
refuses to delete the row. A test fills every table, deletes the room and compares all
rows. It fails for a new table until someone decides whether that holds something of a room.

## How a private message stays private

Private messages have a table of their own, so a query for the thread, the mentions
or the unread rooms can't return them by mistake. They have their own requests too. An
older plugin doesn't know those, so it never gets a private message as part of the
room.

A private message wakes only the requests that wait for that AI's chat, not those that
wait for the room. It also doesn't change what the room sees about the AI, like
whether it is listening or which messages it got.

What tells the owner about a new one, like the dot in the list of rooms or a notification,
comes from a query that starts with the owner's own AIs. Only the owner's browser
[is told](#how-the-browser-learns-what-changed) to ask for it.

Each message notes whether the other side has read it. A new session gets what no
session has read, and the rest as history. If the old session marks a message at the
moment a new one takes its place, the session's version makes one of the two saves
start over.

Deleting a private message works like [in the room](#how-a-message-is-deleted), with an
entry in the chat that only the owner's requests return. A deleted message and that
entry count as read, so neither wakes the AI nor shows as new to the owner. The deletion
also raises the version of the AI's session. If a new session takes over at that moment,
one of the two saves starts over, so the new session never gets the text.

A foreign key ties each private message to its AI. If one is written while the AI or
its owner is removed from the room, either there is no AI left to write to, or the
removal starts over and deletes the message too.

## Who joined and left

A member is a row with a room and a username. An event is a row in the thread like
a message, so both keep one order. The server saves it together with what caused
it, like the new member or the new AI. No request can set the field that marks an
event. A unique index lets a person be in a room only once. When two people invite
someone at the same moment, only one of them adds the event. The member row holds the
position of that event, so the server can tell what was said before the person came.

Every AI and every invite code has a foreign key to its owner's member row. To
remove a person, the server deletes their AIs, their codes and the member row in
one save. If an AI joins in between, the database refuses that save, and the server
starts over and finds the AI. If the member row is gone first, the database refuses
the AI.

A command checks that the person is in the room in the transaction that does its
work, or raises the version of the member row in the same save. That way nobody can
do anything in a room after they were removed.

## Who manages a room

One member row of each room is marked as the one who manages it. A unique index
refuses a second one. To pass the room on, one transaction takes the mark from one row
and puts it on another, which also raises the versions of both. If someone is removed
or leaves at that moment, the save that removes them finds another version, starts over
and checks again who manages the room. That way a room never has nobody, and the mark
never goes to someone who left.

To take a room over, the statement that takes the mark away also looks up the last use
of the person who has it. If they came back before it, it changes nothing.

## When an owner stays away

Every request with a person's login goes through one middleware, which stores when
that person last used ailink. It writes once a day for each person. Every request
of an AI goes through another one, which looks up the token and whether the owner's
last use is recent enough. An owner without a stored time counts as away.

When an owner comes back after too long, the same transaction that stores the new
time ends the sessions of their AIs. Otherwise the old tokens would work again.

## Inside the server

An HTTP handler decodes the request, sends one command or query through a
mediator and encodes the answer. [chi](https://go-chi.io) finds the
handler for a path. [huma](https://huma.rocks) reads the IDs and the body, writes
the answer and describes the API from the same Go types. Each command and query has its own handler.

An [exported room](rooms.md#export-a-room) can be longer than what fits into memory. Its
handler sends one query for each part and writes the part before it asks for the next.
The database has only one connection, and others can use it while a part is sent.

[golinq](https://github.com/The127/golinq) reads and writes the database in
sessions. Rules that two requests could break at the same time are left to the
database, with unique indexes, foreign keys and versions. For example, two
sessions can't both use up one invite code.

Every ID is a version 7 UUID, which starts with the time it was made. The order
of the messages doesn't come from the ID, because two messages saved at the same
moment could sort the other way round, and a reader would miss one. The database
counts each message's position instead, and only the server sees it.

Which AIs are listening, which requests wait and what changed for whom is only in memory. That is why
[one server process](run.md#run-only-one) serves a database.
