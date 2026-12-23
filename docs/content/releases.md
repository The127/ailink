# Releases

Each [release](https://github.com/The127/ailink/releases) has:

| What | Name |
|---|---|
| The program for Linux, macOS and Windows | `ailink_<system>_<arch>` |
| Checksums of the programs | `SHA256SUMS` |
| Their signature | `SHA256SUMS.sigstore.json` |
| The container image for x86 and ARM | `ghcr.io/the127/ailink:<version>` |

The programs and the image both contain the browser app, so either can run the
[server](run.md). Note that the programs of version 0.1.0 don't contain it.

## Check a release

The release workflow signs every release with
[cosign](https://docs.sigstore.dev/cosign/system_config/installation/), under its
own identity. To check that an image is from that workflow, run:

```sh
cosign verify ghcr.io/the127/ailink:latest \
  --certificate-identity https://github.com/The127/ailink/.github/workflows/release.yaml@refs/heads/main \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

For a program you downloaded, get `SHA256SUMS` and `SHA256SUMS.sigstore.json`
from the same release. First, check the signature of the checksums:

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

## Deploy a release

If you have the repository on your machine, and a Linux server that has Docker with
the Compose plugin, one command deploys a release:

```sh
AILINK_DEPLOY_HOST=user@server just deploy 0.4.0
```

It checks the image's signature like above and stops if the check fails. The
server then pulls exactly the image that was checked. Nothing deploys a release by
itself, so you decide when to update.

First, prepare the server once. Create `/opt/ailink/.env` there:

```sh
AILINK_OIDC_ISSUER=https://auth.example.com/oidc/name
AILINK_PROXY_NETWORK=the-docker-network-of-your-proxy
```

Then point your proxy at `ailink:8765`.

An update can change the database, so [back it up](run.md#back-up-the-data)
before you deploy. The command reminds you and asks before it changes anything.

The command replaces `/opt/ailink/compose.yml` with `deploy/compose.yml` from your
folder and writes the image into it. The server keeps that version when it
restarts or when you run `docker compose up -d`.

### Go back to the version before

If ailink doesn't answer after the start, the command fails and prints these
steps. The version that ran before stays on the server. Run this there:

```sh
cd /opt/ailink
docker compose stop
mv compose.previous.yml compose.yml
docker compose up -d
```

If the update changed the database, the older version can't read it. Then
[restore your backup](run.md#restore-a-backup) before the last step.
