-- Remove legacy broad DML grants from the runtime role.
-- Column-level UPDATE grants from migration 0002/0003 remain intact.
-- Safe to re-run and does not change application data.

REVOKE INSERT, UPDATE, DELETE
  ON TABLE characters, foundry_actors, inventory_items
  FROM foundry_api;

-- Audit history is append-only for the runtime application role.
REVOKE UPDATE, DELETE, TRUNCATE
  ON TABLE audit_log
  FROM foundry_api;

GRANT INSERT ON audit_log TO foundry_api;
GRANT USAGE, SELECT ON SEQUENCE audit_log_id_seq TO foundry_api;
