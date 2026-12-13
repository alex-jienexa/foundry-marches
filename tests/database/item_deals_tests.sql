-- Verify the Item deal schema and runtime privilege boundary.
DO $$
BEGIN
  IF to_regclass('public.item_deals') IS NULL OR to_regclass('public.item_deal_revisions') IS NULL OR to_regclass('public.item_deal_items') IS NULL OR to_regclass('public.item_deal_approvals') IS NULL OR to_regclass('public.item_deal_operations') IS NULL OR to_regclass('public.item_deal_audit') IS NULL OR to_regclass('public.item_deal_outbox') IS NULL THEN
    RAISE EXCEPTION 'Item deal migration did not create all required tables';
  END IF;
  IF has_table_privilege('foundry_api','item_deal_audit','UPDATE') OR has_table_privilege('foundry_api','item_deal_audit','DELETE') THEN
    RAISE EXCEPTION 'Item deal audit must remain append-only for foundry_api';
  END IF;
  IF NOT has_table_privilege('foundry_api','item_deal_outbox','INSERT') OR NOT has_table_privilege('foundry_api','item_deal_outbox','UPDATE') THEN
    RAISE EXCEPTION 'Item deal outbox privileges are incomplete';
  END IF;
END $$;
