-- PostgreSQL integration checks for adventure lifecycle migration 0016.
-- Runs inside a transaction and leaves the North campaign fixture unchanged.
BEGIN;

DO $$
DECLARE
  v_user uuid := '16000000-0000-4000-8000-000000000001';
  v_character uuid := '16000000-0000-4000-8000-000000000002';
  v_adventure uuid;
  v_signup uuid;
  v_campaign uuid;
  v_world uuid;
  v_status text;
  v_reserved boolean;
  v_period tstzrange;
BEGIN
  INSERT INTO users(id,display_name) VALUES (v_user,'adventure-lifecycle-test')
  ON CONFLICT (id) DO NOTHING;

  PERFORM set_config('app.user_id',v_user::text,true);
  PERFORM set_config('app.reason','Подготовка тестового персонажа',true);

  INSERT INTO characters(id,owner_user_id,name,status,level)
  VALUES(v_character,v_user,'Adventure lifecycle test','draft',1)
  ON CONFLICT (id) DO NOTHING;
  UPDATE characters SET status='pending_approval' WHERE id=v_character AND status='draft';
  UPDATE characters SET status='active' WHERE id=v_character AND status='pending_approval';

  SELECT active_campaign_id INTO v_campaign FROM application_state WHERE singleton_id=1;
  SELECT world_id INTO v_world FROM campaign_worlds WHERE campaign_id=v_campaign AND is_default;
  IF v_campaign IS NULL OR v_world IS NULL THEN
    RAISE EXCEPTION 'North campaign fixture is missing';
  END IF;

  INSERT INTO adventures(title,creator_user_id,gm_user_id,campaign_id,world_id,
                         min_level,max_level,seats)
  VALUES('Adventure lifecycle fixture',v_user,v_user,v_campaign,v_world,1,5,2)
  RETURNING id INTO v_adventure;

  -- A master can reserve a character before publication and before a date exists.
  v_signup := reserve_adventure_character(v_adventure,v_character);
  SELECT is_gm_reserved,state,during INTO v_reserved,v_status,v_period
  FROM adventure_signups WHERE id=v_signup;
  IF NOT v_reserved OR v_status <> 'confirmed' OR v_period IS NOT NULL THEN
    RAISE EXCEPTION 'pre-publication reservation did not occupy a seat without a date';
  END IF;

  -- An ordinary UPDATE cannot bypass the transition function for status changes.
  IF has_column_privilege('foundry_api','adventures','status','UPDATE') THEN
    RAISE EXCEPTION 'foundry_api unexpectedly has UPDATE privilege on adventures.status';
  END IF;
  IF NOT has_function_privilege('foundry_api','transition_adventure(uuid,text)','EXECUTE') THEN
    RAISE EXCEPTION 'foundry_api cannot execute transition_adventure';
  END IF;

  -- A changed Actor level does not rewrite the signup snapshot or invalidate it.
  UPDATE characters SET level=3 WHERE id=v_character;
  IF (SELECT level_at_signup FROM adventure_signups WHERE id=v_signup) <> 1 THEN
    RAISE EXCEPTION 'signup level snapshot changed after Actor level update';
  END IF;
  UPDATE adventures SET max_level=2 WHERE id=v_adventure;

  -- A scheduled interval is derived from the adventure; clearing the date clears it.
  UPDATE adventures
  SET starts_at='2030-01-02 18:00:00+00',duration_min=180
  WHERE id=v_adventure;
  SELECT during INTO v_period FROM adventure_signups WHERE id=v_signup;
  IF v_period IS NULL OR lower(v_period) <> '2030-01-02 18:00:00+00'::timestamptz THEN
    RAISE EXCEPTION 'signup period was not synchronized from the adventure schedule';
  END IF;
  UPDATE adventures SET starts_at=NULL,duration_min=NULL WHERE id=v_adventure;
  SELECT during INTO v_period FROM adventure_signups WHERE id=v_signup;
  IF v_period IS NOT NULL THEN
    RAISE EXCEPTION 'clearing the schedule did not clear signup period';
  END IF;

  -- Only the explicit transition function can move the lifecycle forward.
  PERFORM transition_adventure(v_adventure,'pending_approval');
  PERFORM transition_adventure(v_adventure,'approved');
  PERFORM transition_adventure(v_adventure,'published');
  PERFORM transition_adventure(v_adventure,'registration_open');
  PERFORM transition_adventure(v_adventure,'registration_closed');
  PERFORM transition_adventure(v_adventure,'registration_open');
  SELECT status INTO v_status FROM adventures WHERE id=v_adventure;
  IF v_status <> 'registration_open' THEN
    RAISE EXCEPTION 'readiness cancellation did not reopen registration';
  END IF;

  -- Total cancellation withdraws active signups and cannot be reversed.
  PERFORM transition_adventure(v_adventure,'cancelled');
  SELECT state INTO v_status FROM adventure_signups WHERE id=v_signup;
  IF v_status <> 'withdrawn' THEN
    RAISE EXCEPTION 'cancellation did not withdraw reserved signup';
  END IF;
  BEGIN
    PERFORM transition_adventure(v_adventure,'draft');
    RAISE EXCEPTION 'cancelled adventure was unexpectedly restored';
  EXCEPTION WHEN check_violation THEN
    NULL;
  END;

  IF (SELECT count(*) FROM adventure_events WHERE adventure_id=v_adventure) < 6 THEN
    RAISE EXCEPTION 'adventure event history is incomplete';
  END IF;
END
$$;

ROLLBACK;
