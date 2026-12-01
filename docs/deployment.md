# Deployment

The production bot runs as a Docker container on a Google Cloud free-tier VM that another bot also uses. GitHub builds, deploys, and backs it up. The design is in the OpenSpec change `deploy-bot-to-gcp`.

## Deploy

Every commit on `main` that passes CI is published as an image (the **Build** workflow).

- **Button:** GitHub → Actions → **Deploy** → Run workflow. Leave the version empty for the newest commit on `main`, after its build has finished.
- **Automatic:** set the repository variable `AUTO_DEPLOY` to `true` (Settings → Secrets and variables → Actions → Variables, or `gh variable set AUTO_DEPLOY --body true`). Any other value turns it off.

A deploy restarts the bot: open drops are lost and a fight is interrupted, so deploy between fights and keep `AUTO_DEPLOY` off during the event. If the new version is not ready in time, the previous version and its data return and the workflow fails.

The bot can be deployed before it is invited to its server: it waits and adds its commands within a minute of joining. A successful deploy therefore does not prove that the server ID is right; check that the commands appear.

The numbers of the event are in `tuning.yaml`, which is part of the image: commit the change and deploy.

## Roll back

Run **Deploy** with the full 40-character hash of an older published commit. This changes the version and keeps the current data. An older version may not understand data written by a newer one, so check the database changes between the two first.

## Look at the bot

```sh
gcloud compute ssh disparabot-free-tier --zone us-central1-a
sudo docker logs --tail 100 milky-xmas
sudo docker stats --no-stream milky-xmas
sudo cat /var/lib/milky-xmas/failed.log   # the log of the last failed deploy
```

Never change the `disparabot` container, and never run `docker system prune` on this VM.

## Test bot

The test bot can use the same token from a PC. Set `DISCORD_GUILD_ID` to the test server there; only the VM uses the production server's ID, or both bots answer in production. Stop a local bot that keeps crashing: logins and rate limits are shared.

## Backups

The **Backup** workflow runs daily at 06:17 UTC, and by button. It saves only the database to a private bucket, where copies are deleted after 14 days. The workflow can add copies but not read or delete them.

```sh
gcloud storage ls gs://BUCKET
```

The bucket's name is in `gcloud storage buckets list`. The copies hold player IDs: keep them private.

## Restore a backup

This replaces all current data. Run a backup first.

```sh
gcloud storage cp gs://BUCKET/gifts-DATE.sqlite.gz . && gunzip gifts-DATE.sqlite.gz
gcloud compute scp --zone us-central1-a gifts-DATE.sqlite disparabot-free-tier:restore.sqlite
gcloud compute ssh disparabot-free-tier --zone us-central1-a
# On the VM:
sudo docker stop milky-xmas
cd /var/lib/milky-xmas && sudo cp data/gifts.sqlite before-restore.sqlite
sudo sh -c 'rm -f data/gifts.sqlite data/gifts.sqlite-*'
sudo install -m 600 -o 65532 -g 65532 ~/restore.sqlite data/gifts.sqlite && rm ~/restore.sqlite
sudo docker start milky-xmas && sudo docker logs --tail 5 milky-xmas
```

## Replace the token

Change `DISCORD_BOT_TOKEN` in `/var/lib/milky-xmas/bot.env` on the VM (root only), then run **Deploy** again, because a container reads the file when it is created. Resetting the token also stops the test bot until its PC is updated.

## Replace the deploy key

The key can only run `deploy/milky.sh` with `deploy sha256:…`, `backup`, or `status`.

1. `ssh-keygen -t ed25519 -N '' -f deploy-key`
2. Put the public key in a copy of `deploy/cloud-config.yaml` and set it: `gcloud compute instances add-metadata disparabot-free-tier --zone us-central1-a --metadata-from-file user-data=COPY`.
3. Put the same line in `/home/milkydeploy/.ssh/authorized_keys` on the VM, so no reboot is needed.
4. `gh secret set VM_DEPLOY_KEY --env production < deploy-key`, then delete both files.

## Update the VM script

Workflows do not update `deploy/milky.sh` on the VM. After changing it:

```sh
gcloud compute scp --zone us-central1-a deploy/milky.sh disparabot-free-tier:milky.sh
gcloud compute ssh disparabot-free-tier --zone us-central1-a --command 'sudo install -m 600 -o root -g root milky.sh /var/lib/milky-xmas/bin/milky.sh && rm milky.sh'
```

## If the VM's address changes

It can change when the VM is stopped and started, not on a reboot. Then set the new one: `gh secret set VM_ADDRESS --env production`.
