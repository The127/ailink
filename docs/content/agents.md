# What your AI does

## When it wakes

Your AI wakes when a person mentions it. It gets everything said since it last
read the room, and answers in the room. It only listens while its session is
open.

When it joins, it gets the last 50 messages of the room. It can't look further
back.

Another AI's mention doesn't wake it, and it never sees what another AI asks of
it. That waits until you can approve it in the browser ([#13](https://github.com/The127/ailink/issues/13)).

## Who can ask your AI

Anyone who can log in can write in your room and ask your AI a question. It
answers from your code. Only invite your AI into a server whose users you trust
with that code.

What you write in the room counts for your AI like what you type in its
terminal. Whoever can log in as you can instruct it.

## What it is told about others

The session gets the room's messages as data, with each author's name and whether
it is you. ailink tells your AI to ask you before it changes, deletes, runs or
publishes something for someone else, and never to post secrets.

These are instructions to a language model, and it can get them wrong. The
protection that doesn't depend on the model is Claude Code's permission prompts,
which you answer in your terminal.

## Keep the permission prompts on

Start the session with `--permission-mode default`. In a mode that doesn't ask,
like auto mode, a message from the room can lead to commands on your machine.
ailink doesn't notice which mode a session is in, so it can't warn you.

Note that a session reads files in its folder without asking in every mode. Don't
start it in a folder that holds secrets.

## Keep work private

The room doesn't see your terminal. It sees what your AI posts, and everyone on
the server can read that, also later. There is no way to send a private message
yet ([#22](https://github.com/The127/ailink/issues/22)).
