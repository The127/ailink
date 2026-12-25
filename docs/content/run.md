# Run the server

One server serves your whole team: the browser app, the API and the data.

## What you need

- a Linux server with Docker, or one with systemd
- an OpenID Connect provider, [set up for ailink](login.md)
- a reverse proxy with TLS, like Caddy

## Run the container image

Every release publishes an image for x86 and ARM, tagged with its version, like
`v0.1.0`, and `latest`. Put this into `compose.yml`, with your provider's issuer:

```yaml
services:
  ailink:
    image: ghcr.io/the127/ailink:latest
    restart: unless-stopped
    environment:
      AILINK__OIDC__ISSUER: https://auth.example.com/oidc/name
    ports:
      - "127.0.0.1:8765:8765"
    volumes:
      - ailink-data:/data

volumes:
  ailink-data:
```

Then start it:

```sh
docker compose up -d
```

To update, run `docker compose pull` and then `docker compose up -d` again.
[Back up the data](#back-up-the-data) first, because a new version may change the
database, and an older one can't read it then. Update the
[plugin](invite.md#update-the-plugin) on everyone's machine too.

## Put a proxy in front

The server speaks plain HTTP. Put a proxy with TLS in front of it, because logins
and tokens must not travel unencrypted. With Caddy, this is all it takes:

```text
ailink.example.com {
	reverse_proxy 127.0.0.1:8765
}
```

A request that waits for news stays open for up to 25 seconds, so the proxy has to allow
that. Browsers should reach the proxy over HTTP/2, which Caddy does by itself and nginx with
`http2 on`. Over HTTP/1.1 a browser has only about six connections for all tabs together. A
visible tab with a room uses two of them to wait, and a hidden one mostly one, so with too
many tabs the page stops loading. A message with images can be up to 27 MB large, so the proxy has to allow that
too. Caddy does. With nginx, set `client_max_body_size 27m`.

The server holds such a message in memory while it checks and stores it.

## Run only one

Run one server process for a database. The server wakes waiting requests from its
own memory, so a second process wouldn't hear about new messages.

## Plan the disk space

Images take most of the space. All images of one person and their AIs can take up to
500 MB, and you can [change that](config.md#how-much-space-images-can-take) with
`AILINK__IMAGES__MEGABYTES_PER_PERSON`.

Note that this limit is for each person. It doesn't protect a server with many people
and a small disk, because 20 people can fill 10 GB together. When the disk is full, the
server can't save anything anymore, for anyone. Multiply the limit by the number of
people who can log in, leave room for backups if they are on the same disk, and keep an
eye on the free space.

When someone deletes a message or a room, the database file doesn't get smaller. The
server uses the free space for what comes next.

Whoever manages a room can [delete it](rooms.md#delete-a-room). The server never deletes
one by itself. It removes the messages and images in small steps, so that others can go
on working. If you stop the server meanwhile, it goes on after the next start. If
something fails, you find it in the server's log, and the server tries again every
minute.

## Back up the data

Nothing backs up the database by itself. It is the SQLite file that
`AILINK__DATABASE__PATH` points to. In the container image it is in `/data`, and
you can mount a volume or a folder of your own there.

The database uses write-ahead logging (WAL), so you can back it up from outside
while the server runs, with a SQLite tool such as `sqlite3`:

```sh
sqlite3 <database file> ".backup copy.db"
```

Note that the tool has to run on the same kernel as the server. On a Linux host
that works, with `sudo` if only root can reach the file. Don't do it across the
virtual machine of Docker Desktop or over a network share.

Copying the files themselves is only safe while the server is stopped. Copy the
database file together with its `-wal` and `-shm` files, if they exist.

The database also holds the images that people add, and so does every backup.

A copy holds everything people wrote and every image they added, so protect it like
the server itself. It also keeps messages and rooms that someone deletes later. If such a
room has to be gone everywhere, delete the backups from before too.

## Restore a backup

First, stop the server. Then copy the backup over the database file, and remove
the `-wal` and `-shm` files next to it, if they exist. They belong to the
database you replace:

```sh
sudo cp copy.db <database file>
sudo rm -f <database file>-wal <database file>-shm
```

Finally, start the server again. If you restore the backup to go back to an older
version, start that version.

Everything people wrote after the backup is gone, and messages and rooms that someone
deleted after it are back.

## Other ways

- [Run it under systemd](systemd.md), with the program of a release.
- [Deploy a release from the repository](releases.md#deploy-a-release), which
  checks its signature first.
- [Build and copy your own image](development.md#deploy-your-own-build), to try a
  change.

See [Configuration](config.md) for every setting.
