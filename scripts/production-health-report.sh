#!/usr/bin/env bash
set -Eeuo pipefail

PROJECT="${COMPOSE_PROJECT_NAME:-foundry-marches-prod}"
API_BASE_URL="${API_BASE_URL:-http://127.0.0.1:8081}"
DISK_WARN_PERCENT="${DISK_WARN_PERCENT:-80}"
DISK_CRIT_PERCENT="${DISK_CRIT_PERCENT:-90}"
MEM_WARN_PERCENT="${MEM_WARN_PERCENT:-15}"
OOM_LOOKBACK="${OOM_LOOKBACK:-24 hours ago}"

warn=0
fail=0
echo "FoundryMarches Production health report"
echo "Timestamp: $(date -Is)"
echo "Compose project: $PROJECT"
echo

echo "== Host resources =="
df -h /
disk_used="$(df -P / | awk 'NR==2 {gsub(/%/, "", $5); print $5}')"
if (( disk_used >= DISK_CRIT_PERCENT )); then
  echo "CRITICAL: root filesystem usage is ${disk_used}% (threshold ${DISK_CRIT_PERCENT}%)"
  fail=1
elif (( disk_used >= DISK_WARN_PERCENT )); then
  echo "WARNING: root filesystem usage is ${disk_used}% (threshold ${DISK_WARN_PERCENT}%)"
  warn=1
fi

if command -v free >/dev/null; then
  free -h
  mem_available="$(free -b | awk '/^Mem:/ { if ($2 > 0) printf "%d", ($7 * 100) / $2; else print 0 }')"
  if (( mem_available < MEM_WARN_PERCENT )); then
    echo "WARNING: available memory is ${mem_available}% (threshold ${MEM_WARN_PERCENT}%)"
    warn=1
  fi
fi

echo
echo "== FoundryMarches containers =="
mapfile -t containers < <(docker ps -a --filter "label=com.docker.compose.project=$PROJECT" --format '{{.Names}}' | sort)
if (( ${#containers[@]} == 0 )); then
  echo "CRITICAL: no containers found for Compose project $PROJECT"
  fail=1
else
  for name in "${containers[@]}"; do
    docker inspect --format '{{.Name}} status={{.State.Status}} health={{if .State.Health}}{{.State.Health.Status}}{{else}}n/a{{end}} restarts={{.RestartCount}} oom_killed={{.State.OOMKilled}}' "$name"
    state="$(docker inspect --format '{{.State.Status}}' "$name")"
    health="$(docker inspect --format '{{if .State.Health}}{{.State.Health.Status}}{{else}}none{{end}}' "$name")"
    if [[ "$state" != "running" || ( "$health" != "none" && "$health" != "healthy" ) ]]; then
      fail=1
    fi
  done
  docker stats --no-stream "${containers[@]}" 2>/dev/null || true
fi

echo
echo "== API probes =="
for endpoint in livez readyz; do
  if curl --connect-timeout 2 --max-time 5 -fsS "$API_BASE_URL/$endpoint" >/dev/null; then
    echo "PASS: /$endpoint"
  else
    echo "CRITICAL: /$endpoint failed"
    fail=1
  fi
done

echo
echo "== Recent kernel OOM evidence =="
if command -v journalctl >/dev/null; then
  oom_lines="$(journalctl -k --since "$OOM_LOOKBACK" --no-pager 2>/dev/null | grep -Ei 'out of memory|oom-kill|killed process' || true)"
  if [[ -n "$oom_lines" ]]; then
    printf '%s\n' "$oom_lines"
    echo "WARNING: kernel OOM evidence found in lookback window"
    warn=1
  else
    echo "No kernel OOM evidence found in lookback window"
  fi
else
  echo "journalctl unavailable; OOM check skipped"
  warn=1
fi

echo
if (( fail )); then
  echo "RESULT: FAIL"
  exit 2
elif (( warn )); then
  echo "RESULT: WARNING"
  exit 1
else
  echo "RESULT: PASS"
fi
