-- 0019: safe GM controls for adventure waitlists and active capacity.
-- All signup mutations remain behind SECURITY DEFINER functions.

BEGIN;

CREATE OR REPLACE FUNCTION reorder_adventure_signup(
  p_adventure_id uuid,
  p_signup_id uuid,
  p_position integer
)
RETURNS integer
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_count integer;
  v_current_position integer;
BEGIN
  IF app_user() IS NULL THEN
    RAISE EXCEPTION 'queue reorder requires app.user_id'
      USING ERRCODE = 'insufficient_privilege';
  END IF;

  PERFORM 1 FROM adventures WHERE id = p_adventure_id FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'adventure not found' USING ERRCODE = 'no_data_found';
  END IF;

  SELECT count(*)::integer INTO v_count
  FROM adventure_signups
  WHERE adventure_id = p_adventure_id AND state = 'queued';

  PERFORM 1 FROM adventure_signups
  WHERE adventure_id = p_adventure_id AND state = 'queued'
  FOR UPDATE;

  SELECT position INTO v_current_position
  FROM (
    SELECT id, row_number() OVER (ORDER BY manual_order NULLS LAST, queued_at, id)::integer AS position
    FROM adventure_signups
    WHERE adventure_id = p_adventure_id AND state = 'queued'
  ) queued
  WHERE id = p_signup_id;

  IF v_current_position IS NULL THEN
    RAISE EXCEPTION 'signup is not in the adventure waitlist'
      USING ERRCODE = 'check_violation';
  END IF;
  IF p_position < 1 OR p_position > v_count THEN
    RAISE EXCEPTION 'queue position must be between 1 and %', v_count
      USING ERRCODE = 'check_violation';
  END IF;

  WITH ordered AS (
    SELECT id,
           row_number() OVER (ORDER BY manual_order NULLS LAST, queued_at, id)::integer AS old_position
    FROM adventure_signups
    WHERE adventure_id = p_adventure_id AND state = 'queued'
  ),
  target AS (
    SELECT old_position FROM ordered WHERE id = p_signup_id
  ),
  reordered AS (
    SELECT ordered.id,
      CASE
        WHEN ordered.id = p_signup_id THEN p_position
        WHEN p_position < target.old_position
          AND ordered.old_position >= p_position
          AND ordered.old_position < target.old_position THEN ordered.old_position + 1
        WHEN p_position > target.old_position
          AND ordered.old_position > target.old_position
          AND ordered.old_position <= p_position THEN ordered.old_position - 1
        ELSE ordered.old_position
      END AS new_position
    FROM ordered CROSS JOIN target
  )
  UPDATE adventure_signups s
  SET manual_order = reordered.new_position, updated_at = now()
  FROM reordered
  WHERE s.id = reordered.id;

  INSERT INTO audit_log(actor_user_id, actor_kind, action, entity_type, entity_id, new_value)
  VALUES (app_user(), 'user', 'adventure.signup.reordered', 'adventure', p_adventure_id,
          jsonb_build_object('signup_id', p_signup_id, 'position', p_position));

  RETURN p_position;
END
$$;

CREATE OR REPLACE FUNCTION remove_adventure_signup(
  p_signup_id uuid,
  p_reason text
)
RETURNS text
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_adventure_id uuid;
  v_state text;
BEGIN
  IF app_user() IS NULL THEN
    RAISE EXCEPTION 'GM signup removal requires app.user_id'
      USING ERRCODE = 'insufficient_privilege';
  END IF;
  IF NULLIF(btrim(p_reason), '') IS NULL OR length(p_reason) > 300 THEN
    RAISE EXCEPTION 'removal reason is required and must be at most 300 characters'
      USING ERRCODE = 'check_violation';
  END IF;

  SELECT adventure_id INTO v_adventure_id
  FROM adventure_signups WHERE id = p_signup_id;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'signup not found' USING ERRCODE = 'no_data_found';
  END IF;
  PERFORM 1 FROM adventures WHERE id = v_adventure_id FOR UPDATE;

  SELECT state INTO v_state
  FROM adventure_signups
  WHERE id = p_signup_id AND adventure_id = v_adventure_id
  FOR UPDATE;
  IF v_state NOT IN ('queued', 'offered') THEN
    RAISE EXCEPTION 'GM may remove only queued or offered signups; current state is %', v_state
      USING ERRCODE = 'check_violation';
  END IF;

  UPDATE adventure_signups
  SET state = 'removed', decided_by = app_user(),
      decision_reason = left(btrim(p_reason), 300),
      offer_expires_at = NULL, updated_at = now()
  WHERE id = p_signup_id;

  INSERT INTO audit_log(actor_user_id, actor_kind, action, entity_type, entity_id, new_value)
  VALUES (app_user(), 'user', 'adventure.signup.removed', 'adventure', v_adventure_id,
          jsonb_build_object('signup_id', p_signup_id, 'previous_state', v_state, 'reason', p_reason));

  PERFORM advance_adventure_signup_queue(v_adventure_id);
  RETURN 'removed';
END
$$;

REVOKE ALL ON FUNCTION reorder_adventure_signup(uuid, uuid, integer) FROM PUBLIC;
REVOKE ALL ON FUNCTION remove_adventure_signup(uuid, text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION reorder_adventure_signup(uuid, uuid, integer) TO foundry_api;
GRANT EXECUTE ON FUNCTION remove_adventure_signup(uuid, text) TO foundry_api;

COMMIT;
