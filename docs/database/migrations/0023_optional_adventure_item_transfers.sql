-- 0023: allow GM item grants/transfers that are not tied to an adventure.
BEGIN;

ALTER TABLE adventure_reward_operations
  ALTER COLUMN adventure_id DROP NOT NULL;

COMMENT ON COLUMN adventure_reward_operations.adventure_id IS
  'NULL for ordinary GM item grants/transfers; populated for rewards tied to an adventure.';

COMMIT;
