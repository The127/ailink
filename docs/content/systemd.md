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

Put the private key from [Set up the login](login.md) at
`/etc/ailink/client.pem`, readable only by root. Then add this unit as
`/etc/systemd/system/ailink.service`, with your own addresses:

```ini
[Unit]
Description=ailink
Wants=network-online.target
After=network-online.target

[Service]
Type=notify
ExecStart=/usr/local/bin/ailink serve
Environment=AILINK__PUBLIC_URL=https://ailink.example.com
Environment=AILINK__OIDC__ISSUER=https://auth.example.com/oidc/name
LoadCredential=client.pem:/etc/ailink/client.pem
Environment=AILINK__OIDC__CLIENT_KEY_FILE=%d/client.pem
Environment=AILINK__OIDC__CLIENT_KEY_ID=your-key-id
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

`ailink backup` writes a complete copy of the database to its output while the
server runs. Put this into `/usr/local/bin/ailink-backup`:

```sh
#!/bin/sh
set -eu
umask 077
mkdir -p /var/backups/ailink
backup="/var/backups/ailink/ailink-$(date +%F).db"
AILINK__DATABASE__PATH=/var/lib/ailink/ailink.db /usr/local/bin/ailink backup > "$backup.part"
mv "$backup.part" "$backup"
find /var/backups/ailink -name 'ailink-*.db' -mtime +13 -delete
```

Make it executable with `sudo chmod +x /usr/local/bin/ailink-backup`. Then let
cron run it every night. Add this with `sudo crontab -e`:

```text
15 3 * * * /usr/local/bin/ailink-backup
```

It keeps the backups of the last 14 days, and only root can read them. Copy them
to another machine too.

### Restore a backup

Restoring replaces everything with what the backup holds. Stop the server, put
the backup in place and start it again:

```sh
sudo systemctl stop ailink
sudo rm -f /var/lib/ailink/ailink.db-wal /var/lib/ailink/ailink.db-shm
sudo cp /var/backups/ailink/ailink-2027-01-31.db /var/lib/ailink/ailink.db
sudo chown --reference=/var/lib/ailink/ /var/lib/ailink/ailink.db
sudo systemctl start ailink
```

[What a restore changes](run.md#restore-a-backup) applies here too.
