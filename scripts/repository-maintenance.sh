#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
cmd="${1:-}"
case "$cmd" in
  storage|gc|gc-apply) [[ $# == 1 ]] ;;
  backup) [[ $# == 2 ]] || { echo "Specify an absolute output archive path"; exit 2; } ;;
  *) echo "Usage: $0 storage | gc | gc-apply | backup /absolute/path/repository-data.tar.gz"; exit 2 ;;
esac
# Serialize maintenance invocations on the server itself.
exec 9>".repository-maintenance.lock"
flock -n 9 || { echo "Maintenance already running"; exit 1; }
was_running=0
if [[ -n "$(docker compose ps --status running -q repository)" ]]; then was_running=1; fi
if [[ "$cmd" == backup ]]; then
  [[ "$2" == /* && ! -e "$2" ]] || { echo "Use a new absolute pathname"; exit 2; }
  mkdir -p "$(dirname "$2")"
fi
restart() { if ((was_running)); then docker compose up -d repository; fi; }
trap restart EXIT
docker compose stop repository
case "$cmd" in
  storage|gc) docker compose run --rm --no-deps -T repository "$cmd" ;;
  gc-apply) docker compose run --rm --no-deps -T repository gc --apply ;;
  backup)
    umask 077
    temp="$(mktemp "$2.partial.XXXXXX")"
    if docker compose run --rm --no-deps -T --entrypoint tar repository -czf - -C /data . > "$temp" &&
       gzip -t "$temp" && tar -tzf "$temp" >/dev/null; then
      mv -n "$temp" "$2"
      if [[ -e "$temp" ]]; then echo "Destination already exists; backup remains at $temp"; exit 1; fi
      printf 'Backup saved: %s\n' "$2"
    else echo "Backup failed, partial archive: $temp"; exit 1; fi ;;
esac
