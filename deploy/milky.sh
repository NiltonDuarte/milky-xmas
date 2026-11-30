#!/bin/bash
# Runs on the production VM as root, called by the limited deploy key (see cloud-config.yaml).
# Accepts only: deploy sha256:<digest> | backup | status
# Its output can end up in public GitHub logs, so it never prints the bot's log or any data.
set -euo pipefail
umask 077

root=${MILKY_ROOT:-/var/lib/milky-xmas}
owner=${MILKY_OWNER:-65532}
ready_seconds=${MILKY_READY_SECONDS:-60}
image=ghcr.io/niltonduarte/milky-xmas
name=milky-xmas
database=$root/data/gifts.sqlite

# Keep going when the connection drops halfway through a deploy.
trap '' HUP PIPE
say() { echo "$*" >&2 || true; }
fail() { say "FAILED: $*"; exit 1; }

start() {
  docker run --detach --name "$name" --restart unless-stopped \
    --env-file "$root/bot.env" --volume "$root/data:/data" \
    --read-only --tmpfs /tmp:size=32m --cap-drop ALL --security-opt no-new-privileges \
    --memory 256m --memory-swap 256m --pids-limit 128 \
    --log-opt max-size=10m --log-opt max-file=3 --stop-timeout 20 \
    "$image@$1" >/dev/null
}

remove() {
  docker stop "$name" >/dev/null 2>&1 || true
  docker rm --force "$name" >/dev/null 2>&1 || true
}

wait_ready() {
  local second state logs
  for ((second = 0; second < ready_seconds; second++)); do
    state=$(docker inspect --format '{{.State.Running}} {{.RestartCount}}' "$name" 2>/dev/null) || return 1
    [[ $state == "true 0" ]] || return 1
    logs=$(docker logs "$name" 2>&1) || return 1
    [[ $logs == *"Discord bot ready"* ]] && return 0
    sleep 1
  done
  return 1
}

# save <digest> <file>: a checked copy of the database, made by that image's backup command.
save() {
  local copy=.backup.sqlite
  rm -f "$root/data/$copy"
  docker run --rm --network none --volume "$root/data:/data" --read-only --tmpfs /tmp:size=32m \
    --cap-drop ALL --security-opt no-new-privileges --memory 128m --memory-swap 128m \
    --entrypoint /milky-backup "$image@$1" "/data/$copy" >/dev/null 2>"$root/backup.log" || return 1
  mv -f "$root/data/$copy" "$2"
}

restore() {
  rm -f "$database.new"
  if [[ -f $1 ]]; then
    cp "$1" "$database.new" && chown "$owner:$owner" "$database.new" || return 1
  fi
  rm -f "$database" "$database-journal" "$database-wal" "$database-shm"
  [[ ! -f $1 ]] || mv "$database.new" "$database"
}

current() { cat "$root/current" 2>/dev/null || true; }

deploy() {
  local next=$1 previous copy=$root/before-deploy.sqlite
  previous=$(current)
  [[ -f $root/bot.env ]] || fail "the bot is not set up on this machine"
  docker pull --quiet "$image@$next" >/dev/null || fail "could not download the image; nothing changed"
  # Proves that a copy can be made before the bot stops. The copy to return to is made after it stops.
  if [[ -f $database ]]; then
    save "${previous:-$next}" "$copy.try" || fail "could not back up the database; nothing changed"
    rm -f "$copy.try"
  fi

  remove
  rm -f "$copy"
  if [[ -f $database ]] && ! save "${previous:-$next}" "$copy"; then
    [[ -z $previous ]] || { start "$previous" && wait_ready; } || fail "could not back up the database, and the previous version did not start again"
    fail "could not back up the database; the previous version is running"
  fi

  if start "$next" && wait_ready; then
    echo "$next" >"$root/current.new" && mv -f "$root/current.new" "$root/current"
    tidy "$next" "$previous"
    say "Running $next"
    return
  fi

  docker logs "$name" >"$root/failed.log" 2>&1 || true
  remove
  restore "$copy" || fail "the bot did not become ready, and the data could not be restored; the copy is $copy"
  [[ -n $previous ]] || fail "the bot did not become ready; there is no previous version"
  { start "$previous" && wait_ready; } || fail "the bot did not become ready, and the previous version did not start again"
  fail "the bot did not become ready; the previous version and its data are back"
}

# Removes this bot's older images only. Other images on the machine belong to someone else.
tidy() {
  local digest
  docker images --digests --format '{{.Repository}} {{.Digest}}' | while read -r repository digest; do
    [[ $repository == "$image" && $digest == sha256:* && $digest != "$1" && $digest != "${2:-}" ]] || continue
    docker rmi "$image@$digest" >/dev/null 2>&1 || true
  done
}

backup() {
  local version copy=$root/on-demand.sqlite
  version=$(current)
  [[ -n $version && -f $database ]] || fail "there is no database yet"
  save "$version" "$copy" || fail "could not back up the database"
  gzip --stdout "$copy"
  rm -f "$copy"
}

status() {
  echo "version: $(current)"
  docker inspect --format 'running: {{.State.Running}}, restarts: {{.RestartCount}}, since: {{.State.StartedAt}}' "$name" 2>/dev/null || echo "running: false"
}

request=$*
exec 9>"$root/lock"
flock --wait 300 9 || fail "another request is still running"
if [[ $request =~ ^deploy\ (sha256:[0-9a-f]{64})$ ]]; then
  deploy "${BASH_REMATCH[1]}"
elif [[ $request == backup ]]; then
  backup
elif [[ $request == status ]]; then
  status
else
  fail "request not allowed"
fi
