#!/usr/bin/env bash
# PostgreSQL regression tests for GM undo and concurrent character reconnect.
# Run only against an isolated *_test database after schema.sql and migrations 0002-0009.
set -euo pipefail

P="psql -X -q -At -v ON_ERROR_STOP=1"
FAILS=0
check() {
  if [[ "$2" == "$3" ]]; then
    echo "PASS $1"
  else
    echo "FAIL $1 (expected '$3', got '$2')"
    FAILS=$((FAILS + 1))
  fi
}
uid() { $P -c "SELECT gen_random_uuid()"; }

DB_NAME=$($P -c "SELECT current_database()")
if [[ "$DB_NAME" != *_test ]]; then
  echo "Refusing to run character-connect race tests against database '$DB_NAME' (expected *_test)" >&2
  exit 2
fi
DEADLOCKS_BEFORE=$($P -c "SELECT deadlocks FROM pg_stat_database WHERE datname = current_database()")

# Verify that the state-machine exception is transaction-local and specific.
U=$(uid)
C=$(uid)
$P -c "INSERT INTO users(id, display_name) VALUES ('$U', 'character-undo-transition-test')"
$P -c "INSERT INTO characters(id, owner_user_id, name, status) VALUES ('$C', '$U', 'undo-transition-test', 'draft')"
$P -c "UPDATE characters SET status = 'pending_approval' WHERE id = '$C'"
$P -c "UPDATE characters SET status = 'active' WHERE id = '$C'"
OUT=$($P -c "UPDATE characters SET status = 'draft' WHERE id = '$C'" 2>&1 || true)
check "ordinary active-to-draft transition remains forbidden" "$(grep -c 'illegal character transition: active -> draft' <<<"$OUT" || true)" "1"
OUT=$($P -c "BEGIN; SELECT set_config('app.character_link_undo', 'on', true); UPDATE characters SET status = 'draft' WHERE id = '$C'; COMMIT;" 2>&1 || true)
check "undo marker without the audited reason is rejected" "$(grep -c 'illegal character transition: active -> draft' <<<"$OUT" || true)" "1"
$P -c "BEGIN; SELECT set_config('app.reason', 'GM reversed a self-service Foundry character connection', true), set_config('app.character_link_undo', 'on', true); UPDATE characters SET status = 'draft' WHERE id = '$C'; COMMIT;"
check "audited GM undo context permits active-to-draft" "$($P -c "SELECT status FROM characters WHERE id = '$C'")" "draft"

fixture() {
  local suffix="$1"
  TEST_USER=$(uid)
  TEST_GM=$(uid)
  TEST_WORLD=$(uid)
  TEST_CHARACTER=$(uid)
  TEST_ACTION=$(uid)
  TEST_ACTOR="Actor.character-connect-$suffix-$(uid)"
  $P -c "INSERT INTO users(id, display_name) VALUES ('$TEST_USER', 'connect-player-$suffix'), ('$TEST_GM', 'connect-gm-$suffix')"
  $P -c "INSERT INTO foundry_worlds(id, name, relay_url, relay_client_id, key_secret_ref) VALUES ('$TEST_WORLD', 'connect-race-$suffix', 'https://relay.invalid', 'connect-race-$suffix', 'test-only')"
  $P -c "INSERT INTO characters(id, owner_user_id, name, status) VALUES ('$TEST_CHARACTER', '$TEST_USER', 'connect-race-$suffix', 'draft')"
  $P -c "INSERT INTO foundry_actors(world_id, actor_uuid, snapshot) VALUES ('$TEST_WORLD', '$TEST_ACTOR', '{\"type\":\"character\"}'::jsonb)"
  $P -c "INSERT INTO character_link_actions(id, world_id, actor_uuid, character_id, owner_user_id, linked_by_user_id, review_decision, reviewed_at, reviewed_by_user_id) VALUES ('$TEST_ACTION', '$TEST_WORLD', '$TEST_ACTOR', '$TEST_CHARACTER', '$TEST_USER', '$TEST_USER', 'rejected', now(), '$TEST_GM')"
}

# Race 1: idempotent GM review holds action and Character locks while the
# player retries the rejected draft. Both paths use Character -> Actor locks.
fixture "review"
(
  $P -c "BEGIN; SELECT id FROM character_link_actions WHERE id = '$TEST_ACTION' FOR UPDATE; SELECT id FROM characters WHERE id = '$TEST_CHARACTER' FOR UPDATE; SELECT pg_sleep(2); COMMIT;" >/dev/null
) &
REVIEW_PID=$!
sleep 0.4
$P -c "BEGIN;
SELECT c.id FROM character_link_actions cla JOIN characters c ON c.id = cla.character_id
WHERE cla.world_id = '$TEST_WORLD' AND cla.actor_uuid = '$TEST_ACTOR' AND cla.owner_user_id = '$TEST_USER'
  AND cla.state = 'linked' AND cla.review_decision = 'rejected' AND c.owner_user_id = '$TEST_USER' AND c.status = 'draft'
ORDER BY cla.created_at DESC LIMIT 1;
SELECT id FROM characters WHERE id = '$TEST_CHARACTER' AND owner_user_id = '$TEST_USER' AND status = 'draft' FOR UPDATE;
SELECT character_id FROM foundry_actors WHERE world_id = '$TEST_WORLD' AND actor_uuid = '$TEST_ACTOR'
  AND character_id IS NULL AND snapshot->>'type' = 'character' FOR UPDATE;
UPDATE characters SET status = 'pending_approval' WHERE id = '$TEST_CHARACTER' AND status = 'draft';
UPDATE foundry_actors SET character_id = '$TEST_CHARACTER', owner_confirmed_at = clock_timestamp()
WHERE world_id = '$TEST_WORLD' AND actor_uuid = '$TEST_ACTOR' AND character_id IS NULL;
INSERT INTO character_link_actions(world_id, actor_uuid, character_id, owner_user_id, linked_by_user_id)
VALUES ('$TEST_WORLD', '$TEST_ACTOR', '$TEST_CHARACTER', '$TEST_USER', '$TEST_USER');
COMMIT;" >/dev/null
wait "$REVIEW_PID"
check "GM review + reconnect retains one character" "$($P -c "SELECT count(DISTINCT c.id) FROM characters c JOIN character_link_actions a ON a.character_id = c.id WHERE a.actor_uuid = '$TEST_ACTOR'")" "1"
check "GM review + reconnect has one current pending action" "$($P -c "SELECT count(*) FROM character_link_actions WHERE actor_uuid = '$TEST_ACTOR' AND state = 'linked' AND review_decision IS NULL")" "1"
check "GM review + reconnect keeps the Actor on the reused draft" "$($P -c "SELECT count(*) FROM foundry_actors WHERE world_id = '$TEST_WORLD' AND actor_uuid = '$TEST_ACTOR' AND character_id = '$TEST_CHARACTER'")" "1"

# Race 2: two reconnects discover the same rejected draft. After the first
# commits, PostgreSQL rechecks the second FOR UPDATE predicate and returns no row.
fixture "double"
(
  $P -c "BEGIN;
SELECT id FROM characters WHERE id = '$TEST_CHARACTER' AND owner_user_id = '$TEST_USER' AND status = 'draft' FOR UPDATE;
SELECT character_id FROM foundry_actors WHERE world_id = '$TEST_WORLD' AND actor_uuid = '$TEST_ACTOR' AND character_id IS NULL FOR UPDATE;
UPDATE characters SET status = 'pending_approval' WHERE id = '$TEST_CHARACTER' AND status = 'draft';
UPDATE foundry_actors SET character_id = '$TEST_CHARACTER', owner_confirmed_at = clock_timestamp()
WHERE world_id = '$TEST_WORLD' AND actor_uuid = '$TEST_ACTOR' AND character_id IS NULL;
INSERT INTO character_link_actions(world_id, actor_uuid, character_id, owner_user_id, linked_by_user_id)
VALUES ('$TEST_WORLD', '$TEST_ACTOR', '$TEST_CHARACTER', '$TEST_USER', '$TEST_USER');
SELECT pg_sleep(2);
COMMIT;" >/dev/null
) &
FIRST_PID=$!
sleep 0.4
CANDIDATE=$($P -c "SELECT c.id FROM character_link_actions cla JOIN characters c ON c.id = cla.character_id WHERE cla.world_id = '$TEST_WORLD' AND cla.actor_uuid = '$TEST_ACTOR' AND cla.owner_user_id = '$TEST_USER' AND cla.review_decision = 'rejected' AND c.status = 'draft' ORDER BY cla.created_at DESC LIMIT 1")
SECOND_RESULT=$($P -c "BEGIN; SELECT id FROM characters WHERE id = '$CANDIDATE' AND owner_user_id = '$TEST_USER' AND status = 'draft' FOR UPDATE; COMMIT;" 2>&1)
wait "$FIRST_PID"
check "second concurrent reconnect obtains no stale draft row" "$(grep -c "$CANDIDATE" <<<"$SECOND_RESULT" || true)" "0"
check "concurrent reconnect retains one character" "$($P -c "SELECT count(DISTINCT c.id) FROM characters c JOIN character_link_actions a ON a.character_id = c.id WHERE a.actor_uuid = '$TEST_ACTOR'")" "1"
check "concurrent reconnect creates one current action" "$($P -c "SELECT count(*) FROM character_link_actions WHERE actor_uuid = '$TEST_ACTOR' AND state = 'linked' AND review_decision IS NULL")" "1"
check "concurrent reconnect creates one Actor link" "$($P -c "SELECT count(*) FROM foundry_actors WHERE world_id = '$TEST_WORLD' AND actor_uuid = '$TEST_ACTOR' AND character_id = '$TEST_CHARACTER'")" "1"

DEADLOCKS_AFTER=$($P -c "SELECT deadlocks FROM pg_stat_database WHERE datname = current_database()")
check "character-connect/review races produce no PostgreSQL deadlocks" "$((DEADLOCKS_AFTER - DEADLOCKS_BEFORE))" "0"

echo "----"
if [[ "$FAILS" -eq 0 ]]; then
  echo "all character-connect PostgreSQL race checks passed"
else
  echo "$FAILS character-connect PostgreSQL race check(s) FAILED"
fi
exit "$FAILS"
