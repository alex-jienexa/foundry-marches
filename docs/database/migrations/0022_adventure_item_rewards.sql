-- 0022: append-only audit context and idempotent application ledger for adventure Item rewards.
BEGIN;

CREATE TABLE IF NOT EXISTS adventure_reward_operations (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  operation_id uuid NOT NULL UNIQUE,
  adventure_id uuid NOT NULL REFERENCES adventures(id),
  target_character_id uuid NOT NULL REFERENCES characters(id),
  source_character_id uuid REFERENCES characters(id),
  target_actor_uuid text NOT NULL,
  source_actor_uuid text,
  item_uuid text NOT NULL,
  item_name text NOT NULL,
  quantity integer NOT NULL CHECK (quantity BETWEEN 1 AND 999),
  initiated_by uuid NOT NULL REFERENCES users(id),
  status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','pending','processing','delivered','failed','needs_review')),
  result jsonb NOT NULL DEFAULT '{}',
  error_message text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CHECK (source_character_id IS NULL OR source_character_id <> target_character_id),
  CHECK ((source_character_id IS NULL) = (source_actor_uuid IS NULL))
);

CREATE INDEX IF NOT EXISTS adventure_reward_operations_adventure_idx
  ON adventure_reward_operations (adventure_id, created_at DESC);
CREATE INDEX IF NOT EXISTS adventure_reward_operations_target_idx
  ON adventure_reward_operations (target_character_id, created_at DESC);

REVOKE ALL ON adventure_reward_operations FROM PUBLIC, foundry_api;
GRANT SELECT, INSERT, UPDATE ON adventure_reward_operations TO foundry_api;

COMMIT;
