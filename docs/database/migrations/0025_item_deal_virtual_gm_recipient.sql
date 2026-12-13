-- 0025: allow a player-side GM deal offer to have no Actor recipient.
-- The target remains required for exchange lines and GM catalogue grants.
BEGIN;

ALTER TABLE item_deal_items
  ALTER COLUMN target_character_id DROP NOT NULL;

CREATE OR REPLACE FUNCTION validate_item_deal_item_target()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
  deal_mode text;
BEGIN
  SELECT mode INTO deal_mode
  FROM item_deals
  WHERE id = NEW.deal_id;

  IF deal_mode = 'exchange' AND NEW.target_character_id IS NULL THEN
    RAISE EXCEPTION 'exchange Item lines require a target character';
  END IF;

  IF deal_mode = 'gm' AND NEW.source_side = 'gm' AND NEW.target_character_id IS NULL THEN
    RAISE EXCEPTION 'GM catalogue grants require a target character';
  END IF;

  IF deal_mode = 'gm' AND NEW.source_side = 'player' AND NEW.target_character_id IS NOT NULL THEN
    RAISE EXCEPTION 'player-to-GM Item offers must not target an Actor';
  END IF;

  IF deal_mode = 'gm' AND NEW.source_side NOT IN ('gm', 'player') THEN
    RAISE EXCEPTION 'invalid side for GM Item deal';
  END IF;

  RETURN NEW;
END;
$$;

CREATE TRIGGER item_deal_item_target_guard
  BEFORE INSERT ON item_deal_items
  FOR EACH ROW EXECUTE FUNCTION validate_item_deal_item_target();

REVOKE ALL ON FUNCTION validate_item_deal_item_target() FROM PUBLIC, foundry_api;

COMMIT;
