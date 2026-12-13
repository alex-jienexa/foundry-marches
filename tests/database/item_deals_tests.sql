-- Verify the Item deal schema and immutable history boundary.
DO $$
DECLARE
  table_to_check text;
  trigger_name text;
BEGIN
  FOREACH table_to_check IN ARRAY ARRAY[
    'item_deals',
    'item_deal_revisions',
    'item_deal_items',
    'item_deal_approvals',
    'item_deal_operations',
    'item_deal_audit',
    'item_deal_outbox'
  ] LOOP
    IF to_regclass('public.' || table_to_check) IS NULL THEN
      RAISE EXCEPTION 'Item deal table % is missing', table_to_check;
    END IF;
  END LOOP;

  FOREACH trigger_name IN ARRAY ARRAY[
    'item_deal_revisions_immutable',
    'item_deal_items_immutable',
    'item_deal_approvals_immutable',
    'item_deal_audit_immutable',
    'item_deal_item_target_guard'
  ] LOOP
    IF NOT EXISTS (
      SELECT 1
      FROM pg_trigger
      WHERE tgname = trigger_name
        AND NOT tgisinternal
        AND tgenabled <> 'D'
    ) THEN
      RAISE EXCEPTION 'Required immutable-history trigger % is missing or disabled', trigger_name;
    END IF;
  END LOOP;

  IF NOT EXISTS (
    SELECT 1
    FROM information_schema.columns
    WHERE table_schema = 'public'
      AND information_schema.columns.table_name = 'item_deal_items'
      AND column_name = 'target_character_id'
      AND is_nullable = 'YES'
  ) THEN
    RAISE EXCEPTION 'GM deal player offers must support a virtual recipient';
  END IF;

  IF has_table_privilege('foundry_api','item_deal_audit','UPDATE')
     OR has_table_privilege('foundry_api','item_deal_audit','DELETE') THEN
    RAISE EXCEPTION 'Item deal audit must remain append-only for foundry_api';
  END IF;
  IF NOT has_table_privilege('foundry_api','item_deal_outbox','INSERT')
     OR NOT has_table_privilege('foundry_api','item_deal_outbox','UPDATE') THEN
    RAISE EXCEPTION 'Item deal outbox privileges are incomplete';
  END IF;
END $$;
