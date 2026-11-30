# Proposal

## Why

The bot runs on a developer's PC and stops with it. The event needs it online from December 1, 2026, 14:00 UTC, at no cost, on the GCP free-tier VM that already runs another bot, with automated deploys and database backups.

## What Changes

- The bot is packaged as a container image with `tuning.yaml` inside. It starts with an empty database on the VM's persistent disk.
- GitHub builds the image after CI passes on `main` and deploys it over SSH. A repository variable turns automatic deploys on or off, and a button deploys or rolls back at any time.
- A deploy that does not become ready goes back to the previous image and database.
- A daily job, also available as a button, saves only the database to a private Google Cloud Storage bucket.
- **BREAKING**: `DISCORD_TEST_GUILD_ID` becomes `DISCORD_GUILD_ID` and is required. The test bot and the production bot share one token, so each must serve exactly one server.
- Avatar emojis are kept per server, because the two bots share the application that owns them.

## Capabilities

### New Capabilities

- `bot-server-scope`: each running bot serves one configured server, so two can share a token.
- `bot-deployment`: building, deploying, verifying, and rolling back the production bot.
- `database-backups`: scheduled private copies of the database, and restoring one.

### Modified Capabilities

None archived. These requirements replace parts of unarchived changes:

- `configure-discord-channels`: registering commands globally by default.
- `add-player-avatars`: the emoji name shared by every server.

## Impact

- `src/cmd/discord`, `src/internal/adapter/discord`, a new `src/cmd/backup`, and the giftstore. The core and use cases do not change.
- New: `Dockerfile`, `.dockerignore`, VM script in `deploy/`, GitHub workflows, `docs/deployment.md`. `README.md` changes.
- GCP: a bucket, a service account that can only add backups, and keyless GitHub access (workload identity federation). The IAM, STS, and IAM Credentials APIs are enabled.
- VM: one Linux account, one container, and `/var/lib/milky-xmas`. The other bot, its startup script, and its container are not changed.
- Developers must rename the variable in their own environment.
