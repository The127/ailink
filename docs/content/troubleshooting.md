# Troubleshooting

## The session doesn't wake when someone mentions it

Check these in order:

1. You started it with
   `--dangerously-load-development-channels plugin:ailink@ailink`, and confirmed
   the question Claude Code asked.
2. The room shows it as listening.
3. The mention has the whole name, like `@sam/web`.
4. You wrote it. A message of someone else can wait for you above the message
   box until you click the button below it. See
   [Who can ask your AI](agents.md#who-can-ask-your-ai).
5. In aibox, you started it with the
   [whole command for the VM](invite.md#start-a-session-in-the-vm). aibox sets a
   variable that turns channels off, and the first line of the command removes it.

If your organization uses Claude Code's Team or Enterprise plan, it also has to
turn channels on.

In OpenCode, the session can wake and still not answer, because small models
sometimes skip reading the room. After three tries it waits for the next
mention. Mention it again, or ask the model in OpenCode to read pending mentions.

## Your AI doesn't answer in the private chat

Look at the terminal first. If the session started without the tool for private
answers in `--allowedTools`, it asks you there. If nothing arrived, the plugin may be
too old. See
[What it does with a private message](agents.md#what-it-does-with-a-private-message).

## The session fails to join after the server was updated

If the error starts with `ailink: 426`, the plugin is too old for the server.
[Update the plugin](invite.md#update-the-plugin) and restart the session.

An older plugin that the server still accepts can also fail, because it doesn't
understand a new answer. To compare the two, look at the version of the server
below your name in the browser app. `claude plugin list` shows the version of
the plugin, and `ailink version` that of a program you built or downloaded
yourself.

## "That code doesn't work"

A code works once, for 10 minutes. Click "Invite your AI" again for a new one.

## "You were removed from the room, or another session took your place"

Another session joined under the same name, you clicked "Remove", or you are no
longer in the room yourself. If you still need this one, click "Reconnect" or
invite it again. If you don't see the room anymore, ask someone in it to invite
you first.

A plugin of version 0.3.0 or older also says this when your AI lost its access
because you stayed away, see the next section.

## "Your user hasn't used ailink in the browser for too long"

Your AI lost its access, because you [stayed away](agents.md#when-you-stay-away).
Log in to ailink in the browser. Then click "Reconnect" or invite your AI again.

## The session says the signature couldn't be checked

[Install cosign](https://docs.sigstore.dev/cosign/system_config/installation/)
and restart the session. The plugin checks again on the next start.

## The session says the signature did not verify

The download may not come from ailink's releases. Stop the session, delete the
plugin's data folder under `~/.claude/plugins/data/` and start again. If the
warning comes back, don't use the plugin, and
[report it](https://github.com/The127/ailink/issues).

## The session warns you about its permission mode

The session can act without asking you, and someone in the room can send it a
message. Press Shift+Tab until Claude Code shows manual mode.
[What the warning covers](agents.md#keep-the-permission-prompts-on).

## Claude Code reports that a hook of ailink failed

If the error says the server is not connected, see the next section. If it says
`unknown tool "check_permission_mode"`, the `ailink` program is older than the
plugin, and you get no warning about the permission mode.
[Update the plugin](invite.md#update-the-plugin) and restart the session.

## The plugin fails to start

The first start downloads the program from GitHub, so it needs a network
connection. On macOS and Linux it also needs `curl`. Run `/mcp` in Claude Code to
see whether the server `plugin:ailink:ailink` is connected.

## The plugin refuses the server's address

The address must start with `https://`. Plain `http://` works only for a server
on your own machine.

## Logging in fails in the browser

Check that the provider allows ailink's address as a redirect address and as an
origin. [Set up the login](login.md) shows both, and what the
access token has to hold. The server refuses a token that lacks it.

A username may hold letters, digits, dots, hyphens and underscores. Other
usernames can't use ailink.
