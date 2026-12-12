-- 0016: enforce the adventure lifecycle, keep immutable signup snapshots,
-- allow GM reservations before registration, and support an unknown schedule.
-- Forward-only; apply after 0002–0015. Safe to re-run.

BEGIN;

ALTER TABLE adventure_signups
  ADD COLUMN IF NOT EXISTS is_gm_reserved boolean NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS reserved_by_user_id uuid REFERENCES users(id);

DO $m0016$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conrelid = 'adventure_signups'::regclass
      AND conname = 'adventure_signups_gm_reservation_check'
  ) THEN
    ALTER TABLE adventure_signups
      ADD CONSTRAINT adventure_signups_gm_reservation_check
      CHECK (
        (is_gm_reserved AND reserved_by_user_id IS NOT NULL)
        OR (NOT is_gm_reserved AND reserved_by_user_id IS NULL)
      );
  END IF;
END
$m0016$;

CREATE TABLE IF NOT EXISTS adventure_events (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  adventure_id uuid NOT NULL REFERENCES adventures(id),
  event_kind text NOT NULL CHECK (event_kind IN
    ('created', 'updated', 'status_changed', 'schedule_changed', 'capacity_changed')),
  from_status text,
  to_status text,
  actor_user_id uuid REFERENCES users(id),
  reason text,
  old_value jsonb,
  new_value jsonb,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS adventure_events_history_idx
  ON adventure_events(adventure_id, created_at DESC, id DESC);
DROP TRIGGER IF EXISTS trg_adventure_events_append_only ON adventure_events;
CREATE TRIGGER trg_adventure_events_append_only
BEFORE UPDATE OR DELETE ON adventure_events
FOR EACH ROW EXECUTE FUNCTION forbid_mutation();

CREATE OR REPLACE FUNCTION log_adventure_change()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_kind text;
BEGIN
  IF TG_OP = 'INSERT' THEN
    INSERT INTO adventure_events(
      adventure_id, event_kind, to_status, actor_user_id, reason, new_value
    ) VALUES (
      NEW.id, 'created', NEW.status, COALESCE(app_user(), NEW.creator_user_id),
      app_reason(), to_jsonb(NEW)
    );
    RETURN NULL;
  END IF;

  IF (to_jsonb(OLD) - 'updated_at') = (to_jsonb(NEW) - 'updated_at') THEN
    RETURN NULL;
  END IF;

  IF OLD.status IS DISTINCT FROM NEW.status THEN
    v_kind := 'status_changed';
  ELSIF OLD.starts_at IS DISTINCT FROM NEW.starts_at
     OR OLD.duration_min IS DISTINCT FROM NEW.duration_min
     OR OLD.start_game_day IS DISTINCT FROM NEW.start_game_day
     OR OLD.end_game_day IS DISTINCT FROM NEW.end_game_day THEN
    v_kind := 'schedule_changed';
  ELSIF OLD.seats IS DISTINCT FROM NEW.seats
     OR OLD.min_level IS DISTINCT FROM NEW.min_level
     OR OLD.max_level IS DISTINCT FROM NEW.max_level THEN
    v_kind := 'capacity_changed';
  ELSE
    v_kind := 'updated';
  END IF;

  INSERT INTO adventure_events(
    adventure_id, event_kind, from_status, to_status, actor_user_id,
    reason, old_value, new_value
  ) VALUES (
    NEW.id, v_kind, OLD.status, NEW.status, app_user(),
    app_reason(), to_jsonb(OLD), to_jsonb(NEW)
  );
  RETURN NULL;
END
$$;

DROP TRIGGER IF EXISTS trg_log_adventure_change ON adventures;
CREATE TRIGGER trg_log_adventure_change
AFTER INSERT OR UPDATE ON adventures
FOR EACH ROW EXECUTE FUNCTION log_adventure_change();

CREATE OR REPLACE FUNCTION adventure_status_context_guard()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  IF NEW.status IS DISTINCT FROM OLD.status
     AND (
       NULLIF(current_setting('app.adventure_transition_id', true), '') IS DISTINCT FROM NEW.id::text
       OR app_user() IS NULL
     ) THEN
    RAISE EXCEPTION 'adventure status can only be changed through transition_adventure()'
      USING ERRCODE = 'insufficient_privilege';
  END IF;
  RETURN NEW;
END
$$;

DROP TRIGGER IF EXISTS trg_adventure_status_context ON adventures;
CREATE TRIGGER trg_adventure_status_context
BEFORE UPDATE OF status ON adventures
FOR EACH ROW EXECUTE FUNCTION adventure_status_context_guard();

-- Keep the generic state-transition trigger, but remove bypasses and the implicit
-- resurrection of cancelled adventures. A new readiness cancellation is a
-- registration_closed -> registration_open transition with an unknown schedule.
DELETE FROM state_transitions WHERE entity = 'adventure';
INSERT INTO state_transitions(entity, from_state, to_state) VALUES
  ('adventure', NULL, 'draft'),
  ('adventure', 'draft', 'pending_approval'),
  ('adventure', 'draft', 'cancelled'),
  ('adventure', 'pending_approval', 'approved'),
  ('adventure', 'pending_approval', 'draft'),
  ('adventure', 'pending_approval', 'cancelled'),
  ('adventure', 'approved', 'published'),
  ('adventure', 'approved', 'cancelled'),
  ('adventure', 'published', 'registration_open'),
  ('adventure', 'published', 'cancelled'),
  ('adventure', 'registration_open', 'registration_closed'),
  ('adventure', 'registration_open', 'running'),
  ('adventure', 'registration_open', 'cancelled'),
  ('adventure', 'registration_closed', 'registration_open'),
  ('adventure', 'registration_closed', 'running'),
  ('adventure', 'registration_closed', 'cancelled'),
  ('adventure', 'running', 'completed'),
  ('adventure', 'running', 'cancelled');

-- A signup's level is a snapshot. Later changes to the Actor level never
-- recalculate eligibility or silently rewrite the party composition.
CREATE OR REPLACE FUNCTION signup_guard()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
  a adventures%ROWTYPE;
  c characters%ROWTYPE;
  active text[] := ARRAY['pending_confirmation', 'confirmed', 'offered', 'queued'];
  occupying text[] := ARRAY['pending_confirmation', 'confirmed', 'offered'];
  cnt integer;
  allowed integer;
  used integer;
  lo smallint;
  hi smallint;
  spread integer;
  v_gm_reservation boolean := COALESCE(NULLIF(current_setting('app.adventure_gm_reservation', true), ''), 'off') = 'on';
  v_lifecycle boolean := COALESCE(NULLIF(current_setting('app.adventure_lifecycle_transition', true), ''), 'off') = 'on';
BEGIN
  SELECT * INTO a FROM adventures WHERE id = NEW.adventure_id FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'adventure % does not exist', NEW.adventure_id;
  END IF;
  SELECT * INTO c FROM characters WHERE id = NEW.character_id;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'character % does not exist', NEW.character_id;
  END IF;

  IF a.starts_at IS NOT NULL AND a.duration_min IS NOT NULL THEN
    NEW.during := tstzrange(a.starts_at, a.starts_at + make_interval(mins => a.duration_min), '[)');
  ELSE
    NEW.during := NULL;
  END IF;

  IF TG_OP = 'INSERT' THEN
    IF NEW.is_gm_reserved THEN
      IF NOT v_gm_reservation OR app_user() IS NULL THEN
        RAISE EXCEPTION 'GM reservation must use reserve_adventure_character()'
          USING ERRCODE = 'insufficient_privilege';
      END IF;
      NEW.reserved_by_user_id := app_user();
    ELSE
      NEW.reserved_by_user_id := NULL;
      IF a.status <> 'registration_open' THEN
        RAISE EXCEPTION 'adventure % is not open for player registration (status %)', a.id, a.status;
      END IF;
    END IF;
    NEW.level_at_signup := c.level;
  ELSE
    IF NEW.is_gm_reserved IS DISTINCT FROM OLD.is_gm_reserved
       OR NEW.reserved_by_user_id IS DISTINCT FROM OLD.reserved_by_user_id THEN
      RAISE EXCEPTION 'GM reservation metadata is immutable';
    END IF;
    IF NEW.level_at_signup IS DISTINCT FROM OLD.level_at_signup THEN
      RAISE EXCEPTION 'level_at_signup is an immutable snapshot';
    END IF;
  END IF;

  IF NOT (NEW.state = ANY(active)) THEN
    IF TG_OP = 'UPDATE' AND OLD.state IS DISTINCT FROM NEW.state
       AND a.status NOT IN ('registration_open', 'registration_closed')
       AND NOT v_lifecycle THEN
      RAISE EXCEPTION 'adventure % does not accept signup changes (status %)', a.id, a.status;
    END IF;
    RETURN NEW;
  END IF;

  IF TG_OP = 'UPDATE' AND OLD.state IS DISTINCT FROM NEW.state
     AND a.status NOT IN ('registration_open', 'registration_closed')
     AND NOT v_lifecycle THEN
    RAISE EXCEPTION 'adventure % does not accept signup changes (status %)', a.id, a.status;
  END IF;

  IF c.owner_user_id IS DISTINCT FROM NEW.user_id THEN
    RAISE EXCEPTION 'character % does not belong to user %', NEW.character_id, NEW.user_id
      USING ERRCODE = 'insufficient_privilege';
  END IF;
  IF c.status <> 'active' THEN
    RAISE EXCEPTION 'character % is not active', c.id;
  END IF;
  IF NEW.level_at_signup NOT BETWEEN a.min_level AND a.max_level THEN
    RAISE EXCEPTION 'signup level snapshot % is outside the adventure range %-%',
      NEW.level_at_signup, a.min_level, a.max_level;
  END IF;

  SELECT count(*) INTO cnt
  FROM adventure_signups
  WHERE adventure_id = NEW.adventure_id
    AND user_id = NEW.user_id
    AND state = ANY(active)
    AND id <> NEW.id;

  SELECT COALESCE((
    SELECT max_characters FROM adventure_multi_char_grants
    WHERE adventure_id = NEW.adventure_id AND user_id = NEW.user_id
  ), 1) INTO allowed;

  IF cnt + 1 > allowed THEN
    RAISE EXCEPTION 'user % may enter at most % character(s) in this adventure', NEW.user_id, allowed;
  END IF;

  IF NEW.state = ANY(occupying) THEN
    SELECT count(*), min(level_at_signup), max(level_at_signup)
      INTO used, lo, hi
    FROM adventure_signups
    WHERE adventure_id = NEW.adventure_id
      AND state = ANY(occupying)
      AND id <> NEW.id;

    IF used >= a.seats THEN
      RAISE EXCEPTION 'no free seats in adventure %', a.id;
    END IF;

    SELECT COALESCE((
      SELECT (value #>> '{}')::integer FROM campaign_settings
      WHERE key = 'max_party_level_spread'
    ), 2) INTO spread;

    lo := LEAST(COALESCE(lo, NEW.level_at_signup), NEW.level_at_signup);
    hi := GREATEST(COALESCE(hi, NEW.level_at_signup), NEW.level_at_signup);
    IF hi - lo > spread THEN
      RAISE EXCEPTION 'party level spread % would exceed the limit %', hi - lo, spread;
    END IF;
  END IF;
  RETURN NEW;
END
$$;

-- Capacity/range edits are checked against the captured signup level, not the
-- character's current Foundry level.
DROP TRIGGER IF EXISTS trg_signup_guard ON adventure_signups;
CREATE TRIGGER trg_signup_guard BEFORE INSERT OR UPDATE OF adventure_id, character_id, user_id, state, level_at_signup, is_gm_reserved, reserved_by_user_id
  ON adventure_signups FOR EACH ROW EXECUTE FUNCTION signup_guard();

CREATE OR REPLACE FUNCTION adventure_params_guard()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  IF NEW.seats < (
    SELECT count(*) FROM adventure_signups
    WHERE adventure_id = NEW.id
      AND state IN ('pending_confirmation', 'confirmed', 'offered')
  ) THEN
    RAISE EXCEPTION 'seats cannot be lower than the number of occupied seats';
  END IF;

  IF EXISTS (
    SELECT 1 FROM adventure_signups s
    WHERE s.adventure_id = NEW.id
      AND s.state IN ('pending_confirmation', 'confirmed', 'offered', 'queued')
      AND (s.level_at_signup < NEW.min_level OR s.level_at_signup > NEW.max_level)
  ) THEN
    RAISE EXCEPTION 'existing signup snapshots fall outside the new level range';
  END IF;
  RETURN NEW;
END
$$;

-- Unknown start date or unknown duration means no concrete time range.
-- Never invent a 240-minute duration when rescheduling.
CREATE OR REPLACE FUNCTION sync_signup_period()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
BEGIN
  IF NEW.starts_at IS DISTINCT FROM OLD.starts_at
     OR NEW.duration_min IS DISTINCT FROM OLD.duration_min THEN
    UPDATE adventure_signups
    SET during = CASE
      WHEN NEW.starts_at IS NULL OR NEW.duration_min IS NULL THEN NULL
      ELSE tstzrange(NEW.starts_at, NEW.starts_at + make_interval(mins => NEW.duration_min), '[)')
    END
    WHERE adventure_id = NEW.id;
  END IF;
  RETURN NEW;
END
$$;

UPDATE adventure_signups s
SET during = CASE
  WHEN a.starts_at IS NULL OR a.duration_min IS NULL THEN NULL
  ELSE tstzrange(a.starts_at, a.starts_at + make_interval(mins => a.duration_min), '[)')
END
FROM adventures a
WHERE a.id = s.adventure_id
  AND s.during IS DISTINCT FROM CASE
    WHEN a.starts_at IS NULL OR a.duration_min IS NULL THEN NULL
    ELSE tstzrange(a.starts_at, a.starts_at + make_interval(mins => a.duration_min), '[)')
  END;

DROP FUNCTION IF EXISTS recompute_signup_levels(uuid);

CREATE OR REPLACE FUNCTION transition_adventure(
  p_adventure_id uuid,
  p_target_status text
)
RETURNS text
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_current_status text;
  v_previous_transition text := current_setting('app.adventure_transition_id', true);
  v_previous_lifecycle text := current_setting('app.adventure_lifecycle_transition', true);
BEGIN
  IF app_user() IS NULL THEN
    RAISE EXCEPTION 'adventure transition requires app.user_id'
      USING ERRCODE = 'insufficient_privilege';
  END IF;

  SELECT status INTO v_current_status
  FROM adventures
  WHERE id = p_adventure_id
  FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'adventure % does not exist', p_adventure_id
      USING ERRCODE = 'no_data_found';
  END IF;

  IF v_current_status = p_target_status THEN
    RETURN v_current_status;
  END IF;

  IF p_target_status = 'cancelled' THEN
    PERFORM set_config('app.adventure_lifecycle_transition', 'on', true);
    UPDATE adventure_signups
    SET state = 'withdrawn', updated_at = now()
    WHERE adventure_id = p_adventure_id
      AND state IN ('pending_confirmation', 'confirmed', 'offered', 'queued');
  END IF;

  PERFORM set_config('app.adventure_transition_id', p_adventure_id::text, true);
  UPDATE adventures
  SET status = p_target_status, updated_at = now()
  WHERE id = p_adventure_id;

  PERFORM set_config('app.adventure_transition_id', COALESCE(v_previous_transition, ''), true);
  PERFORM set_config('app.adventure_lifecycle_transition', COALESCE(v_previous_lifecycle, ''), true);

  IF p_target_status = 'running' THEN
    INSERT INTO adventure_participants(adventure_id, character_id, level_at_start, attended)
    SELECT adventure_id, character_id, level_at_signup, true
    FROM adventure_signups
    WHERE adventure_id = p_adventure_id AND state = 'confirmed'
    ON CONFLICT (adventure_id, character_id) DO NOTHING;
  END IF;

  RETURN p_target_status;
EXCEPTION WHEN OTHERS THEN
  PERFORM set_config('app.adventure_transition_id', COALESCE(v_previous_transition, ''), true);
  PERFORM set_config('app.adventure_lifecycle_transition', COALESCE(v_previous_lifecycle, ''), true);
  RAISE;
END
$$;

CREATE OR REPLACE FUNCTION reserve_adventure_character(
  p_adventure_id uuid,
  p_character_id uuid
)
RETURNS uuid
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_status text;
  v_owner_id uuid;
  v_signup_id uuid;
  v_previous_reservation text := current_setting('app.adventure_gm_reservation', true);
BEGIN
  IF app_user() IS NULL THEN
    RAISE EXCEPTION 'GM reservation requires app.user_id'
      USING ERRCODE = 'insufficient_privilege';
  END IF;

  SELECT status INTO v_status
  FROM adventures WHERE id = p_adventure_id FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'adventure % does not exist', p_adventure_id
      USING ERRCODE = 'no_data_found';
  END IF;
  IF v_status IN ('running', 'completed', 'cancelled') THEN
    RAISE EXCEPTION 'cannot reserve a character for an adventure in status %', v_status;
  END IF;

  SELECT owner_user_id INTO v_owner_id
  FROM characters WHERE id = p_character_id;
  IF NOT FOUND OR v_owner_id IS NULL THEN
    RAISE EXCEPTION 'character % has no registered owner', p_character_id;
  END IF;

  PERFORM set_config('app.adventure_gm_reservation', 'on', true);
  INSERT INTO adventure_signups(
    adventure_id, character_id, user_id, state, is_gm_reserved, reserved_by_user_id,
    level_at_signup, decision_reason
  ) VALUES (
    p_adventure_id, p_character_id, v_owner_id, 'confirmed', true, app_user(),
    (SELECT level FROM characters WHERE id = p_character_id), app_reason()
  )
  RETURNING id INTO v_signup_id;

  PERFORM set_config('app.adventure_gm_reservation', COALESCE(v_previous_reservation, ''), true);
  RETURN v_signup_id;
EXCEPTION WHEN OTHERS THEN
  PERFORM set_config('app.adventure_gm_reservation', COALESCE(v_previous_reservation, ''), true);
  RAISE;
END
$$;

REVOKE ALL ON FUNCTION transition_adventure(uuid, text) FROM PUBLIC;
REVOKE ALL ON FUNCTION reserve_adventure_character(uuid, uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION transition_adventure(uuid, text) TO foundry_api;
GRANT EXECUTE ON FUNCTION reserve_adventure_character(uuid, uuid) TO foundry_api;

-- Status writes are available only through the SECURITY DEFINER transition function.
REVOKE INSERT, UPDATE, DELETE ON adventures FROM foundry_api;
GRANT SELECT ON adventures, adventure_events, adventure_signups,
  adventure_multi_char_grants, adventure_participants TO foundry_api;
GRANT INSERT (
  title, description, hook, creator_user_id, gm_user_id, campaign_id, world_id,
  starts_at, duration_min, meeting_place, region_id, map_id, target_q, target_r,
  target_wiki_page_id, min_level, max_level, seats, kind, constraints,
  foundry_scene_uuid, start_game_day, end_game_day, cancel_reason
) ON adventures TO foundry_api;
GRANT UPDATE (
  title, description, hook, gm_user_id, starts_at, duration_min, meeting_place,
  region_id, map_id, target_q, target_r, target_wiki_page_id, min_level, max_level,
  seats, kind, constraints, foundry_scene_uuid, start_game_day, end_game_day,
  cancel_reason, updated_at
) ON adventures TO foundry_api;

REVOKE INSERT, UPDATE, DELETE ON adventure_signups FROM foundry_api;
REVOKE INSERT, UPDATE, DELETE, TRUNCATE ON adventure_events FROM PUBLIC, foundry_api;
GRANT SELECT ON adventure_events TO foundry_api;

REVOKE UPDATE, DELETE ON adventure_events FROM PUBLIC, foundry_api;
GRANT USAGE, SELECT ON SEQUENCE audit_log_id_seq TO foundry_api;

COMMIT;
