# Configuration

The server reads its settings from environment variables. An empty variable
counts as unset. The server doesn't start if a setting is wrong or unknown, and
it names every mistake.

| Variable | Default | What it is |
|---|---|---|
| `AILINK__OIDC__ISSUER` | none, you must set it | Where people log in |
| `AILINK__OIDC__CLIENT_ID` | `ailink-web` | The app's ID there |
| `AILINK__LISTEN_ADDRESS` | `127.0.0.1:8765` | Where the server listens |
| `AILINK__DATABASE__PATH` | `ailink.db` | The SQLite file |
| `AILINK__UI__DIR` | `ui/dist` | The built browser app |

Start the server with `ailink serve`. It creates the database and updates its
schema by itself.

The server speaks plain HTTP. Put a proxy with TLS in front of it, like Caddy,
because logins and tokens must not travel unencrypted. A request for messages
stays open for up to 25 seconds, so the proxy has to allow that.
