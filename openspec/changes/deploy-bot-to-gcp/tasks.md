# Tasks

## 1. One server per bot

- [x] 1.1 Replace `DISCORD_TEST_GUILD_ID` with a required `DISCORD_GUILD_ID`, with a clear error for the old name. Verify with tests for missing, invalid, old, and valid values, and that the bot does not connect on an error.
- [x] 1.2 Scope avatar emoji names to the server. Verify with tests that another server's and older names are ignored, never deleted, and that names fit Discord's limit.
- [x] 1.3 Verify with adapter tests that messages, commands, buttons, and availability events of another server change nothing.
- [x] 1.4 Start before the bot is invited and add the commands after it joins. Verify with tests for a later invite, a failed registration, shutdown while waiting, and another server.

## 2. Image and backup command

- [x] 2.1 Add `src/cmd/backup` over a giftstore backup function. Verify with tests for a copy made during writes, a damaged database, an unwritable destination, and an existing destination.
- [x] 2.2 Add the Dockerfile and `.dockerignore`. Verify locally that it runs without root, reads the bundled tuning, keeps the database across restarts, and contains no secrets.

## 3. VM

- [x] 3.1 Spike the limited key: forced command, refusal of everything else, and guest-agent behavior. Record the result; choose the fallback in the design if it fails.
- [x] 3.2 Write the VM script for deploy, backup, and status. Verify with tests using a fake `docker`: success, failed pull, failed backup, not ready with a previous version, not ready on the first deploy, rejected input, and overlapping runs.
- [ ] 3.3 Set up the directories, account, token (private prompt), and production server ID. Verify file permissions and that the other bot kept running.

## 4. GitHub

- [ ] 4.1 Add the build workflow after CI with the `AUTO_DEPLOY` toggle, and the deploy button with a version. Verify with the workflow linter, toggle off and on, and a rollback.
- [x] 4.2 Create the `production` environment limited to `main`, with the deploy key, host key, and address. Verify that pull requests do not get them.
- [x] 4.3 Make the GHCR image public and verify that the VM can download it without credentials.

## 5. Backups

- [ ] 5.1 Create the private bucket, lifecycle rule, add-only service account, and keyless GitHub access. Verify that reading, replacing, and deleting are denied to it, and public access is denied.
- [ ] 5.2 Add the daily and manual backup workflow. Verify a backup during use and a failed upload.
- [ ] 5.3 Restore a backup in a separate container on the PC and compare inventories.

## 6. Production

- [ ] 6.1 Remove global commands left by earlier runs, and first deploy to the production server by December 1, 2026, 10:00 UTC. Verify the ready log, `/setup channel`, `/daily claim`, and an empty leaderboard.
- [ ] 6.2 Run the test bot on the PC with the same token. Verify that each server gets one answer and that no events cross over.
- [ ] 6.3 Deploy an image that cannot become ready and verify the rollback. Measure memory and the interaction age in the log.
- [ ] 6.4 Reboot the VM at a time the developer agrees to. Verify both bots, the data, and another deploy.

## 7. Handoff

- [x] 7.1 Write `docs/deployment.md` (deploy, toggle, rollback, logs, backup, restore, token and key replacement, address change) and update `README.md`.
- [ ] 7.2 Run `go fmt ./...`, `go vet ./...`, `go test -race -count=1 ./...`, and `openspec validate deploy-bot-to-gcp --strict`.
- [ ] 7.3 Get a reviewer pass on the diff and resolve blocking findings.
