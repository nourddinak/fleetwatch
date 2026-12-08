# Fleetwatch server commands

`fleetwatch` runs, checks, fixes, updates and removes the Fleetwatch central server
(`ops-server`) on a Linux VPS with systemd. The installer puts it in
`/usr/local/bin/fleetwatch`, with bash completion.

- Commands marked **sudo: yes** change the system or read the settings file: run them
  with `sudo`. Without it they say so instead of failing halfway.
- Every command that deletes or replaces something asks first, and backs up first.
  Add `--yes` to answer yes in scripts.
- Settings are read from `/etc/ops-server.env`; the data lives in `/var/lib/ops-server`,
  backups in `/var/lib/ops-server/backups`.

This file is generated from the helper itself (`fleetwatch help --markdown`), so it
always lists exactly what `fleetwatch help` lists.

## Contents

- [Help](#help)
  - [`fleetwatch help [COMMAND]`](#fleetwatch-help-command)
- [](#)
  - [`fleetwatch completion`](#fleetwatch-completion)
  - [`fleetwatch status`](#fleetwatch-status)
  - [`fleetwatch status --json`](#fleetwatch-status---json)
- [Info](#info)
  - [`fleetwatch health`](#fleetwatch-health)
- [](#)
  - [`fleetwatch url`](#fleetwatch-url)
  - [`fleetwatch version`](#fleetwatch-version)
  - [`fleetwatch info`](#fleetwatch-info)
  - [`fleetwatch ports`](#fleetwatch-ports)
  - [`fleetwatch disk`](#fleetwatch-disk)
  - [`fleetwatch doctor`](#fleetwatch-doctor)
  - [`fleetwatch start`](#fleetwatch-start)
  - [`fleetwatch stop`](#fleetwatch-stop)
  - [`fleetwatch restart`](#fleetwatch-restart)
  - [`fleetwatch enable`](#fleetwatch-enable)
  - [`fleetwatch disable`](#fleetwatch-disable)
- [Service](#service)
  - [`fleetwatch logs [N]`](#fleetwatch-logs-n)
- [](#)
  - [`fleetwatch logs --since TIME`](#fleetwatch-logs---since-time)
  - [`fleetwatch logs --errors`](#fleetwatch-logs---errors)
  - [`fleetwatch logs --export FILE`](#fleetwatch-logs---export-file)
  - [`fleetwatch config`](#fleetwatch-config)
  - [`fleetwatch config show`](#fleetwatch-config-show)
  - [`fleetwatch config get KEY`](#fleetwatch-config-get-key)
- [Config](#config)
  - [`fleetwatch config set KEY VALUE`](#fleetwatch-config-set-key-value)
- [](#)
  - [`fleetwatch config unset KEY`](#fleetwatch-config-unset-key)
  - [`fleetwatch config check`](#fleetwatch-config-check)
  - [`fleetwatch domain`](#fleetwatch-domain)
- [Domain and network](#domain-and-network)
  - [`fleetwatch domain set NEW`](#fleetwatch-domain-set-new)
- [](#)
  - [`fleetwatch port`](#fleetwatch-port)
  - [`fleetwatch port set N`](#fleetwatch-port-set-n)
  - [`fleetwatch port random`](#fleetwatch-port-random)
  - [`fleetwatch https`](#fleetwatch-https)
  - [`fleetwatch firewall`](#fleetwatch-firewall)
- [Updates](#updates)
  - [`fleetwatch update [vX.Y.Z]`](#fleetwatch-update-vxyz)
- [](#)
  - [`fleetwatch update --check`](#fleetwatch-update---check)
  - [`fleetwatch releases [N]`](#fleetwatch-releases-n)
  - [`fleetwatch changelog [vX.Y.Z]`](#fleetwatch-changelog-vxyz)
  - [`fleetwatch rollback`](#fleetwatch-rollback)
- [Updates](#updates)
  - [`fleetwatch autoupdate on|off`](#fleetwatch-autoupdate-onoff)
- [](#)
  - [`fleetwatch autoupdate status`](#fleetwatch-autoupdate-status)
  - [`fleetwatch backup`](#fleetwatch-backup)
  - [`fleetwatch backups`](#fleetwatch-backups)
  - [`fleetwatch restore FILE`](#fleetwatch-restore-file)
  - [`fleetwatch backup prune [KEEP]`](#fleetwatch-backup-prune-keep)
- [Data](#data)
  - [`fleetwatch backup schedule [TIME|off]`](#fleetwatch-backup-schedule-timeoff)
- [](#)
  - [`fleetwatch export FILE`](#fleetwatch-export-file)
  - [`fleetwatch import FILE`](#fleetwatch-import-file)
  - [`fleetwatch db`](#fleetwatch-db)
  - [`fleetwatch db check`](#fleetwatch-db-check)
  - [`fleetwatch db vacuum`](#fleetwatch-db-vacuum)
  - [`fleetwatch reset`](#fleetwatch-reset)
  - [`fleetwatch setup-code`](#fleetwatch-setup-code)
  - [`fleetwatch create-admin USERNAME`](#fleetwatch-create-admin-username)
  - [`fleetwatch reset-password [USERNAME]`](#fleetwatch-reset-password-username)
  - [`fleetwatch reset-2fa [USERNAME]`](#fleetwatch-reset-2fa-username)
  - [`fleetwatch unlock [USERNAME]`](#fleetwatch-unlock-username)
  - [`fleetwatch users`](#fleetwatch-users)
  - [`fleetwatch sessions`](#fleetwatch-sessions)
  - [`fleetwatch logout-all`](#fleetwatch-logout-all)
  - [`fleetwatch audit [N]`](#fleetwatch-audit-n)
  - [`fleetwatch cleanup`](#fleetwatch-cleanup)
  - [`fleetwatch fix-permissions`](#fleetwatch-fix-permissions)
  - [`fleetwatch repair`](#fleetwatch-repair)
  - [`fleetwatch self-update`](#fleetwatch-self-update)
  - [`fleetwatch support-bundle [FILE]`](#fleetwatch-support-bundle-file)
  - [`fleetwatch exec -- ARGS`](#fleetwatch-exec----args)
  - [`fleetwatch uninstall`](#fleetwatch-uninstall)
- [Maintenance](#maintenance)
  - [`fleetwatch uninstall --purge`](#fleetwatch-uninstall---purge)

## Help

### `fleetwatch help [COMMAND]`

List every command, or show the details of one. Running fleetwatch with no command shows the same list.

- **sudo:** no
- **Options:**
  - `COMMAND`: the command to explain, e.g. `update` or `config set`

```bash
fleetwatch help
```

```bash
fleetwatch help backup
```

## 

### `fleetwatch completion`

Print the bash completion script. The installer puts it in /etc/bash_completion.d/fleetwatch, so commands complete with Tab in new shells.

- **sudo:** no
- **Options:**
  - `fleetwatch completion | sudo tee /etc/bash_completion.d/fleetwatch >/dev/null`: fleetwatch completion | sudo tee /etc/bash_completion.d/fleetwatch >/dev/null

```bash
Help
```

### `fleetwatch status`

Service state, health, URL, version, uptime, port and memory. Exits 0 when the server runs and answers its health check, 1 otherwise.

- **sudo:** no
- **Options:**
  - `fleetwatch status`: fleetwatch status

```bash
Info
```

### `fleetwatch status --json`

The same as status, as JSON for scripts. fleetwatch status --json

- **sudo:** no
- **Options:**
  - `Info`: Info

```bash

```

## Info

### `fleetwatch health`

Only the health check: exit code 0 when healthy, 1 when not. Asks the server's own /api/health on its local port. Quiet with --quiet, for cron jobs and monitors.

- **sudo:** no
- **Options:**
  - `--quiet`: print nothing, only set the exit code

```bash
fleetwatch health || echo "Fleetwatch is down"
```

## 

### `fleetwatch url`

The dashboard's public URL. fleetwatch url

- **sudo:** no
- **Options:**
  - `Info`: Info

```bash

```

### `fleetwatch version`

The installed version, the newest release and this helper's version. fleetwatch version

- **sudo:** no
- **Options:**
  - `Info`: Info

```bash

```

### `fleetwatch info`

Paths, service user, port, domain, settings file, data size and backups. Without sudo it shows what it can read; with sudo it shows everything.

- **sudo:** no
- **Options:**
  - `sudo fleetwatch info`: sudo fleetwatch info

```bash
Info
```

### `fleetwatch ports`

What Fleetwatch and Caddy listen on. Process names show only with sudo.

- **sudo:** no
- **Options:**
  - `sudo fleetwatch ports`: sudo fleetwatch ports

```bash
Info
```

### `fleetwatch disk`

Size of the data, backups and logs, and the free disk space. sudo fleetwatch disk

- **sudo:** yes
- **Options:**
  - `Info`: Info

```bash

```

### `fleetwatch doctor`

Check everything and print ✓ or ✗ with the fix for each problem. Checks the service, health, port, settings file (against the known settings), permissions, disk space, Caddy (validated as the caddy user), DNS, the HTTPS certificate and its days left, the firewall, the one-click update helper, the clock (2FA codes need it), recent backups and newer releases. Exits 1 when any check fails. Run it with sudo to get every check.

- **sudo:** no
- **Options:**
  - `sudo fleetwatch doctor`: sudo fleetwatch doctor

```bash
Info
```

### `fleetwatch start`

Start the server and wait until it answers. sudo fleetwatch start

- **sudo:** yes
- **Options:**
  - `Service`: Service

```bash

```

### `fleetwatch stop`

Stop the server (agents buffer their logs until it is back). sudo fleetwatch stop

- **sudo:** yes
- **Options:**
  - `Service`: Service

```bash

```

### `fleetwatch restart`

Restart the server, wait up to 30 s for its health check and say OK or what to check. sudo fleetwatch restart

- **sudo:** yes
- **Options:**
  - `Service`: Service

```bash

```

### `fleetwatch enable`

Start the server on boot. sudo fleetwatch enable

- **sudo:** yes
- **Options:**
  - `Service`: Service

```bash

```

### `fleetwatch disable`

Do not start the server on boot (does not stop it now). sudo fleetwatch disable

- **sudo:** yes
- **Options:**
  - `Service`: Service

```bash

```

## Service

### `fleetwatch logs [N]`

Follow the server's log, showing the last N lines first (default 100). Needs sudo unless your user is in the adm or systemd-journal group. Stops following when the output is not a terminal.

- **sudo:** no
- **Options:**
  - `N`: how many earlier lines to show first
  - `--no-follow`: print and exit

```bash
fleetwatch logs 200
```

## 

### `fleetwatch logs --since TIME`

The log from a point in time, without following. TIME :: anything journalctl understands: "1 hour ago", "today", "2026-12-08 09:00"

- **sudo:** no
- **Options:**
  - `fleetwatch logs --since "1 hour ago"`: fleetwatch logs --since "1 hour ago"

```bash
Service
```

### `fleetwatch logs --errors`

Only warnings and errors. Combines with N and --since.

- **sudo:** no
- **Options:**
  - `fleetwatch logs --errors --since today`: fleetwatch logs --errors --since today

```bash
Service
```

### `fleetwatch logs --export FILE`

Save the whole log to FILE, secrets masked. Combines with --since. The file is created with mode 600.

- **sudo:** yes
- **Options:**
  - `sudo fleetwatch logs --export /root/fleetwatch.log --since "2 days ago"`: sudo fleetwatch logs --export /root/fleetwatch.log --since "2 days ago"

```bash
Service
```

### `fleetwatch config`

Open the settings file in $EDITOR, check it, then offer to restart. Edits a copy; a copy with mistakes is not saved.

- **sudo:** yes
- **Options:**
  - `sudo EDITOR=nano fleetwatch config`: sudo EDITOR=nano fleetwatch config

```bash
Config
```

### `fleetwatch config show`

Every setting, secrets masked (****). sudo fleetwatch config show

- **sudo:** yes
- **Options:**
  - `Config`: Config

```bash

```

### `fleetwatch config get KEY`

One setting's value (secrets too: it prints exactly what is stored). sudo fleetwatch config get OPS_PUBLIC_URL

- **sudo:** yes
- **Options:**
  - `Config`: Config

```bash

```

## Config

### `fleetwatch config set KEY VALUE`

Check and save a setting, then restart the server. OPS_LISTEN goes through `port set` and OPS_PUBLIC_URL through `domain set`, so Caddy follows. Unknown keys need confirming.

- **sudo:** yes
- **Options:**
  - `KEY VALUE`: e.g. OPS_UPDATE_SOURCE off, FLEETWATCH_BACKUP_KEEP 30

```bash
sudo fleetwatch config set FLEETWATCH_BACKUP_KEEP 30
```

## 

### `fleetwatch config unset KEY`

Remove a setting (required settings cannot be removed), then restart. sudo fleetwatch config unset OPS_UPDATE_SOURCE

- **sudo:** yes
- **Options:**
  - `Config`: Config

```bash

```

### `fleetwatch config check`

Missing, unknown and invalid settings, compared with the known settings. The known settings are listed in .env.example in the repository. Exits 1 when something is wrong.

- **sudo:** yes
- **Options:**
  - `sudo fleetwatch config check`: sudo fleetwatch config check

```bash
Config
```

### `fleetwatch domain`

The dashboard's domain. fleetwatch domain

- **sudo:** no
- **Options:**
  - `Domain and network`: Domain and network

```bash

```

## Domain and network

### `fleetwatch domain set NEW`

Move the dashboard to a new domain: OPS_PUBLIC_URL, the Caddy site and a safe Caddy reload. The old domain keeps working as an alias, because agents connect to the address they were installed with. Re-run the agent install command on each VPS, then drop the old domain with --only.

- **sudo:** yes
- **Options:**
  - `--only`: serve only NEW, without the old domain

```bash
sudo fleetwatch domain set ops.example.org
```

## 

### `fleetwatch port`

The local port the server listens on. fleetwatch port

- **sudo:** no
- **Options:**
  - `Domain and network`: Domain and network

```bash

```

### `fleetwatch port set N`

Move the server to port N (checked free), update Caddy and restart. If the server or Caddy does not come up on the new port, the old port is put back.

- **sudo:** yes
- **Options:**
  - `sudo fleetwatch port set 24816`: sudo fleetwatch port set 24816

```bash
Domain and network
```

### `fleetwatch port random`

Move the server to a random free port between 20000 and 39999. sudo fleetwatch port random

- **sudo:** yes
- **Options:**
  - `Domain and network`: Domain and network

```bash

```

### `fleetwatch https`

The HTTPS certificate Caddy serves: issuer, expiry, days left. fleetwatch https

- **sudo:** no
- **Options:**
  - `Domain and network`: Domain and network

```bash

```

### `fleetwatch firewall`

Open ports 80 and 443 in ufw, firewalld or iptables. The server's own port stays on loopback and is never opened.

- **sudo:** yes
- **Options:**
  - `sudo fleetwatch firewall`: sudo fleetwatch firewall

```bash
Domain and network
```

## Updates

### `fleetwatch update [vX.Y.Z]`

Install the newest release, or the one given (also to downgrade). Downloads the release, checks its SHA-256 and that it reports the right version, backs up, keeps the current binary as ops-server.prev, swaps it in atomically and restarts. If the new version does not answer its health check within 30 s, the previous one is put back by itself. Also updates this helper.

- **sudo:** yes
- **Options:**
  - `vX.Y.Z`: the release to install
  - `--force`: reinstall the same version

```bash
sudo fleetwatch update
```

```bash
sudo fleetwatch update v0.9.160
```

## 

### `fleetwatch update --check`

Is there a newer release? Changes nothing. fleetwatch update --check

- **sudo:** no
- **Options:**
  - `Updates`: Updates

```bash

```

### `fleetwatch releases [N]`

The newest N releases (default 10), the installed one marked. fleetwatch releases

- **sudo:** no
- **Options:**
  - `Updates`: Updates

```bash

```

### `fleetwatch changelog [vX.Y.Z]`

Release notes of the newest release, or of the one given. fleetwatch changelog v0.9.161

- **sudo:** no
- **Options:**
  - `Updates`: Updates

```bash

```

### `fleetwatch rollback`

Go back to the version that ran before the last update. Swaps ops-server and ops-server.prev, so a second rollback undoes the first.

- **sudo:** yes
- **Options:**
  - `sudo fleetwatch rollback`: sudo fleetwatch rollback

```bash
Updates
```

## Updates

### `fleetwatch autoupdate on|off`

Turn scheduled updates on or off (a systemd timer, daily around 04:30). A release that failed and was rolled back is not tried again by the timer.

- **sudo:** yes
- **Options:**
  - `TIME`: with on: when to run, e.g. `autoupdate on 05:00`

```bash
sudo fleetwatch autoupdate on
```

## 

### `fleetwatch autoupdate status`

Whether scheduled updates are on, and the next run. fleetwatch autoupdate status

- **sudo:** no
- **Options:**
  - `Updates`: Updates

```bash

```

### `fleetwatch backup`

Back up the data now, consistently while the server runs. Writes /var/lib/ops-server/backups/fleetwatch-backup-DATE.tar.gz (mode 600): the databases (copied with SQLite's VACUUM INTO), the secret key and the rest of the data directory. Settings are not in it; use export for that.

- **sudo:** yes
- **Options:**
  - `sudo fleetwatch backup`: sudo fleetwatch backup

```bash
Data
```

### `fleetwatch backups`

List the backups with their size and date. sudo fleetwatch backups

- **sudo:** yes
- **Options:**
  - `Data`: Data

```bash

```

### `fleetwatch restore FILE`

Restore a backup: asks first, backs up the current data, restores, restarts. FILE :: a path, or a name from `fleetwatch backups`

- **sudo:** yes
- **Options:**
  - `sudo fleetwatch restore fleetwatch-backup-20261208-031500.tar.gz`: sudo fleetwatch restore fleetwatch-backup-20261208-031500.tar.gz

```bash
Data
```

### `fleetwatch backup prune [KEEP]`

Delete all but the newest KEEP backups (default FLEETWATCH_BACKUP_KEEP, else 14). sudo fleetwatch backup prune 7

- **sudo:** yes
- **Options:**
  - `Data`: Data

```bash

```

## Data

### `fleetwatch backup schedule [TIME|off]`

Show or change the daily automatic backup (default 03:15), or turn it off. Each automatic backup also prunes old ones down to FLEETWATCH_BACKUP_KEEP.

- **sudo:** yes
- **Options:**
  - `TIME`: HH:MM, or any systemd calendar expression, e.g. "Sun 02:00"

```bash
sudo fleetwatch backup schedule 02:30
```

## 

### `fleetwatch export FILE`

A full, portable export: data and settings. The export holds secrets (the secret key, password hashes, notification credentials): keep it safe. Bring it to a new server with import.

- **sudo:** yes
- **Options:**
  - `sudo fleetwatch export /root/fleetwatch-export.tar.gz`: sudo fleetwatch export /root/fleetwatch-export.tar.gz

```bash
Data
```

### `fleetwatch import FILE`

Import an export (or a backup), also on a new server. Install Fleetwatch on the new server first. The local port and data directory are kept; the domain comes from the export, and Caddy follows.

- **sudo:** yes
- **Options:**
  - `sudo fleetwatch import /root/fleetwatch-export.tar.gz`: sudo fleetwatch import /root/fleetwatch-export.tar.gz

```bash
Data
```

### `fleetwatch db`

Open an SQLite shell on the database, as the service user. Needs the sqlite3 package. Changes are live: take a backup first.

- **sudo:** yes
- **Options:**
  - `sudo fleetwatch db`: sudo fleetwatch db

```bash
Data
```

### `fleetwatch db check`

Integrity check of every database. sudo fleetwatch db check

- **sudo:** yes
- **Options:**
  - `Data`: Data

```bash

```

### `fleetwatch db vacuum`

Compact every database (safe while the server runs). sudo fleetwatch db vacuum

- **sudo:** yes
- **Options:**
  - `Data`: Data

```bash

```

### `fleetwatch reset`

Wipe all data and start over with the setup wizard (type the name to confirm; backs up first). sudo fleetwatch reset

- **sudo:** yes
- **Options:**
  - `Data`: Data

```bash

```

### `fleetwatch setup-code`

Show the one-time setup code of a fresh install. sudo fleetwatch setup-code

- **sudo:** yes
- **Options:**
  - `Users and admin`: Users and admin

```bash

```

### `fleetwatch create-admin USERNAME`

Create the owner account from the console instead of the setup wizard. sudo fleetwatch create-admin alice

- **sudo:** yes
- **Options:**
  - `Users and admin`: Users and admin

```bash

```

### `fleetwatch reset-password [USERNAME]`

Set a new password for the owner (default) or a team member; signs them out. sudo fleetwatch reset-password

- **sudo:** yes
- **Options:**
  - `Users and admin`: Users and admin

```bash

```

### `fleetwatch reset-2fa [USERNAME]`

Turn off 2FA for the owner (default) or a team member; signs them out. sudo fleetwatch reset-2fa bob

- **sudo:** yes
- **Options:**
  - `Users and admin`: Users and admin

```bash

```

### `fleetwatch unlock [USERNAME]`

Re-enable a disabled team member, or without a name clear sign-in lockouts (restarts the server). sudo fleetwatch unlock bob

- **sudo:** yes
- **Options:**
  - `Users and admin`: Users and admin

```bash

```

### `fleetwatch users`

The owner and team members: role, 2FA, state, last sign-in. sudo fleetwatch users

- **sudo:** yes
- **Options:**
  - `Users and admin`: Users and admin

```bash

```

### `fleetwatch sessions`

Who is signed in, from where. sudo fleetwatch sessions

- **sudo:** yes
- **Options:**
  - `Users and admin`: Users and admin

```bash

```

### `fleetwatch logout-all`

Sign out every session. sudo fleetwatch logout-all

- **sudo:** yes
- **Options:**
  - `Users and admin`: Users and admin

```bash

```

### `fleetwatch audit [N]`

The N most recent security events (default 30). sudo fleetwatch audit 100

- **sudo:** yes
- **Options:**
  - `Users and admin`: Users and admin

```bash

```

### `fleetwatch cleanup`

Remove backups beyond the ones kept, the rollback binary and leftover temp files. sudo fleetwatch cleanup

- **sudo:** yes
- **Options:**
  - `Maintenance`: Maintenance

```bash

```

### `fleetwatch fix-permissions`

Reset owners and modes of the binary, data, backups, settings and Caddy site. sudo fleetwatch fix-permissions

- **sudo:** yes
- **Options:**
  - `Maintenance`: Maintenance

```bash

```

### `fleetwatch repair`

Re-run the safe parts of the installer: service, update helper, timers, Caddy site, completion. sudo fleetwatch repair

- **sudo:** yes
- **Options:**
  - `Maintenance`: Maintenance

```bash

```

### `fleetwatch self-update`

Update only this helper command, from the newest release. sudo fleetwatch self-update

- **sudo:** yes
- **Options:**
  - `Maintenance`: Maintenance

```bash

```

### `fleetwatch support-bundle [FILE]`

An archive with status, doctor, recent logs and settings, secrets masked. Look through it before sharing it. Default: /root/fleetwatch-support-DATE.

- **sudo:** yes
- **Options:**
  - `sudo fleetwatch support-bundle`: sudo fleetwatch support-bundle

```bash
Maintenance
```

### `fleetwatch exec -- ARGS`

Run ops-server's own CLI as the service user, with the settings loaded. sudo fleetwatch exec -- version

- **sudo:** yes
- **Options:**
  - `Maintenance`: Maintenance

```bash

```

### `fleetwatch uninstall`

Remove the server, its service, Caddy site and this helper; keep the data and settings. sudo fleetwatch uninstall

- **sudo:** yes
- **Options:**
  - `Maintenance`: Maintenance

```bash

```

## Maintenance

### `fleetwatch uninstall --purge`

Remove everything, data and settings too (type the name to confirm). A last export is written to /root first, unless --no-backup is given.

- **sudo:** yes
- **Options:**
  - `--no-backup`: do not write the last export

```bash
sudo fleetwatch uninstall --purge
```
