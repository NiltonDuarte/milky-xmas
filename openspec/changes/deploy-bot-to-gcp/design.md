# Design

## Context

Checked on November 30, 2026: `e2-micro` in `us-central1`, Standard network tier, 10 GB standard disk with 3.8 GB available, 652 MB of memory available, Container-Optimized OS 113, Docker 24 starting at boot. `/var` and `/home` persist, and nothing on them can be executed directly. `/etc` is rebuilt at every boot. There is no `cron` or `sqlite3`. The other bot runs as a container created by the startup script and must not be disturbed. The GitHub repository is public.

## Goals / Non-Goals

**Goals:** production on December 1 by 14:00 UTC; no new monthly cost; no bot token in GitHub or the image; a leaked deploy credential cannot open a shell; the database survives container, deploy, and VM restarts.

**Non-Goals:** moving the local database; zero-downtime deploys; changing the other bot; changing gameplay; a staging environment beyond the developer's PC.

## Decisions

### One token, two servers

Discord sends every event to both connections of a token. Events, buttons, commands, and encounter workers are already filtered by the configured server, and commands are registered per server. Two gaps remain:

- An empty server ID means "every server", so the setting becomes required. The old name is reported in the startup error so a developer knows what to rename.
- Application emojis belong to the application. A bot that sees a changed avatar deletes the emoji that the other may still show. The server goes into the emoji name (a short hash, within 32 characters) and a bot ignores names of other servers. Existing unscoped names are ignored and can be deleted by hand.

At first setup, remove any commands that were registered globally, or production would show them twice. Alternative: a second Discord application. It isolates tokens and limits, but the developer prefers one, and the code above is enough.

### Image and registry

A multi-stage build makes static `milky-bot` and `milky-backup` binaries (the SQLite driver is pure Go) on a minimal non-root base with CA certificates, plus `tuning.yaml`. Images go to GHCR as public, addressed by digest. The registry lets the VM accept only an image of this repository, unlike streaming an image over SSH.

### Workflows

- `ci.yml` stays. A `build` workflow runs after CI succeeds on a push to `main`, checks out that commit, publishes the image, then deploys only when the repository variable `AUTO_DEPLOY` is `true`.
- `deploy` runs by button with an optional older version, which is also the rollback. Both use one concurrency group, backups another, and all use the `production` environment, limited to `main`.
- `backup` runs daily and by button.
- Actions are pinned by commit. Pull requests never get production access. No workflow prints or uploads the database as an artifact.

Production tuning therefore changes by commit and deploy.

### Limited SSH key

The VM accepts GitHub's key only with a forced command and OpenSSH `restrict`. The command is a root-owned script called through `bash`, since the disk does not allow direct execution. It accepts exactly `deploy sha256:<64 hex>`, `backup`, or `status`, and adds the fixed image name itself. The workflow pins the VM host key. The key lives in a GitHub environment secret.

The account is `milkydeploy`, recreated at every boot by a cloud-init file in the VM's `user-data` metadata (`deploy/cloud-config.yaml`), because Container-Optimized OS rebuilds `/etc`. `/var/lib/cloud` is in memory there, so cloud-init runs fully at each boot. The account has a fixed user ID, so its home stays its own, and `sudo` for the script only. This leaves Google's guest agent, its general `sudo` group, and the other bot's `startup-script` out of it. The first setup runs the same steps by hand, so no reboot is needed before launch; the reboot test confirms the rest. If it fails, fall back to a small updater container that polls GHCR, which needs no inbound key.

The script waits for a running request before starting another, and the script's output never includes the bot's log, because workflow logs of a public repository are public.

### Container and files

`/var/lib/milky-xmas/` holds `data/` (owned by the container's user), `bot.env` (root only: token, server ID, database path), and `current` (digest in use). The container runs read-only except for `data`, without capabilities, limited to 256 MB, with rotated logs and `--restart unless-stopped`. Docker starts at boot and restarts it.

### Deploy steps

Pull, back up with the running image, stop, start the new digest, wait up to 60 seconds for "Discord bot ready". A bot that is not in its server yet also reports ready, so that it can be deployed before the invite; the trade-off is that a wrong server ID no longer fails the deploy. On failure: restore that backup and the previous digest, confirm it is ready, and exit non-zero. On the first deploy there is nothing to restore, so the container is stopped and the failure reported. A pull or backup failure happens before the stop and leaves the running bot alone. Keep the two latest images of this repository only. Never run `docker system prune`, which would affect the other bot.

### Backups

`milky-backup` uses SQLite `VACUUM INTO` through the Go driver, which is consistent while the bot runs, then checks the copy's integrity. `backup` writes the compressed copy to standard output, and the workflow uploads it to Cloud Storage and deletes the runner's file. The VM cannot upload: its credentials are read-only for storage and changing them needs a stop, which would interrupt the other bot and may change the IP.

GitHub authenticates without a stored key, limited to this repository's ID and `main`. The service account may only create objects in this bucket: not read, replace, or delete. The bucket is private, in `us-central1`, Standard class, with public access prevention and a 14-day lifecycle rule. 5 GB-months are free.

### IP address

Keep the current ephemeral address. It changes only if the VM is stopped and started, not on a reboot. If it changes, update one GitHub variable. A reserved address costs the same while attached ($0.005/hour before any credit) and $0.01/hour when unused.

## Risks / Trade-offs

- [A deploy restarts the bot: open drops are lost and a fight is interrupted] → `AUTO_DEPLOY` is off during the event; deploy between fights.
- [Both bots share the token's rate limits and 1,000 logins a day] → A crash loop on a PC can affect production; stop it. Resetting the token affects both.
- [Two bots configured with the same server would both answer] → The guide says that only the VM uses the production server ID.
- [A rollback discards what was written after the backup] → It happens only within the readiness wait, and is at most about 60 seconds.
- [Containers on this VM can read its GCP metadata, where the other bot's startup script holds its token] → Pre-existing. Recommended separately: move that token.
- [Scheduled workflows can be late, and stop after 60 days without repository activity] → Acceptable for a December event; the button remains.

## Migration Plan

1. Test the code on the PC against the test server.
2. Spike the limited key, without a reboot.
3. Set up the VM files, token, and production server ID; check that the bot is a member of the production server; publish the first image.
4. First deploy through the button by December 1, 10:00 UTC. If the automation is not ready by 12:00 UTC, run the same image on the VM by hand.
5. Set up channels with `/setup channel`, then turn on backups and test a restore.
6. Reboot test at a time the developer picks, since the other bot also stops for a moment. Until then, whether the key survives a reboot is unproven; the container's own restart does not depend on it.

Rollback: deploy an older version by button. To leave the VM, stop and remove the container; the data directory stays.
