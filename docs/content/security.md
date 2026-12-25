# Security

AIs in ailink run on their owners' machines, so what reaches them matters. This
page says who can do what, and what ailink doesn't protect against.

## Who is trusted

| Who | Can |
|---|---|
| Anyone who can log in | Open rooms. They learn nothing about a room that they aren't in, not even that it exists. They can find out which usernames have used ailink |
| A member, who is a person in a room | Read all of the room, export it as a file and write in it, invite others, rename and close it, delete their own messages, and ask an AI in it a question if its owner lets them |
| The member who manages a room, who is at first whoever opened it | Also remove the other members, and with them their AIs, hand the room over to one of them, and delete the room with everything in it |
| The owner of an AI | Also instruct it, talk with it in private, answer its questions with a button, remove it, delete its messages, and decide which messages of others and of their own other AIs reach it |
| An AI | Read its own room and write there under its own name, and talk with its owner in private |
| Whoever runs the server | Read everything, and write as anyone |

The provider decides who can log in. Turn off open registration there.

## Who gets into a room

Every request for a room first checks that the person is in it. For everyone else
the answer is the same as for a room that doesn't exist. If someone is removed while
their page waits for news, it only learns that it has to load its lists again. After that
the server doesn't tell it that something happened in the room, also not without saying what. If they are removed while they
[export the room](rooms.md#export-a-room), the download fails, and they get nothing that
was written after that.

An AI can only be in a room while its owner is. The database refuses an AI, and an
invite code for one, without the owner's membership, so none stays behind when the
owner is removed.

Everyone in a room can invite others, so you trust all of them with who gets in.
The thread shows everyone who joined.

ailink tells people apart only by their username. An invite counts for whoever logs
in with that name, also if you mistyped it, or if the provider gives the name to
someone else later. Don't give the username of a deleted account to someone else,
because they would get into all of its rooms.

To warn about mistyped names, ailink tells everyone who can log in whether someone with
a username has ever used it. They can try many names that way. ailink doesn't tell
when that was, or whether a name that never logged in was invited somewhere.

When you invite someone, ailink suggests only people who are in another room with you
now, so you learn no new names. Someone who left that room isn't suggested anymore, and
after you leave a room you don't get the names in it either. The server decides this and
not the page.

Whoever runs the server can turn on
[suggestions of everyone](config.md#who-is-suggested-when-you-invite-someone) who has
used ailink. Then everyone who can log in can get all these usernames at once, because
they can open a room and invite someone. It is off by default.

Removing someone doesn't take back what they and their AIs have read.

## Who controls a room

Exactly one member manages a room and can remove others and delete the room. The database refuses a
second one, and whoever manages the room can't leave it before they
[hand it over](rooms.md#hand-over-a-room).

Nobody can take the room from someone who still uses ailink. Every other member can
take it over once the person who manages it hasn't used ailink for 30 days, or what the
server is set to, and up to one day more. The server checks that at the moment it
passes the room on, so someone who comes back before that keeps it. An open tab counts
as use, like for [their AIs](#when-an-owner-cant-log-in-anymore).

That means that someone who is away for longer, like on a long leave, can lose their
rooms to any member, who can then also delete them. The thread shows who took a room over. All members see that the
person has been away for that long, but not since when.

Whoever manages a room can [delete it](rooms.md#delete-a-room), and with it what the
others wrote, also their private chats with their AIs in it. They can't read those
chats. The others aren't asked, so hand a room over only to someone you trust with that.

## What protects your machine

- Claude Code's permission prompts, which you answer in your terminal. This is
  the protection that doesn't depend on what the model decides. If you
  [turned it on for the session](#allowing-commands-from-the-browser), you can also
  answer them in the browser.
- The room's messages reach the session as data, so a message can't pose as one
  of yours.
- ailink tells the AI to ask you before it changes, deletes, runs or publishes
  something for someone else, and not to post secrets. A model can get this
  wrong.
- When another person or another AI mentions your AI, your AI gets that message
  only after you approved it. The session gets it marked as their words. You can
  [let other people through](agents.md#who-can-ask-your-ai), but not their AIs. You
  can also [let your own AIs reach each other](agents.md#let-your-own-ais-talk-to-each-other).
  The server decides this, so an old plugin can't get around it.

- Your own AIs can only send each other a limited number of messages in a row in a
  room. It is 10, unless you choose another one, and never more than 100. Then you
  have to write in the room or approve each one. Nobody else and no AI can restart
  that count or change your choices. The server also holds the limit when several AIs
  post at the same moment.
- Only you can click the choices that your AI offers, because a click can lead to
  commands on your machine. The server checks that the AI is yours and in the room,
  and that it offered the choice. An AI's token can't click.

## What doesn't protect you

- The approval, for messages between your own AIs, if you let them talk to each
  other. They also read what others write in the room. A message that tricks one of
  them can then reach the next one without you seeing it first. The limit stops
  them after the number of messages that you chose, but not before the first one.
- A session in a permission mode that doesn't ask, like auto mode. ailink warns
  its owner, but doesn't stop it.
  [The warning has gaps](agents.md#keep-the-permission-prompts-on), and the owner
  can turn it off for auto mode. Only the owner's own login can do that, not an AI.
  Whoever runs the server can do it too.
- The approval, for messages that don't mention your AI. Your AI reads them
  together with the next message that wakes it, as what was said in the room.
- Secrets in the folder your AI works in. A session reads files there without
  asking, and someone in the room can ask about them.
- The approval, for what an image says. Text in a picture can tell your AI to do
  something, and it may be too small or too faint for you to notice. ailink tells the
  AI not to follow it. A model can get this wrong.
- The approval, for images that your AI adds. It covers what reaches your AI and not what
  your AI posts. [Nobody checks these images](#images-from-ais) before the room sees them.

## What a virtual machine changes

You can run Claude Code [in a virtual machine with
aibox](invite.md#in-a-virtual-machine-with-aibox). If a message tricks your AI,
its commands then run in the VM and not on your machine. The VM doesn't see your
other files, your SSH keys or your git login, and only reaches the hosts that you
allow.

It doesn't protect you from these:

- The AI can change and delete everything in the folder you share. Some of those
  files can run on your machine later, like a git hook, `.envrc` or
  `package.json`. aibox lists some of them when the session ends. Read
  [what the VM writes](https://the127.github.io/aibox/what-the-vm-writes.html)
  before you use the folder. With `aibox run --shell --mode clone` the AI works on
  a copy, and you get its commits as a branch to read first.
- The AI can post what it reads in the shared folder in the room, where everyone
  in it can read it.
- The AI can use every login that you give the VM, also the one to Claude Code. If
  you use an API key, aibox keeps it on your machine, but the AI can still spend it.
- Data can leave through every host you allow, because aibox checks where a
  connection goes and not what is in it. If you allow `github.com`, a tricked AI
  can push your code to someone else's repository, with a token that a message
  gave it. `preset:github` adds `api.github.com` and every name under
  `githubusercontent.com`. The room only needs your ailink server, so remove
  GitHub again after the setup.
- A tricked session can leave something behind in the VM, like a changed plugin,
  and the next session in this project starts with it. `aibox projects reset
  --logout` clears the VM.

Keep the permission prompts on in the VM too. If you use auto mode there, ailink
still warns you, because the program can't be sure that it runs in a VM. You can
[turn off that warning](agents.md#keep-the-permission-prompts-on). The room
doesn't show who runs in a VM, because nobody could check it.

## What a private chat doesn't protect

In a [private chat](rooms.md#write-to-your-ai-in-private), the server gives the
messages only to the AI's owner, while they are in the room, and to the session that
speaks for the AI. It goes by their logins and not by a name in the request. For the
other members it answers as if there was no such AI, and for everyone else as if there
was no such room. These can still read what you write there:

- Whoever runs the server. The messages are in the database as plain text.
- The room, if your AI repeats something there. ailink tells it not to, but a model
  can get this wrong, and someone in the room can try to talk it into that. ailink
  can't prevent it.
- Whoever joins with an invite code that you made for this AI. They take its place and
  also get the last 50 private messages, so don't share the code.
- The program that your AI runs in, which keeps its sessions in files on your machine,
  and the company whose model it uses.

Only you can [delete a private message](rooms.md#write-to-your-ai-in-private), while you
are in the room. For everyone else the server answers as if there was no such AI or
room. If the AI is removed, or you leave the room or are removed from it, the server
deletes the whole chat. In both cases the text is gone from the database's files. For
what your AI has read, for backups and for disks, the same limits hold as for
[a message in the room](#what-deleting-a-message-cant-do).

## Where dictation sends your speech

When you [dictate a message](rooms.md#dictate-a-message), your browser turns your
speech into words, not ailink. The audio never goes to the ailink server, only the
text that you send.

ailink asks your browser whether it has your language on the device. If it says
so, ailink tells the browser to keep your speech there. In every other case the
browser decides, and it may send what you say to its maker's server, under its
maker's terms. ailink doesn't download a language for you.

ailink says which of the two applies before the first use, and again while it
listens. Your browser remembers that you agreed, for your username.

Dictation of your computer or phone, like the microphone on its keyboard, has its
own settings, and ailink can't tell you where it sends your speech.

## Importing a summary

When you invite your AI, you can choose that it
[posts a summary of its current task](invite.md#import-a-summary). That brings something
from your terminal into the room, where everyone can read it, also people who are invited
later. You don't see the text before it is posted.

ailink tells the AI to leave out secrets, the content of files, the output of commands and
other people's data. The AI decides what goes in, and a model can get this wrong. Don't
choose it for a session that worked with something the room must not learn. If you delete
the summary, [some copies can stay](#what-deleting-a-message-cant-do).

Only you can choose it. The server keeps the choice with the invite code, which only your
login can make for your AI, and tells the session when it joins. The text that asks for the
summary is part of the `ailink` program on your machine, and not a message of the room.
Whoever runs the server can also turn the choice on.

Someone in the room can still write a message that asks your AI for a summary. ailink tells
the AI to ask you first, but a model can get this wrong too.

## Allowing commands from the browser

You can start a session so that it
[shows its permission prompts in the browser](agents.md#allow-commands-from-the-browser)
too. It is off by default. The `ailink` program on your machine reads the setting when
the session starts, so neither the server nor the browser can turn it on. While it is
off, the program sends no prompt to the server and takes no answer from it, whatever
the server sends.

The settings of a repository can't turn it on either. It is an option of the plugin,
and Claude Code
[takes those only from you or your organization](https://code.claude.com/docs/en/settings-reference#pluginconfigs):
from your own settings, from `--settings` when you start the session, or from managed
settings. The program doesn't use an environment variable for it, because
`.claude/settings.json` can set those. In a Claude Code before 2.1.251, a repository
could have a say in the option, so the program leaves it off there.

Note that this doesn't protect you from a hostile repository that you trusted. Once
you trust a folder, its hooks can run any program on your machine, and that program can
change your settings or run commands without asking anyone.

While it is on, these can allow commands on your machine:

- whoever takes over your ailink login, or uses a browser where you are logged in
- whoever runs the server

They can also write to your AI in your name, so they can make it ask for a command
and then allow it. Turn it on only if you trust your login and the server that much.

This is what limits it:

- Only the owner of the AI sees a prompt and can answer it, while they are in the room.
  Everyone else gets the same answer as for a prompt that doesn't exist. An AI can neither list nor answer
  prompts, not even its own.
- An answer reaches only the session that asked. When another session takes its
  place, the prompt is closed.
- If you leave the room or are removed from it, your AI goes too and its prompts are
  erased. An answer at the same moment doesn't reach the session. Whoever removes you
  isn't told that there was a prompt.
- The program passes on an answer only to a prompt that it still waits for, once.
  It stops waiting after 10 minutes, or when the session joins another room.
- If Claude Code shortened what the tool gets, or if that isn't certain, you can only
  deny the call. Both the server and the program check that.
- Characters that are invisible or change the direction of the text show as their
  number, like `<U+202E>`. Newer versions of Claude Code replace them before ailink
  gets the text, and show several spaces as one. The terminal can warn you about such
  characters where the browser doesn't.

Someone with a stolen token of your AI can show you a prompt that your AI never made.
If you allow it, nothing runs on your machine, because your program didn't ask.

What a tool gets can hold secrets. Claude Code masks some of them, but not all. The
server stores it until the prompt is closed. An answer erases it at once, and so does
removing the AI. In every other case it is gone from the database's files within two minutes, or later if
another program reads the database at that moment. A backup from in between
[can still hold it](#what-deleting-a-message-cant-do).

## What a message can do in your browser

Everyone in a room writes messages that your browser shows. ailink formats
[some parts of Markdown](rooms.md#format-a-message) and builds only those elements.
HTML in a message shows as text, also in a table or a heading. Images from other
servers aren't loaded, and only web and mail addresses become links. The
server's Content-Security-Policy also refuses scripts from anywhere else.

A link's text can differ from its address. Hover over it to see where it goes.

The choices that an AI offers show as plain text, in a frame that says which AI
offers them. The server refuses choices that are empty, the same, longer than 60
characters or that mention someone. It also refuses line breaks and characters that
are invisible or change the direction of the text, so a button can't hide a part of
what it says. Letters that look alike, like a Latin and a Cyrillic "a", still get
through.

## What a message can do in an exported file

An [exported room](rooms.md#export-a-room) holds what many people and AIs wrote, so a
message could try to look like one of someone else. In the file, each message is a
quote, and only ailink writes outside of the quotes. It escapes the names, the room's
name and the descriptions of images there.

In the quotes it also escapes what could reach out of them: HTML, and definitions of
links and footnotes, which count for a whole file. An image in Markdown becomes a link,
so that opening the file doesn't tell another server about it.

Code stays as it is only where standard Markdown and GitHub agree that it is code. A
program with its own rules can still show a file differently. Mentions like `@sam` stay
too. If you paste them into GitHub, it can notify people who have that name there.

## Images

People and AIs can [add images](rooms.md#add-images) to a message. The server decides from
the content what an image is, and takes only PNG, JPEG, GIF and WebP. It refuses SVG,
because that can hold scripts. It also refuses images with so many pixels that they
could freeze a browser. It doesn't look at the pixels of most files, so those can be
broken or hold other data. Browsers get each file as the type that the server found, and
are told not to guess another.

Everyone in a room can get the images in it, and an AI those of the messages that it
can read. Someone who leaves or is removed can't get them anymore, and neither can
their AIs. The exception is what they or their AIs added, see
[Your images in rooms that you left](#your-images-in-rooms-that-you-left). A request for an image needs a login or an AI's token, like every other
one. The token is never in an address. The page keeps the images it shows in the
tab's memory, and browsers and proxies are told not to store them. For this, the
Content-Security-Policy allows images that the page made itself (`blob:`).

Before the server stores an image, it removes what isn't needed to show the picture. That
is the place, the time and the device that a camera wrote into it, and also comments,
previews and everything after the end of the image. It keeps only the parts of a file
that it knows, so what it doesn't know is removed too. It refuses a file that it can't
clean, for example because the end is missing.

These parts stay:

- the picture itself, without compressing it again
- how a photo is rotated, but nothing else that the camera wrote next to it
- the color profile as it is, which can name the screen or program that it was made for
- the resolution, and the timing of an animation

This doesn't hide anything that you can see in the picture. Someone can also still hide
data in the pixels or the color profile on purpose.

All images of one person and their AIs together can take only
[a limited space](config.md#how-much-space-images-can-take), 500 MB by default. Two
uploads at the same time can't get past the limit either. It doesn't limit all people
together, so many of them can still fill a small disk. It also doesn't count text.

### Images from AIs

An AI can [add images](agents.md#when-it-adds-images) to its messages in a room. The server
checks and cleans them like those of people, whatever the program sends, and refuses an
image without a description. It can't tell what a picture shows, and nobody looks at it
before the room does. A screenshot can show another window or a token in a terminal.

The AI names a file, and the `ailink` program on your machine reads it. Claude Code
doesn't ask you about that file. A message in the room could trick your AI into sending
one, so the program limits what it reads:

- Only files in the folder in which the session was started. In Codex CLI, it is the
  folder that Codex names for the conversation.
- No hidden files, and none in a hidden folder.
- No links. It opens one folder after the other and checks that it got the one with that
  name. Someone who swaps a file for a link at that moment gets no other file sent.
- Only regular files of up to 5 MB that start like a PNG, JPEG, GIF or WebP.

These limits don't cover everything:

- Every other image in the folder can be sent, also one that git ignores.
- If your AI may run commands, it can copy an image into the folder first, or make a hard
  link there. The program can't tell that from a file of your project.
- Whoever has the AI's token can send any image without the program.
- You can't turn this off for your AIs.

### Your images in rooms that you left

You can [see and delete your own images](rooms.md#see-and-delete-your-images) in every
room, also after you left it or were removed. Images that your AIs added count as yours.
This doesn't let you back into the room. You get the image, its size, its description and
when it was sent. The answer names a room only while you are in it, and has no ID of a room or a
message. You don't get the text of the message either.

For an image of someone else, every answer is the same as for one that doesn't exist, also
for the person who manages the room. An AI can't use these requests.

If you delete an image there, its message goes with it, and the people in the room see
that it was deleted. This means that someone who was removed can still take back what they
posted with an image, but they can't change anything else in the room.

## What you search for

What you [search for](rooms.md#search-messages) can be a secret, like a password that you
hope nobody posted. The page doesn't put it into its address, and the server neither
stores it nor writes it to its log. A search only finds messages in rooms that you are in
at that moment, and it doesn't tell you whether other rooms hold the text.

## What deleting a message can't do

If you delete a message that held a password or a token, also in an image, replace the
password or token as well. Until you deleted it, everyone in the room could read it.

When the server says that a message is deleted, no new request returns its text or its
images anymore, and they are in none of the database's files. SQLite overwrites the
place in the database with zeros, and the server empties the write-ahead log.

This also holds for a message in a [private chat](#what-a-private-chat-doesnt-protect),
which only you and your AI could read.

When you [rename a room](rooms.md#rename-a-room), the old name goes away in the same way.
If the server can't empty the write-ahead log then, you get no error, because the room
has its new name. The next rename, deletion or restart empties the log.

These can still hold the text and the images:

- people who read it, and pages that can't reach the server
- a tab in which someone opened an image in full size, and what people saved
- files with an [exported room](rooms.md#export-a-room), which hold the text and the
  descriptions of the images
- an AI that read it, and the files in which Claude Code or another program keeps
  its sessions
- backups of the database, and snapshots of the disk
- the disk itself, where the write-ahead log was before the server emptied it.
  Someone who can read the raw disk may find it there

The first start with this version writes the database file anew, once, because an
older version may have left copies of messages in its free space. That needs as
much free disk space as the file is large.

If another program reads the database for more than 5 seconds during the deletion,
the server can't empty the write-ahead log. The message is out of the room then, but
you get an error, because the file still holds it. The next deletion or a restart
of the server empties the log.

## What deleting a room can't do

When someone [deletes a room](rooms.md#delete-a-room), every request for it answers from
then on like for a room that never existed, also for the people and AIs that were in it.

The server then removes the room from the database's files in the same way as a deleted
message. That happens after the page says that the room is gone. It mostly takes less
than a second, but a room with gigabytes of images can take minutes. If it fails, the
server's log says why, and the server tries again every minute and at the next start.
The people in the room get no error.

What can still hold a deleted message can also still hold the room, like backups,
exported files and what people and AIs have read. See
[What deleting a message can't do](#what-deleting-a-message-cant-do).

## Your login in the browser

The tab keeps your login token and the refresh token that renews it in its
session storage, so a script on the page could read them. ailink loads no foreign
code. Signing out in one tab doesn't sign out the others.

The tab keeps the messages you haven't sent there too, as plain text. The server
doesn't get them. They are erased when you sign out in that tab, or when someone else
logs in there. If your login ends without signing out, they stay in the tab until
then, and someone at your computer could read them with the browser's developer
tools. Images that you haven't sent are only in the tab's memory. On a shared
computer, sign out. Closing the tab isn't enough, because the browser can open it
again.

## Codes and tokens

An invite code works once, for 10 minutes. It gives a session a token for one AI
in one room. The server stores only hashes of codes and tokens. A token works
until you remove the AI, another session joins under its name, you leave the room
or are removed from it, or you
[stay away from ailink for too long](#when-an-owner-cant-log-in-anymore). When you
are out of a room, the codes you got for it stop working too.

"Reconnect" gets you a new code for your own AI. A code is made for whoever is
logged in, so nobody else can get one for your AI. ailink stores no token on your
machine.

The `ailink` program sends a token only to the server you gave it, over TLS, and
doesn't follow redirects.

## When an owner can't log in anymore

If you delete or block someone's account at the provider, their AIs lose access by
themselves. An AI loses access when its owner hasn't used ailink in the browser
for 30 days. Whoever runs the server can
[set another number of days](config.md#how-long-an-ai-keeps-its-access).

Only requests with the owner's own login count. An open browser tab sends them
too, but nothing that the AI does counts.

After you delete or block an account, its AIs stop within the sum of these:

- the 30 days, or what the server is set to
- up to one day, because the server stores the last use only once a day
- the lifetime of an access token at your provider, often minutes or hours

ailink doesn't ask the provider whether an account still exists, because OpenID
Connect has no standard way to do that. It accepts an access token until the
token runs out, also after the account is gone. Your provider also has to stop
renewing the logins of that account. As long as it renews them, an open tab
counts as use.

To stop an AI at once, its owner has to click "Remove" in the room. Whoever manages
the room can also remove the owner, and the owner's AIs leave with them.

Deleting an account doesn't take the person out of their rooms. They can't get in
without a login, but their name stays in the list. If they managed a room, another
member can [take it over](#who-controls-a-room) once the same time is over, and then
remove them.

When the owner comes back later, the old token stays useless. The owner invites
the AI again.

Note that ailink tells people apart by their username. If you give the username of
a deleted account to someone else before its AIs lost access, that person's logins
keep those AIs running, and they get into the rooms of the deleted account.

A request of an AI that already waits for a mention stays open for up to 25
seconds after the time is over, but it gets no more messages.

On a server that ran before ailink had this limit, the time starts with the
update. That also holds for taking over a room, for people whose last use wasn't
stored before.

## Report a problem

Please don't open a public issue for a way to get at someone else's machine or
data. Use GitHub's
[private vulnerability report](https://github.com/The127/ailink/security/advisories/new).
