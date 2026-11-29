-- Remove legacy broad DML grants from the runtime role.
-- Re-apply only the column-level writes needed by Foundry sync and Actor linking.
-- Safe to re-run and does not change application data.

REVOKE INSERT, UPDATE, DELETE
  ON TABLE characters, foundry_actors, inventory_items
  FROM foundry_api;

-- Audit history is append-only for the runtime application role.
REVOKE UPDATE, DELETE, TRUNCATE
  ON TABLE audit_log
  FROM foundry_api;

-- The sync service mirrors only Foundry-owned columns. Owner/status/link metadata
-- is also granted narrowly so character-link and approval flows continue.
GRANT INSERT (id, name, portrait_url, ancestry, heritage, background, class, level, xp,
  hp_current, hp_max, attributes, skills) ON characters TO foundry_api;
GRANT UPDATE (owner_user_id, status, updated_at, name, portrait_url, ancestry, heritage,
  background, class, level, xp, hp_current, hp_max, attributes, skills)
  ON characters TO foundry_api;

GRANT INSERT (world_id, actor_uuid, snapshot, snapshot_hash, last_synced_at)
  ON foundry_actors TO foundry_api;
GRANT UPDATE (character_id, linked_at, owner_confirmed_at, updated_at,
  snapshot, snapshot_hash, last_synced_at) ON foundry_actors TO foundry_api;

GRANT INSERT (character_id, foundry_item_id, name, quantity, state)
  ON inventory_items TO foundry_api;
GRANT UPDATE (name, quantity, state) ON inventory_items TO foundry_api;
GRANT DELETE ON inventory_items TO foundry_api;

GRANT INSERT ON audit_log TO foundry_api;
GRANT USAGE, SELECT ON SEQUENCE audit_log_id_seq TO foundry_api;
