# Running under systemd

You can run the server as a systemd service instead of in a container. The
program of a release has everything in it, including the browser app.

First, download `ailink_linux_amd64`, or `ailink_linux_arm64` for ARM, from the
[latest release](https://github.com/The127/ailink/releases/latest) and
[check it](releases.md#check-a-release). Note that the programs of version 0.1.0
don't contain the browser app, so take a newer one.

Then install it:

```sh
sudo install -m 755 ailink_linux_amd64 /usr/local/bin/ailink
```

If you want to run your own changes, build the program in the repository with
`nix develop --command just build` and install `ailink` instead.

Add this unit as `/etc/systemd/system/ailink.service`, with your OpenID Connect
issuer:

```ini
[Unit]
Description=ailink
Wants=network-online.target
After=network-online.target

[Service]
Type=notify
ExecStart=/usr/local/bin/ailink serve
Environment=AILINK__OIDC__ISSUER=https://auth.example.com/oidc/name
Environment=AILINK__DATABASE__PATH=/var/lib/ailink/ailink.db
DynamicUser=yes
StateDirectory=ailink
Restart=on-failure

[Install]
WantedBy=multi-user.target
```

Finally, start it:

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now ailink
```

With `Type=notify`, systemd counts ailink as started once it accepts
connections, not as soon as the process runs. `systemctl start` waits until then,
and units ordered after ailink don't start too early. Outside systemd, ailink
starts and stops as usual.

ailink listens on `127.0.0.1:8765`, so point your reverse proxy there. See
[Configuration](config.md) for the other settings.

## Back up the data

The database is the file that `AILINK__DATABASE__PATH` points to in your unit.
[Back up the data](run.md#back-up-the-data) says how to copy it safely.
