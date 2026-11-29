-- Preserve the last player owner when an application character becomes an NPC
-- and is later reassigned to a player.

CREATE OR REPLACE FUNCTION character_transfer_guard() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.owner_user_id IS DISTINCT FROM OLD.owner_user_id THEN
    IF EXISTS (SELECT 1 FROM adventure_signups WHERE character_id = NEW.id
                AND state IN ('pending_confirmation', 'confirmed', 'offered', 'queued')) THEN
      RAISE EXCEPTION 'character % has open signups; withdraw them before the transfer', NEW.id;
    END IF;
    IF EXISTS (SELECT 1 FROM expedition_members WHERE character_id = NEW.id AND left_at IS NULL) THEN
      RAISE EXCEPTION 'character % is on an expedition', NEW.id;
    END IF;
    NEW.former_owner_user_id := COALESCE(OLD.owner_user_id, OLD.former_owner_user_id);
    INSERT INTO character_transfers (character_id, from_user_id, to_user_id, transferred_by, reason)
    VALUES (NEW.id, COALESCE(OLD.owner_user_id, OLD.former_owner_user_id), NEW.owner_user_id,
            NULLIF(current_setting('app.user_id', true), '')::uuid,
            NULLIF(current_setting('app.reason', true), ''));
  END IF;
  RETURN NEW;
END $$;
