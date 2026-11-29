#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
PROJECT="${COMPOSE_PROJECT_NAME:-foundry-marches-prod}"
ENV_FILE="${ENV_FILE:-.env.prod}"
BACKUP_DIR="${BACKUP_DIR:-backups}"
RETENTION_DAYS="${RETENTION_DAYS:-30}"

cd "$ROOT_DIR"
if [[ ! -f "$ENV_FILE" ]]; then
  echo "Environment file not found: $ENV_FILE" >&2
  exit 1
fi
if ! [[ "$RETENTION_DAYS" =~ ^[0-9]+$ ]] || (( RETENTION_DAYS < 1 )); then
  echo "RETENTION_DAYS must be a positive integer" >&2
  exit 1
fi

umask 077
mkdir -p "$BACKUP_DIR"
chmod 700 "$BACKUP_DIR"
stamp="$(date -u +%Y%m%dT%H%M%SZ)"
backup_file="$BACKUP_DIR/foundry_marches_$stamp.dump"
partial_file="$backup_file.partial"
checksum_file="$backup_file.sha256"
trap 'rm -f "$partial_file"' EXIT

compose=(docker compose --project-name "$PROJECT" --env-file "$ENV_FILE" -f compose.yaml -f compose.production.yaml)

echo "Compose project: $PROJECT"
echo "Creating PostgreSQL custom-format backup: $backup_file"
"${compose[@]}" exec -T postgres pg_dump -U foundry_admin -d foundry_marches -Fc > "$partial_file"

if [[ ! -s "$partial_file" ]]; then
  echo "Backup is empty; refusing to keep it" >&2
  exit 1
fi

"${compose[@]}" exec -T postgres pg_restore --list < "$partial_file" >/dev/null
mv "$partial_file" "$backup_file"
(cd "$BACKUP_DIR" && sha256sum "$(basename "$backup_file")" > "$(basename "$checksum_file")")
chmod 600 "$backup_file" "$checksum_file"
(cd "$BACKUP_DIR" && sha256sum --check "$(basename "$checksum_file")")
trap - EXIT

find "$BACKUP_DIR" -maxdepth 1 -type f -name 'foundry_marches_*.dump' -mtime "+$RETENTION_DAYS" -print -delete |
while IFS= read -r expired; do
  rm -f "$expired.sha256"
done

echo "Backup completed and validated: $backup_file"
echo "Checksum: $checksum_file"
