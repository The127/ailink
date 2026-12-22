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

## The container image

Every release publishes an image for x86 and ARM servers, tagged with its
version and `latest`:

```sh
docker pull ghcr.io/the127/ailink:latest
```

## Checking a release

The release workflow signs every release with
[cosign](https://docs.sigstore.dev/cosign/system_config/installation/), under its
own identity. To check that an image is from that workflow, run:

```sh
cosign verify ghcr.io/the127/ailink:latest \
  --certificate-identity https://github.com/The127/ailink/.github/workflows/release.yaml@refs/heads/main \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

For a program you downloaded, get `SHA256SUMS` and
`SHA256SUMS.sigstore.json` from the same release. First, check the signature of
the checksums:

```sh
cosign verify-blob SHA256SUMS \
  --bundle SHA256SUMS.sigstore.json \
  --certificate-identity https://github.com/The127/ailink/.github/workflows/release.yaml@refs/heads/main \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

Then check the program against them:

```sh
sha256sum --ignore-missing -c SHA256SUMS
```

The plugin does the same for its download. If `cosign` isn't installed, or the
signature doesn't verify, it still runs `ailink`, and your session warns you.

## Deploying

The repository has a `Dockerfile` and a Compose file for a server with Docker and
a reverse proxy. First, create `/opt/ailink/.env` on the server:

```sh
AILINK_OIDC_ISSUER=https://auth.example.com/oidc/name
AILINK_PROXY_NETWORK=the-network-of-your-proxy
```

Then run this on your machine, in the repository:

```sh
AILINK_DEPLOY_HOST=user@server just deploy
```

It builds the image, copies it to the server and starts it. Run it again to
update. Finally, point your proxy at `ailink:8765`.

The data is in the Docker volume `ailink-data`. Note that nothing backs it up.
