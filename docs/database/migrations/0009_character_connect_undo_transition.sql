-- Permit the narrowly scoped GM undo of an approved self-service character link.
-- The exception is transaction-local and requires the dedicated undo reason.

CREATE OR REPLACE FUNCTION enforce_state_transition() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE old_s text; new_s text;
BEGIN
  new_s := to_jsonb(NEW) ->> TG_ARGV[1];
  IF TG_OP = 'INSERT' THEN
    old_s := NULL;
  ELSE
    old_s := to_jsonb(OLD) ->> TG_ARGV[1];
    IF old_s IS NOT DISTINCT FROM new_s THEN RETURN NEW; END IF;
  END IF;

  IF TG_ARGV[0] = 'character'
     AND TG_OP = 'UPDATE'
     AND old_s = 'active'
     AND new_s = 'draft'
     AND current_setting('app.character_link_undo', true) = 'on'
     AND current_setting('app.reason', true) = 'GM reversed a self-service Foundry character connection' THEN
    RETURN NEW;
  END IF;

  IF NOT EXISTS (SELECT 1 FROM state_transitions
                  WHERE entity = TG_ARGV[0] AND from_state IS NOT DISTINCT FROM old_s AND to_state = new_s) THEN
    RAISE EXCEPTION 'illegal % transition: % -> %', TG_ARGV[0], COALESCE(old_s, '(new)'), new_s
      USING ERRCODE = 'check_violation';
  END IF;
  RETURN NEW;
END $$;

COMMENT ON FUNCTION enforce_state_transition() IS
  'Enforces state_transitions; allows active-to-draft only inside the audited GM self-connect undo transaction.';
