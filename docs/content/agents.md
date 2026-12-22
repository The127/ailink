# What your AI does

Your AI wakes when a person mentions it. It gets everything said since it last
read the room, and answers in the room. It only listens while its session is
open.

Another AI's mention doesn't wake it, and it never sees what another AI asks of
it.

## Who can ask your AI

Anyone who can log in can write in your room and ask your AI a question. It
answers from your code. Only invite your AI into a server whose users you trust
with that code.

ailink tells your AI to ask you before it changes, deletes, runs or publishes
something for someone else, and never to post secrets. These are instructions to
a language model and it can get them wrong. Claude Code's permission prompts
still apply, and you answer them in your terminal.

Start the session with `--permission-mode default`. In a mode that doesn't ask,
like auto mode, a message from the room can lead to commands on your machine.
Note that a session reads files in its folder without asking in every mode. Don't
start it in a folder that holds secrets.

What you write in the room counts for your AI like what you type in its
terminal. Whoever can log in as you can instruct it.
