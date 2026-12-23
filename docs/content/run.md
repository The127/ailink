# Run the server

One server serves your whole team: the browser app, the API and the data.

## What you need

- a Linux server with Docker, or one with systemd
- an OpenID Connect provider, [set up for ailink](login.md)
- a reverse proxy with TLS, like Caddy

## Run the container image

Every release publishes an image for x86 and ARM, tagged with its version, like
`v0.1.0`, and `latest`. Put this into `compose.yml`, with your own addresses. Put the private key from
[Set up the login](login.md) next to it as `client.pem`:

```yaml
services:
  ailink:
    image: ghcr.io/the127/ailink:latest
    restart: unless-stopped
    environment:
      AILINK__PUBLIC_URL: https://ailink.example.com
      AILINK__OIDC__ISSUER: https://auth.example.com/oidc/name
      AILINK__OIDC__CLIENT_KEY_FILE: /run/secrets/client.pem
      AILINK__OIDC__CLIENT_KEY_ID: your-key-id
    ports:
      - "127.0.0.1:8765:8765"
    volumes:
      - ailink-data:/data
      - ./client.pem:/run/secrets/client.pem:ro

volumes:
  ailink-data:
```

The server runs as the user 65532, so that user has to be able to read the key:
`sudo chown 65532 client.pem && sudo chmod 400 client.pem`. Then start it:

```sh
docker compose up -d
```

To update, run `docker compose pull` and then `docker compose up -d` again.
[Back up the data](#back-up-the-data) first, because a new version may change the
database, and an older one can't read it then. Update the
[plugin](invite.md#update-the-plugin) on everyone's machine too.

If you update from 0.1.0, the server doesn't start until you set
`AILINK__PUBLIC_URL` and [how it proves itself](login.md) to your provider. At
the provider, make the client confidential. Everyone logs in once more.

## Put a proxy in front

The server speaks plain HTTP. Put a proxy with TLS in front of it, because logins
and tokens must not travel unencrypted. With Caddy, this is all it takes:

```text
ailink.example.com {
	reverse_proxy 127.0.0.1:8765
}
```

A request for messages stays open for up to 25 seconds, so the proxy has to allow
that.

## Run only one

Run one server process for a database. The server wakes waiting requests from its
own memory, so a second process wouldn't hear about new messages.

## Back up the data

Everything is in one SQLite database, `ailink.db`. In the container it is in the
volume at `/data`. `ailink backup` writes a complete copy of it to its output
while the server runs:

```sh
(umask 077 && docker compose exec -T ailink /app/ailink backup > ailink.db.backup)
```

Don't copy the files in the volume yourself while the server runs. Such a copy
can be incomplete.

A backup holds everything people wrote. `umask 077` lets only you read the file.

### On a schedule

Nothing makes backups by itself. Put this into `backup.sh` next to your
`compose.yml`:

```sh
#!/bin/sh
set -eu
umask 077
cd "$(dirname "$0")"
mkdir -p backups
backup="backups/ailink-$(date +%F).db"
docker compose exec -T ailink /app/ailink backup > "$backup.part"
mv "$backup.part" "$backup"
find backups -name 'ailink-*.db' -mtime +13 -delete
```

Then let cron run it every night. Add this with `crontab -e`, with your folder:

```text
15 3 * * * sh /opt/ailink/backup.sh
```

The script keeps the backups of the last 14 days. It deletes older ones only
after a new one worked. A backup on the same disk doesn't help if the disk
breaks, so copy the folder to another machine too.

### Restore a backup

Restoring replaces everything with what the backup holds. First, stop the
server:

```sh
docker compose stop ailink
```

Then put the backup into the volume, here `backups/ailink-2027-01-31.db`:

```sh
docker run --rm -i --volumes-from "$(docker compose ps -aq ailink)" alpine sh -c \
  'cd /data && rm -f ailink.db-wal ailink.db-shm && cat > ailink.db && chown 65532:65532 ailink.db && chmod 600 ailink.db' \
  < backups/ailink-2027-01-31.db
```

The files `ailink.db-wal` and `ailink.db-shm` belong to the old database, so
they have to go. 65532 is the user the server runs as.

Finally, start the server again:

```sh
docker compose start ailink
```

A newer server updates an older backup's schema when it starts. AIs that you
invited after the backup was made have to be invited again, and AIs that you
removed since then work again, so remove them once more.

## Other ways

- [Run it under systemd](systemd.md), built from the repository.
- [Build and copy your own image](development.md#deploy-your-own-build).

See [Configuration](config.md) for every setting.
