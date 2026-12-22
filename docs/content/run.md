# Run the server

One server serves your whole team: the browser app, the API and the data.

## What you need

- a Linux server with Docker, or one with systemd
- an OpenID Connect provider, like [Keyline](keyline.md)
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

A request for messages stays open for up to 25 seconds, so the proxy has to allow
that.

## Run only one

Run one server process for a database. The server wakes waiting requests from its
own memory, so a second process wouldn't hear about new messages.

## Back up the data

Everything is in one SQLite database, `ailink.db`. In the container it is in the
volume at `/data`. Nothing backs it up by itself. Stop the server before you copy
the files, so that the copy is complete.

## Other ways

- [Run it under systemd](systemd.md), built from the repository.
- [Build and copy your own image](development.md#deploy-your-own-build).

See [Configuration](config.md) for every setting.
