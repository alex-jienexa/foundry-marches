-- PostgreSQL regression checks for player signups, waitlist offers and expiry.
BEGIN;

DO $$
DECLARE
  u1 uuid := '17000000-0000-4000-8000-000000000001';
  u2 uuid := '17000000-0000-4000-8000-000000000002';
  u3 uuid := '17000000-0000-4000-8000-000000000003';
  c1 uuid := '17000000-0000-4000-8000-000000000011';
  c2 uuid := '17000000-0000-4000-8000-000000000012';
  c3 uuid := '17000000-0000-4000-8000-000000000013';
  c4 uuid := '17000000-0000-4000-8000-000000000014';
  a uuid;
  pre_adventure uuid;
  pre_signup uuid;
  s1 uuid;
  s2 uuid;
  s3 uuid;
  s4 uuid;
  s5 uuid;
  campaign uuid;
  world uuid;
  state text;
  expires timestamptz;
  notification record;
BEGIN
  INSERT INTO users(id,display_name) VALUES
    (u1,'signup-queue-1'),(u2,'signup-queue-2'),(u3,'signup-queue-3')
  ON CONFLICT (id) DO NOTHING;

  INSERT INTO discord_accounts(user_id,discord_id,username) VALUES
    (u1,'discord-queue-1','signup-queue-1'),
    (u2,'discord-queue-2','signup-queue-2'),
    (u3,'discord-queue-3','signup-queue-3')
  ON CONFLICT (user_id) DO UPDATE SET discord_id=EXCLUDED.discord_id, in_guild=true;

  IF NOT EXISTS (
    SELECT 1 FROM role_permissions rp JOIN roles r ON r.id=rp.role_id
    WHERE r.key='player' AND rp.permission_key='adventures.signup'
  ) THEN
    RAISE EXCEPTION 'player role is missing adventures.signup permission';
  END IF;

  PERFORM set_config('app.user_id',u1::text,true);
  PERFORM set_config('app.reason','Подготовка теста очереди',true);
  INSERT INTO characters(id,owner_user_id,name,status,level)
  VALUES(c1,u1,'Queue character 1','draft',1)
  ON CONFLICT (id) DO NOTHING;
  UPDATE characters SET status='pending_approval' WHERE id=c1 AND status='draft';
  UPDATE characters SET status='active' WHERE id=c1 AND status='pending_approval';

  INSERT INTO characters(id,owner_user_id,name,status,level)
  VALUES(c4,u1,'Queue character 4','draft',1)
  ON CONFLICT (id) DO NOTHING;
  UPDATE characters SET status='pending_approval' WHERE id=c4 AND status='draft';
  UPDATE characters SET status='active' WHERE id=c4 AND status='pending_approval';

  PERFORM set_config('app.user_id',u2::text,true);
  PERFORM set_config('app.reason','Подготовка теста очереди',true);
  INSERT INTO characters(id,owner_user_id,name,status,level)
  VALUES(c2,u2,'Queue character 2','draft',1)
  ON CONFLICT (id) DO NOTHING;
  UPDATE characters SET status='pending_approval' WHERE id=c2 AND status='draft';
  UPDATE characters SET status='active' WHERE id=c2 AND status='pending_approval';

  PERFORM set_config('app.user_id',u3::text,true);
  PERFORM set_config('app.reason','Подготовка теста очереди',true);
  INSERT INTO characters(id,owner_user_id,name,status,level)
  VALUES(c3,u3,'Queue character 3','draft',1)
  ON CONFLICT (id) DO NOTHING;
  UPDATE characters SET status='pending_approval' WHERE id=c3 AND status='draft';
  UPDATE characters SET status='active' WHERE id=c3 AND status='pending_approval';

  SELECT active_campaign_id INTO campaign FROM application_state WHERE singleton_id=1;
  SELECT world_id INTO world FROM campaign_worlds WHERE campaign_id=campaign AND is_default;
  IF campaign IS NULL OR world IS NULL THEN
    RAISE EXCEPTION 'North campaign fixture is missing';
  END IF;

  -- A GM reservation belongs to the character owner but stays invisible until publication.
  PERFORM set_config('app.user_id',u1::text,true);
  PERFORM set_config('app.reason','Предварительный резерв тестового приключения',true);
  INSERT INTO adventures(title,creator_user_id,gm_user_id,campaign_id,world_id,min_level,max_level,seats)
  VALUES('Pre-publication reservation fixture',u1,u1,campaign,world,1,5,1)
  RETURNING id INTO pre_adventure;
  pre_signup := reserve_adventure_character(pre_adventure,c4);
  IF EXISTS (
    SELECT 1 FROM adventure_signups s JOIN adventures a ON a.id=s.adventure_id
    WHERE s.id=pre_signup
      AND a.status IN ('published','registration_open','registration_closed','running','completed')
  ) THEN
    RAISE EXCEPTION 'pre-publication GM reservation must not be visible in player signup lists';
  END IF;
  IF EXISTS (
    SELECT 1 FROM event_outbox
    WHERE kind='adventure.signup.offered' AND entity_id=pre_signup
  ) THEN
    RAISE EXCEPTION 'GM reservation must not create a player offer notification';
  END IF;
  PERFORM transition_adventure(pre_adventure,'pending_approval');
  PERFORM transition_adventure(pre_adventure,'approved');
  PERFORM transition_adventure(pre_adventure,'published');
  IF NOT EXISTS (
    SELECT 1 FROM adventure_signups s JOIN adventures a ON a.id=s.adventure_id
    WHERE s.id=pre_signup
      AND a.status IN ('published','registration_open','registration_closed','running','completed')
  ) THEN
    RAISE EXCEPTION 'published GM reservation must become visible in player signup lists';
  END IF;

  PERFORM set_config('app.user_id',u1::text,true);
  PERFORM set_config('app.reason','Создание тестового приключения',true);
  INSERT INTO adventures(title,creator_user_id,gm_user_id,campaign_id,world_id,
                         starts_at,duration_min,min_level,max_level,seats)
  VALUES('Signup queue fixture',u1,u1,campaign,world,now()+interval '1 day',180,1,5,1)
  RETURNING id INTO a;
  PERFORM transition_adventure(a,'pending_approval');
  PERFORM transition_adventure(a,'approved');
  PERFORM transition_adventure(a,'published');
  PERFORM transition_adventure(a,'registration_open');

  s1 := create_adventure_signup(a,c1);
  SELECT s.state,s.offer_expires_at INTO state,expires FROM adventure_signups s WHERE s.id=s1;
  IF state <> 'offered' OR expires IS NULL OR expires <= now() THEN
    RAISE EXCEPTION 'first signup did not receive a live offer';
  END IF;

  PERFORM set_config('app.user_id',u2::text,true);
  BEGIN
    PERFORM create_adventure_signup(a,c4);
    RAISE EXCEPTION 'a player must not submit another user character';
  EXCEPTION WHEN insufficient_privilege THEN
    NULL;
  END;
  s2 := create_adventure_signup(a,c2);
  SELECT s.state INTO state FROM adventure_signups s WHERE s.id=s2;
  IF state <> 'queued' THEN
    RAISE EXCEPTION 'second signup should wait while the only seat is offered';
  END IF;

  PERFORM set_config('app.user_id',u1::text,true);
  state := withdraw_adventure_signup(s1,'Тест освобождения места');
  IF state <> 'withdrawn' THEN RAISE EXCEPTION 'first signup was not withdrawn'; END IF;
  SELECT s.state INTO state FROM adventure_signups s WHERE id=s2;
  IF state <> 'offered' THEN
    RAISE EXCEPTION 'withdrawal did not promote the next queued signup';
  END IF;

  PERFORM set_config('app.user_id',u3::text,true);
  BEGIN
    PERFORM withdraw_adventure_signup(s2,'Попытка чужого отзыва');
    RAISE EXCEPTION 'a player must not withdraw another user signup';
  EXCEPTION WHEN insufficient_privilege THEN
    NULL;
  END;
  BEGIN
    PERFORM decide_adventure_signup_offer(s2,'decline');
    RAISE EXCEPTION 'a player must not decide another user offer';
  EXCEPTION WHEN insufficient_privilege THEN
    NULL;
  END;

  PERFORM set_config('app.user_id',u2::text,true);
  state := decide_adventure_signup_offer(s2,'accept');
  IF state <> 'confirmed' THEN RAISE EXCEPTION 'offer acceptance did not confirm signup'; END IF;

  PERFORM set_config('app.user_id',u3::text,true);
  s3 := create_adventure_signup(a,c3);
  SELECT s.state INTO state FROM adventure_signups s WHERE s.id=s3;
  IF state <> 'queued' THEN RAISE EXCEPTION 'third signup should wait behind confirmed participant'; END IF;

  PERFORM set_config('app.user_id',u2::text,true);
  PERFORM withdraw_adventure_signup(s2,'Тест тайм-аута');
  SELECT s.state INTO state FROM adventure_signups s WHERE id=s3;
  IF state <> 'offered' THEN RAISE EXCEPTION 'queue did not offer the next participant'; END IF;

  -- Earlier lifecycle events are not the subject of this offer-recipient assertion.
  UPDATE event_outbox
  SET discord_delivered_at = now()
  WHERE kind <> 'adventure.signup.offered'
     OR (payload->>'signup_id')::uuid <> s3;

  -- Claim only a live offer and resolve its recipient from the registered Discord account.
  SELECT * INTO notification FROM claim_adventure_discord_notifications_v2(10);
  IF NOT FOUND OR notification.signup_id <> s3 OR notification.discord_user_id <> 'discord-queue-3' THEN
    RAISE EXCEPTION 'outbox claim returned the wrong recipient or signup: %', row_to_json(notification);
  END IF;
  IF NOT complete_adventure_discord_notification(notification.event_id, notification.lease_token, false, 'test retry') THEN
    RAISE EXCEPTION 'outbox retry acknowledgement failed';
  END IF;
  IF EXISTS (SELECT 1 FROM claim_adventure_discord_notifications_v2(10)) THEN
    RAISE EXCEPTION 'leased notification was claimed twice before retry window elapsed';
  END IF;

  UPDATE adventure_signups SET offer_expires_at=now()-interval '1 second' WHERE id=s3;
  IF expire_adventure_signup_offers(100) <> 1 THEN
    RAISE EXCEPTION 'expired offer worker did not expire exactly one offer';
  END IF;
  SELECT s.state INTO state FROM adventure_signups s WHERE id=s3;
  IF state <> 'expired' THEN RAISE EXCEPTION 'offer timeout did not expire signup'; END IF;

  IF NOT EXISTS (
    SELECT 1 FROM event_outbox
    WHERE kind='adventure.signup.offered' AND entity_id IN (s1,s2,s3)
  ) THEN
    RAISE EXCEPTION 'offer creation was not recorded in the transactional outbox';
  END IF;

  -- GM queue controls: deterministic reordering and safe removal of queued rows.
  PERFORM set_config('app.user_id',u1::text,true);
  PERFORM set_config('app.reason','Проверка панели мастера',true);
  PERFORM create_adventure_signup(a,c1);
  PERFORM set_config('app.user_id',u2::text,true);
  PERFORM create_adventure_signup(a,c2);
  PERFORM set_config('app.user_id',u3::text,true);
  PERFORM create_adventure_signup(a,c3);
  SELECT s.id INTO s4 FROM adventure_signups s
  WHERE s.adventure_id=a AND s.character_id=c2 AND s.state='queued';
  SELECT s.id INTO s5 FROM adventure_signups s
  WHERE s.adventure_id=a AND s.character_id=c3 AND s.state='queued';
  IF s4 IS NULL OR s5 IS NULL THEN
    RAISE EXCEPTION 'panel queue fixture did not create two queued signups';
  END IF;
  PERFORM set_config('app.user_id',u1::text,true);
  PERFORM reorder_adventure_signup(a,s5,1);
  IF (SELECT s.id FROM adventure_signups s WHERE s.adventure_id=a AND s.state='queued'
      ORDER BY s.manual_order NULLS LAST,s.queued_at,s.id LIMIT 1) <> s5 THEN
    RAISE EXCEPTION 'GM queue reorder did not move signup to first position';
  END IF;
  IF remove_adventure_signup(s4,'Проверка удаления из очереди') <> 'removed' THEN
    RAISE EXCEPTION 'GM could not remove a queued signup';
  END IF;
  IF (SELECT s.state FROM adventure_signups s WHERE s.id=s4) <> 'removed' THEN
    RAISE EXCEPTION 'GM queue removal did not mark signup removed';
  END IF;
  BEGIN
    PERFORM remove_adventure_signup(s2,'Нельзя снимать подтверждённого');
    RAISE EXCEPTION 'GM must not force-remove a confirmed participant';
  EXCEPTION WHEN check_violation THEN
    NULL;
  END;
END $$;

ROLLBACK;
