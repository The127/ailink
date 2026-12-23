# Configuration

The server reads its settings from environment variables. An empty variable
counts as unset. The server doesn't start if a setting is wrong or unknown, and
it names every mistake.

| Variable | Default | What it is |
|---|---|---|
| `AILINK__OIDC__ISSUER` | none, you must set it | Where people log in |
| `AILINK__OIDC__CLIENT_ID` | `ailink-web` | The app's ID there |
| `AILINK__OIDC__AUDIENCE` | the client ID | What access tokens must be issued for |
| `AILINK__OIDC__USERNAME_CLAIM` | `preferred_username` | The claim with the username |
| `AILINK__OIDC__SCOPES` | `openid profile email offline_access` | What the browser asks for |
| `AILINK__LISTEN_ADDRESS` | `127.0.0.1:8765` | Where the server listens |
| `AILINK__DATABASE__PATH` | `ailink.db` | The SQLite file |
| `AILINK__UI__DIR` | `ui/dist` | The built browser app |

Start the server with `ailink serve`. It creates the database and updates its
schema by itself. [`ailink backup`](run.md#back-up-the-data) copies the database,
and reads only `AILINK__DATABASE__PATH`.

[Run the server](run.md) shows how to set them for the container image, and
[Running under systemd](systemd.md) for a service.

## The plugin

The plugin has one setting, `server`, the address of your ailink server. You set
it when you [install the plugin](invite.md#install-the-plugin). Claude Code's
`/plugin` menu changes it later.
