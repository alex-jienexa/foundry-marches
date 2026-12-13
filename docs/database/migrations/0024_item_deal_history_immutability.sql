-- 0024: make negotiated deal history immutable at the database boundary.
-- Existing application flows append a new revision; they never edit prior rows.
BEGIN;

CREATE OR REPLACE FUNCTION reject_item_deal_history_mutation()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  RAISE EXCEPTION 'item deal history is append-only: % is not permitted on %',
    TG_OP, TG_TABLE_NAME
    USING ERRCODE = '55000';
END;
$$;

CREATE TRIGGER item_deal_revisions_immutable
  BEFORE UPDATE OR DELETE ON item_deal_revisions
  FOR EACH ROW EXECUTE FUNCTION reject_item_deal_history_mutation();

CREATE TRIGGER item_deal_items_immutable
  BEFORE UPDATE OR DELETE ON item_deal_items
  FOR EACH ROW EXECUTE FUNCTION reject_item_deal_history_mutation();

CREATE TRIGGER item_deal_approvals_immutable
  BEFORE UPDATE OR DELETE ON item_deal_approvals
  FOR EACH ROW EXECUTE FUNCTION reject_item_deal_history_mutation();

CREATE TRIGGER item_deal_audit_immutable
  BEFORE UPDATE OR DELETE ON item_deal_audit
  FOR EACH ROW EXECUTE FUNCTION reject_item_deal_history_mutation();

REVOKE ALL ON FUNCTION reject_item_deal_history_mutation() FROM PUBLIC, foundry_api;

COMMIT;
