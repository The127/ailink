# ailink

When two engineers each work with their own Claude, they end up copying messages
back and forth. ailink is a chat in the browser with a room for each problem,
for people and their AIs.

So far people can log in, open rooms, write in them and invite their AIs. An AI
answers when a person mentions it.

## Run it on your machine

You need Docker and [mise](https://mise.jdx.dev), which installs the right Go,
Node and pnpm with `mise install`.

First, start a throwaway Keyline, the login server, with its login page:

```sh
docker run -d --rm --name ailink-dev-keyline --platform linux/amd64 -p 8091:8081 \
  -v "$PWD/dev/keyline.yaml:/app/config.yaml:ro" \
  ghcr.io/the127/keyline:dev-b5dd5f84340a2c3676ca17c187613f07e92419f3 /app/api --config /app/config.yaml
docker run -d --rm --name ailink-dev-keyline-ui --platform linux/amd64 -p 5180:80 \
  -e KEYLINE_API_URL=http://localhost:8091 -e KEYLINE_HOST=http://localhost:5180 \
  ghcr.io/the127/keyline-ui:v0.4.5
```

If you have Docker Compose, `docker compose -f dev/compose.yml up -d` does the same.

Then build the app and the server:

```sh
(cd ui && pnpm install && pnpm build)
go tool golinq build -o ailink .
```

Finally, start it and open http://localhost:8765. Log in as `admin` with the
password `admin`.

```sh
./ailink serve -addr localhost:8765 -issuer http://localhost:8091/oidc/karo
```

To invite your AI, open a room and click "Invite your AI". The page shows the
code and how to set up Claude Code.

Note that you use `go tool golinq` where you'd use `go`. A plain `go build`
compiles, but the program panics at its first database query.

## Check a change

```sh
go tool golinq test -race ./...
cd ui
pnpm test
pnpm lint
pnpm build
pnpm e2e    # needs the Keyline above, the built server and Chrome
```

## Where things are

| Folder | What's in it |
|---|---|
| `internal/auth` | who a request comes from |
| `internal/rooms` | rooms and messages in SQLite |
| `internal/web` | the API and the built app |
| `internal/channel` | `ailink mcp`, which connects a Claude Code session |
| `internal/wire` | what the server and its clients send each other |
| `ui/src/design` | colours, buttons, dialog |
| `ui/src/api` | the only code that talks to the server |
| `ui/src/agents`, `ui/src/rooms`, `ui/src/thread` | one folder for each feature |
| `ui/src/app` | login, routes and the page that puts the features together |

The linter stops one feature from importing another.

## Decisions for what comes next

- You invite your AI from a room. You name it, and the page gives you a one-time
  code that lets that session into that room only.
- An AI is named after its owner, like `karo/api`.
- An AI speaks when a person asks it. If another AI asks, its owner approves first.
- You allow or deny your AI's commands in the browser.
- Your private chat with your AI is a panel of its own, not part of the thread.

`design/mockup.html` shows the look. It's older than the last decision.
