#!/usr/bin/env bash
# Real PostgreSQL row-lock race: two GM requests use the same expected_current_day.
set -euo pipefail
P="psql -X -q -At -v ON_ERROR_STOP=1"
DB_NAME="$($P -c "SELECT current_database()")"
if [[ "$DB_NAME" != *_test ]]; then
  echo "Refusing to run calendar clock race tests on a non-test database" >&2
  exit 2
fi
uid() { $P -c "SELECT gen_random_uuid()"; }
WORLD="$($P -c "SELECT id FROM game_worlds WHERE is_primary")"
USER_ID="$(uid)"
$P -c "INSERT INTO users(id,display_name) VALUES ('$USER_ID','calendar-clock-race')"
EXPECTED="$($P -c "SELECT current_day FROM game_clock WHERE world_id='$WORLD'")"
NEXT=$((EXPECTED + 1))
BEFORE_HISTORY="$($P -c "SELECT count(*) FROM game_clock_history WHERE world_id='$WORLD'")"

(
  $P -c "BEGIN;
    SELECT current_day FROM game_clock WHERE world_id='$WORLD' FOR UPDATE;
    SELECT set_config('app.user_id','$USER_ID',true);
    SELECT set_config('app.reason','Первая конкурентная операция',true);
    SELECT set_config('app.calendar_clock_write','on',true);
    UPDATE game_clock SET current_day=$NEXT,updated_by='$USER_ID' WHERE world_id='$WORLD';
    SELECT pg_sleep(3);
    COMMIT;" >/dev/null
) &
FIRST_PID=$!
sleep 1

OUT="$(psql -X -q -At -v ON_ERROR_STOP=0 -c "BEGIN;
DO \$\$ DECLARE actual_day bigint; BEGIN
  SELECT current_day INTO actual_day FROM game_clock WHERE world_id='$WORLD' FOR UPDATE;
  IF actual_day <> $EXPECTED THEN
    RAISE EXCEPTION 'stale game clock: expected %, got %', $EXPECTED, actual_day;
  END IF;
  PERFORM set_config('app.user_id','$USER_ID',true);
  PERFORM set_config('app.reason','Вторая конкурентная операция',true);
  PERFORM set_config('app.calendar_clock_write','on',true);
  UPDATE game_clock SET current_day=$((EXPECTED + 2)),updated_by='$USER_ID' WHERE world_id='$WORLD';
END \$\$;
COMMIT;" 2>&1 || true)"
wait "$FIRST_PID"

if ! grep -q 'stale game clock' <<<"$OUT"; then
  echo "FAIL: the stale concurrent update was not rejected"
  echo "$OUT"
  exit 1
fi
CURRENT="$($P -c "SELECT current_day FROM game_clock WHERE world_id='$WORLD'")"
HISTORY="$($P -c "SELECT count(*) FROM game_clock_history WHERE world_id='$WORLD'")"
if [ "$CURRENT" != "$NEXT" ]; then
  echo "FAIL: current day is $CURRENT, expected $NEXT"
  exit 1
fi
if [ "$HISTORY" -ne "$((BEFORE_HISTORY + 1))" ]; then
  echo "FAIL: expected one committed history row"
  exit 1
fi

# Restore the disposable CI database clock to its initial day through the same guarded path.
$P -c "BEGIN;
  SELECT set_config('app.user_id','$USER_ID',true);
  SELECT set_config('app.reason','Возврат даты после race test',true);
  SELECT set_config('app.calendar_clock_write','on',true);
  UPDATE game_clock SET current_day=$EXPECTED,updated_by='$USER_ID' WHERE world_id='$WORLD';
  COMMIT;" >/dev/null
echo "PASS: stale GM clock update rejected; one winner and one history row"
