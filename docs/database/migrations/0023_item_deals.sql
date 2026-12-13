-- 0023: revisioned Item deals, approvals, per-operation ledger and admin outbox.
BEGIN;

CREATE TABLE IF NOT EXISTS item_deals (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  mode text NOT NULL CHECK (mode IN ('exchange','gm')),
  adventure_id uuid REFERENCES adventures(id),
  initiator_user_id uuid NOT NULL REFERENCES users(id),
  player_user_id uuid NOT NULL REFERENCES users(id),
  counterparty_user_id uuid REFERENCES users(id),
  player_character_id uuid NOT NULL REFERENCES characters(id),
  counterparty_character_id uuid REFERENCES characters(id),
  revision integer NOT NULL DEFAULT 1 CHECK (revision > 0),
  status text NOT NULL DEFAULT 'negotiating'
    CHECK (status IN ('negotiating','agreed','processing','completed','rejected','cancelled','expired','needs_review')),
  expires_at timestamptz NOT NULL DEFAULT now() + interval '7 days',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CHECK ((mode = 'exchange' AND counterparty_user_id IS NOT NULL AND counterparty_character_id IS NOT NULL)
      OR (mode = 'gm' AND counterparty_user_id IS NULL AND counterparty_character_id IS NULL))
);

CREATE TABLE IF NOT EXISTS item_deal_revisions (
  deal_id uuid NOT NULL REFERENCES item_deals(id) ON DELETE RESTRICT,
  revision integer NOT NULL,
  proposer_user_id uuid NOT NULL REFERENCES users(id),
  snapshot jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (deal_id, revision)
);

CREATE TABLE IF NOT EXISTS item_deal_items (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  deal_id uuid NOT NULL REFERENCES item_deals(id) ON DELETE RESTRICT,
  revision integer NOT NULL,
  source_side text NOT NULL CHECK (source_side IN ('player','counterparty','gm')),
  source_character_id uuid REFERENCES characters(id),
  target_character_id uuid NOT NULL REFERENCES characters(id),
  item_uuid text NOT NULL CHECK (length(item_uuid) BETWEEN 1 AND 512),
  item_name text NOT NULL CHECK (length(item_name) BETWEEN 1 AND 256),
  quantity integer NOT NULL CHECK (quantity BETWEEN 1 AND 999),
  source_kind text NOT NULL CHECK (source_kind IN ('actor','catalog')),
  created_at timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (deal_id, revision) REFERENCES item_deal_revisions(deal_id, revision) ON DELETE RESTRICT,
  CHECK ((source_kind = 'actor' AND source_character_id IS NOT NULL AND item_uuid LIKE 'Actor.%')
      OR (source_kind = 'catalog' AND source_character_id IS NULL AND (item_uuid LIKE 'Compendium.%' OR item_uuid LIKE 'Item.%')))
);

CREATE TABLE IF NOT EXISTS item_deal_approvals (
  deal_id uuid NOT NULL REFERENCES item_deals(id) ON DELETE RESTRICT,
  revision integer NOT NULL,
  user_id uuid NOT NULL REFERENCES users(id),
  approved_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (deal_id, revision, user_id),
  FOREIGN KEY (deal_id, revision) REFERENCES item_deal_revisions(deal_id, revision) ON DELETE RESTRICT
);

CREATE TABLE IF NOT EXISTS item_deal_operations (
  operation_id uuid PRIMARY KEY,
  deal_id uuid NOT NULL REFERENCES item_deals(id) ON DELETE RESTRICT,
  revision integer NOT NULL,
  line_id uuid NOT NULL REFERENCES item_deal_items(id) ON DELETE RESTRICT,
  status text NOT NULL CHECK (status IN ('pending','processing','delivered','needs_review')),
  result jsonb NOT NULL DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (deal_id, revision, line_id)
);

CREATE TABLE IF NOT EXISTS item_deal_audit (
  id bigserial PRIMARY KEY,
  deal_id uuid NOT NULL REFERENCES item_deals(id) ON DELETE RESTRICT,
  revision integer NOT NULL,
  event_type text NOT NULL,
  actor_user_id uuid REFERENCES users(id),
  payload jsonb NOT NULL DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS item_deal_outbox (
  id bigserial PRIMARY KEY,
  deal_id uuid NOT NULL REFERENCES item_deals(id) ON DELETE RESTRICT,
  revision integer NOT NULL,
  event_type text NOT NULL,
  payload jsonb NOT NULL,
  status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','processing','delivered','failed')),
  attempts integer NOT NULL DEFAULT 0,
  available_at timestamptz NOT NULL DEFAULT now(),
  created_at timestamptz NOT NULL DEFAULT now(),
  delivered_at timestamptz
);

CREATE INDEX IF NOT EXISTS item_deals_player_idx ON item_deals(player_user_id, updated_at DESC);
CREATE INDEX IF NOT EXISTS item_deals_counterparty_idx ON item_deals(counterparty_user_id, updated_at DESC);
CREATE INDEX IF NOT EXISTS item_deal_outbox_pending_idx ON item_deal_outbox(status, available_at, id);

REVOKE ALL ON item_deals, item_deal_revisions, item_deal_items, item_deal_approvals,
  item_deal_operations, item_deal_audit, item_deal_outbox FROM PUBLIC, foundry_api;
GRANT SELECT, INSERT, UPDATE ON item_deals, item_deal_revisions, item_deal_items,
  item_deal_approvals, item_deal_operations, item_deal_outbox TO foundry_api;
GRANT SELECT, INSERT ON item_deal_audit TO foundry_api;
GRANT USAGE, SELECT ON SEQUENCE item_deal_audit_id_seq TO foundry_api;

COMMIT;
