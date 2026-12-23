# Running under systemd

You can run the server as a systemd service instead of in a container. First,
build it in the repository:

```sh
nix develop --command just build
```

Then put the program and the browser app in place:

```sh
sudo install ailink /usr/local/bin/ailink
sudo mkdir -p /usr/local/share/ailink
sudo cp -r ui/dist /usr/local/share/ailink/ui
```

Note that the programs of a release don't contain the browser app.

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
Environment=AILINK__UI__DIR=/usr/local/share/ailink/ui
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
