#!/usr/bin/env bash
set -Eeuo pipefail

if [[ $# -ne 1 ]]; then
  echo "Usage: $0 /path/to/foundry_marches_YYYYMMDDTHHMMSSZ.dump" >&2
  exit 2
fi

BACKUP_FILE="$(realpath "$1")"
if [[ ! -f "$BACKUP_FILE" || ! -s "$BACKUP_FILE" ]]; then
  echo "Backup file is missing or empty: $BACKUP_FILE" >&2
  exit 1
fi
if [[ -f "$BACKUP_FILE.sha256" ]]; then
  (cd "$(dirname "$BACKUP_FILE")" && sha256sum --check "$(basename "$BACKUP_FILE").sha256")
else
  echo "Checksum sidecar is missing; refusing an unverified backup" >&2
  exit 1
fi
command -v docker >/dev/null || { echo "docker is required" >&2; exit 1; }
MIN_FREE_BYTES="${MIN_FREE_BYTES:-1073741824}"
if ! [[ "$MIN_FREE_BYTES" =~ ^[0-9]+$ ]]; then
  echo "MIN_FREE_BYTES must be a non-negative integer" >&2
  exit 2
fi
backup_bytes="$(stat -c '%s' "$BACKUP_FILE")"
available_kb="$(df -Pk "$(dirname "$BACKUP_FILE")" | awk 'NR==2 {print $4}')"
required_bytes="$((backup_bytes * 3))"
if (( required_bytes < MIN_FREE_BYTES )); then required_bytes="$MIN_FREE_BYTES"; fi
if (( available_kb * 1024 < required_bytes )); then
  echo "Insufficient free disk space for isolated restore rehearsal: need at least $required_bytes bytes" >&2
  exit 1
fi

suffix="$(date -u +%Y%m%d%H%M%S)-$$"
container="fm-restore-check-$suffix"
password="$(od -An -N24 -tx1 /dev/urandom | tr -d ' \n')"
cleanup() {
  docker rm -f "$container" >/dev/null 2>&1 || true
}
trap cleanup EXIT

echo "Starting isolated disposable PostgreSQL container: $container"
docker run -d --network none --name "$container" \
  -e POSTGRES_PASSWORD="$password" \
  -e POSTGRES_DB=restore_check \
  postgres:18-alpine >/dev/null

ready=0
for _ in $(seq 1 60); do
  if docker exec "$container" pg_isready -U postgres -d restore_check >/dev/null 2>&1; then
    ready=1
    break
  fi
  sleep 1
done
if [[ "$ready" != 1 ]]; then
  echo "Temporary PostgreSQL did not become ready" >&2
  docker logs "$container" >&2 || true
  exit 1
fi

echo "Restoring into disposable database (Production database is not used)"
docker exec -i "$container" pg_restore \
  --exit-on-error --single-transaction --no-owner --no-privileges \
  -U postgres -d restore_check < "$BACKUP_FILE"

table_count="$(docker exec "$container" psql -X -At -U postgres -d restore_check \
  -c "SELECT count(*) FROM information_schema.tables WHERE table_schema='public' AND table_type='BASE TABLE'")"
if [[ ! "$table_count" =~ ^[0-9]+$ ]] || (( table_count < 1 )); then
  echo "Restore validation failed: no public base tables found" >&2
  exit 1
fi

for table in users foundry_actors audit_log; do
  exists="$(docker exec "$container" psql -X -At -U postgres -d restore_check \
    -v table_name="$table" \
    -c "SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema='public' AND table_name = :'table_name')")"
  if [[ "$exists" != "t" ]]; then
    echo "Restore validation failed: expected table $table is missing" >&2
    exit 1
  fi
done

echo "PASS: archive checksum valid"
echo "PASS: restore completed in isolated PostgreSQL 18 container"
echo "PASS: $table_count public tables present; required application tables found"
echo "Temporary container will be removed automatically"
