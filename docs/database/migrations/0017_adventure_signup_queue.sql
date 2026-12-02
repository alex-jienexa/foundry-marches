-- TASK-005 parts C/D: player signups, waitlist offers and expiry.
-- Forward-only and safe to re-run. Runtime writes go through narrow functions.

BEGIN;

INSERT INTO permissions(key, description)
VALUES ('adventures.signup', 'View published adventures and manage own signups')
ON CONFLICT (key) DO NOTHING;

INSERT INTO role_permissions(role_id, permission_key)
SELECT r.id, 'adventures.signup'
FROM roles r
WHERE r.key IN ('player', 'gm', 'admin', 'owner')
ON CONFLICT DO NOTHING;

CREATE OR REPLACE FUNCTION advance_adventure_signup_queue(p_adventure_id uuid)
RETURNS integer
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_adventure adventures%ROWTYPE;
  v_signup adventure_signups%ROWTYPE;
  v_occupied integer;
  v_ttl integer;
  v_offered integer := 0;
  v_skipped uuid[] := ARRAY[]::uuid[];
BEGIN
  SELECT * INTO v_adventure
  FROM adventures WHERE id = p_adventure_id FOR UPDATE;
  IF NOT FOUND OR v_adventure.status NOT IN ('registration_open', 'registration_closed') THEN
    RETURN 0;
  END IF;

  SELECT count(*) INTO v_occupied
  FROM adventure_signups
  WHERE adventure_id = p_adventure_id
    AND state IN ('pending_confirmation', 'confirmed', 'offered');

  SELECT COALESCE((value #>> '{}')::integer, 720) INTO v_ttl
  FROM campaign_settings WHERE key = 'signup_offer_ttl_minutes';
  v_ttl := GREATEST(1, LEAST(COALESCE(v_ttl, 720), 10080));

  WHILE v_occupied < v_adventure.seats LOOP
    SELECT * INTO v_signup
    FROM adventure_signups
    WHERE adventure_id = p_adventure_id
      AND state = 'queued'
      AND NOT (id = ANY(v_skipped))
    ORDER BY manual_order NULLS LAST, queued_at, id
    LIMIT 1
    FOR UPDATE;
    EXIT WHEN NOT FOUND;

    BEGIN
      UPDATE adventure_signups
      SET state = 'offered',
          offered_at = now(),
          offer_expires_at = now() + make_interval(mins => v_ttl),
          decided_by = NULL,
          decision_reason = NULL,
          updated_at = now()
      WHERE id = v_signup.id;

      INSERT INTO event_outbox(kind, entity_type, entity_id, payload)
      VALUES ('adventure.signup.offered', 'adventure_signup', v_signup.id,
              jsonb_build_object('adventure_id', p_adventure_id, 'signup_id', v_signup.id,
                                 'user_id', v_signup.user_id, 'character_id', v_signup.character_id,
                                 'expires_at', now() + make_interval(mins => v_ttl)));
      v_occupied := v_occupied + 1;
      v_offered := v_offered + 1;
    EXCEPTION
      WHEN raise_exception OR check_violation OR integrity_constraint_violation OR exclusion_violation OR foreign_key_violation THEN
        v_skipped := array_append(v_skipped, v_signup.id);
    END;
  END LOOP;

  RETURN v_offered;
END
$$;

CREATE OR REPLACE FUNCTION create_adventure_signup(p_adventure_id uuid, p_character_id uuid)
RETURNS uuid
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_user_id uuid := app_user();
  v_signup_id uuid;
  v_previous_state text;
BEGIN
  IF v_user_id IS NULL THEN
    RAISE EXCEPTION 'signup requires app.user_id' USING ERRCODE = 'insufficient_privilege';
  END IF;

  PERFORM 1 FROM adventures WHERE id = p_adventure_id FOR UPDATE;
  IF NOT FOUND THEN RAISE EXCEPTION 'adventure not found' USING ERRCODE = 'no_data_found'; END IF;

  SELECT id, state INTO v_signup_id, v_previous_state
  FROM adventure_signups
  WHERE adventure_id = p_adventure_id AND character_id = p_character_id
  FOR UPDATE;

  IF FOUND THEN
    IF v_previous_state NOT IN ('withdrawn', 'expired') THEN
      RAISE EXCEPTION 'character already has a signup for this adventure';
    END IF;
    UPDATE adventure_signups
    SET state = 'queued', queued_at = now(), offered_at = NULL,
        offer_expires_at = NULL, decided_by = NULL, decision_reason = NULL,
        updated_at = now()
    WHERE id = v_signup_id;
  ELSE
    INSERT INTO adventure_signups(adventure_id, character_id, user_id, state)
    VALUES (p_adventure_id, p_character_id, v_user_id, 'queued')
    RETURNING id INTO v_signup_id;
  END IF;

  PERFORM advance_adventure_signup_queue(p_adventure_id);

  INSERT INTO event_outbox(kind, entity_type, entity_id, payload)
  VALUES (CASE WHEN v_previous_state IS NULL THEN 'adventure.signup.created' ELSE 'adventure.signup.requeued' END,
          'adventure_signup', v_signup_id,
          jsonb_build_object('adventure_id', p_adventure_id, 'signup_id', v_signup_id,
                             'user_id', v_user_id, 'character_id', p_character_id));
  RETURN v_signup_id;
END
$$;

CREATE OR REPLACE FUNCTION withdraw_adventure_signup(p_signup_id uuid, p_reason text DEFAULT NULL)
RETURNS text
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_user_id uuid := app_user();
  v_adventure_id uuid;
  v_state text;
BEGIN
  IF v_user_id IS NULL THEN
    RAISE EXCEPTION 'signup withdrawal requires app.user_id' USING ERRCODE = 'insufficient_privilege';
  END IF;
  SELECT adventure_id INTO v_adventure_id
  FROM adventure_signups WHERE id = p_signup_id;
  IF NOT FOUND THEN RAISE EXCEPTION 'signup not found' USING ERRCODE = 'no_data_found'; END IF;
  PERFORM 1 FROM adventures WHERE id = v_adventure_id FOR UPDATE;

  SELECT state INTO v_state
  FROM adventure_signups
  WHERE id = p_signup_id AND user_id = v_user_id
  FOR UPDATE;
  IF NOT FOUND THEN RAISE EXCEPTION 'signup does not belong to current user' USING ERRCODE = 'insufficient_privilege'; END IF;
  IF v_state NOT IN ('queued', 'offered', 'confirmed', 'pending_confirmation') THEN
    RAISE EXCEPTION 'signup cannot be withdrawn from state %', v_state;
  END IF;

  UPDATE adventure_signups
  SET state = 'withdrawn', decided_by = v_user_id,
      decision_reason = NULLIF(left(COALESCE(p_reason, ''), 300), ''),
      offer_expires_at = NULL, updated_at = now()
  WHERE id = p_signup_id;

  INSERT INTO event_outbox(kind, entity_type, entity_id, payload)
  VALUES ('adventure.signup.withdrawn', 'adventure_signup', p_signup_id,
          jsonb_build_object('adventure_id', v_adventure_id, 'signup_id', p_signup_id, 'user_id', v_user_id));

  PERFORM advance_adventure_signup_queue(v_adventure_id);
  RETURN 'withdrawn';
END
$$;

CREATE OR REPLACE FUNCTION decide_adventure_signup_offer(p_signup_id uuid, p_decision text)
RETURNS text
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_user_id uuid := app_user();
  v_adventure_id uuid;
  v_state text;
  v_result text;
BEGIN
  IF v_user_id IS NULL THEN
    RAISE EXCEPTION 'offer decision requires app.user_id' USING ERRCODE = 'insufficient_privilege';
  END IF;
  IF p_decision NOT IN ('accept', 'decline') THEN
    RAISE EXCEPTION 'decision must be accept or decline';
  END IF;

  SELECT adventure_id INTO v_adventure_id
  FROM adventure_signups WHERE id = p_signup_id;
  IF NOT FOUND THEN RAISE EXCEPTION 'signup not found' USING ERRCODE = 'no_data_found'; END IF;
  PERFORM 1 FROM adventures WHERE id = v_adventure_id FOR UPDATE;

  SELECT state INTO v_state
  FROM adventure_signups
  WHERE id = p_signup_id AND user_id = v_user_id
  FOR UPDATE;
  IF NOT FOUND THEN RAISE EXCEPTION 'signup does not belong to current user' USING ERRCODE = 'insufficient_privilege'; END IF;
  IF v_state <> 'offered' THEN RAISE EXCEPTION 'signup has no active offer'; END IF;
  IF EXISTS (SELECT 1 FROM adventure_signups WHERE id = p_signup_id AND offer_expires_at <= now()) THEN
    RAISE EXCEPTION 'signup offer has expired';
  END IF;

  v_result := CASE WHEN p_decision = 'accept' THEN 'confirmed' ELSE 'declined' END;
  UPDATE adventure_signups
  SET state = v_result, decided_by = v_user_id,
      decision_reason = 'player_' || p_decision,
      offer_expires_at = NULL, updated_at = now()
  WHERE id = p_signup_id;

  INSERT INTO event_outbox(kind, entity_type, entity_id, payload)
  VALUES (CASE WHEN p_decision = 'accept' THEN 'adventure.signup.accepted' ELSE 'adventure.signup.declined' END, 'adventure_signup', p_signup_id,
          jsonb_build_object('adventure_id', v_adventure_id, 'signup_id', p_signup_id, 'user_id', v_user_id));

  PERFORM advance_adventure_signup_queue(v_adventure_id);
  RETURN v_result;
END
$$;

CREATE OR REPLACE FUNCTION expire_adventure_signup_offers(p_limit integer DEFAULT 100)
RETURNS integer
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_adventure_id uuid;
  v_expired integer := 0;
  v_count integer;
BEGIN
  FOR v_adventure_id IN
    SELECT DISTINCT s.adventure_id
    FROM adventure_signups s
    JOIN adventures a ON a.id = s.adventure_id
    WHERE s.state = 'offered' AND s.offer_expires_at <= now()
      AND a.status IN ('registration_open', 'registration_closed')
    ORDER BY s.adventure_id
    LIMIT GREATEST(1, LEAST(COALESCE(p_limit, 100), 1000))
  LOOP
    PERFORM 1 FROM adventures WHERE id = v_adventure_id FOR UPDATE;

    WITH expired AS (
      UPDATE adventure_signups
      SET state = 'expired', offer_expires_at = NULL,
          decision_reason = 'offer_timeout', updated_at = now()
      WHERE adventure_id = v_adventure_id
        AND state = 'offered' AND offer_expires_at <= now()
      RETURNING id, user_id, character_id
    )
    INSERT INTO event_outbox(kind, entity_type, entity_id, payload)
    SELECT 'adventure.signup.expired', 'adventure_signup', id,
           jsonb_build_object('adventure_id', v_adventure_id, 'signup_id', id,
                              'user_id', user_id, 'character_id', character_id)
    FROM expired;

    GET DIAGNOSTICS v_count = ROW_COUNT;
    v_expired := v_expired + v_count;
    IF v_count > 0 THEN
      PERFORM advance_adventure_signup_queue(v_adventure_id);
    END IF;
  END LOOP;
  RETURN v_expired;
END
$$;

REVOKE ALL ON FUNCTION advance_adventure_signup_queue(uuid) FROM PUBLIC;
REVOKE ALL ON FUNCTION create_adventure_signup(uuid, uuid) FROM PUBLIC;
REVOKE ALL ON FUNCTION withdraw_adventure_signup(uuid, text) FROM PUBLIC;
REVOKE ALL ON FUNCTION decide_adventure_signup_offer(uuid, text) FROM PUBLIC;
REVOKE ALL ON FUNCTION expire_adventure_signup_offers(integer) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION create_adventure_signup(uuid, uuid) TO foundry_api;
GRANT EXECUTE ON FUNCTION withdraw_adventure_signup(uuid, text) TO foundry_api;
GRANT EXECUTE ON FUNCTION decide_adventure_signup_offer(uuid, text) TO foundry_api;
GRANT EXECUTE ON FUNCTION expire_adventure_signup_offers(integer) TO foundry_api;

COMMIT;
