-- Campaign/world time-scope invariants for migration 0013. Rollback-only fixture.
\set ON_ERROR_STOP on
BEGIN;
DO $$
DECLARE
  north_campaign uuid; north_world uuid; other_campaign uuid; other_world uuid;
  actor_id uuid; adventure_id uuid; default_adventure uuid; absolute_day bigint;
BEGIN
  SELECT id INTO north_campaign FROM campaigns WHERE slug='north';
  SELECT id INTO north_world FROM game_worlds WHERE is_primary;
  IF north_campaign IS NULL OR north_world IS NULL THEN RAISE EXCEPTION 'North campaign/world seed is missing'; END IF;
  SELECT current_day INTO absolute_day FROM game_clock WHERE world_id=north_world;
  IF absolute_day IS NULL THEN RAISE EXCEPTION 'North world clock is missing'; END IF;
  IF current_game_day() IS DISTINCT FROM absolute_day THEN
    RAISE EXCEPTION 'current_game_day must resolve through the active campaign default world';
  END IF;

  INSERT INTO game_worlds(id,slug,name,is_primary)
  VALUES('00130000-0000-4000-8000-000000000001','scope-test-other','Тестовый мир области',false)
  ON CONFLICT(slug) DO NOTHING;
  SELECT id INTO other_world FROM game_worlds WHERE slug='scope-test-other';

  INSERT INTO campaigns(id,slug,name,status)
  VALUES('00130000-0000-4000-8000-000000000002','scope-test-campaign','Тестовая кампания области','active')
  ON CONFLICT(slug) DO NOTHING;
  SELECT id INTO other_campaign FROM campaigns WHERE slug='scope-test-campaign';
  INSERT INTO campaign_worlds(campaign_id,world_id,is_default)
  VALUES(other_campaign,north_world,true)
  ON CONFLICT(campaign_id,world_id) DO NOTHING;

  INSERT INTO users(display_name) VALUES('campaign-world-scope-test') RETURNING id INTO actor_id;
  INSERT INTO adventures(id,title,creator_user_id,min_level,max_level,seats,start_game_day,end_game_day,campaign_id,world_id)
  VALUES('00130000-0000-4000-8000-000000000003','Проверка временной области',actor_id,1,1,1,871712,871713,north_campaign,north_world)
  RETURNING id INTO adventure_id;

  INSERT INTO adventures(title,creator_user_id,min_level,max_level,seats,start_game_day)
  VALUES('Проверка default scope',actor_id,1,1,1,absolute_day)
  RETURNING id INTO default_adventure;
  IF (SELECT campaign_id FROM adventures WHERE id=default_adventure) IS DISTINCT FROM north_campaign
     OR (SELECT world_id FROM adventures WHERE id=default_adventure) IS DISTINCT FROM north_world THEN
    RAISE EXCEPTION 'active campaign/world defaults were not applied';
  END IF;

  BEGIN
    INSERT INTO adventures(id,title,creator_user_id,min_level,max_level,seats,campaign_id,world_id)
    VALUES('00130000-0000-4000-8000-000000000008','Несвязанный мир',actor_id,1,1,1,other_campaign,other_world);
    RAISE EXCEPTION 'campaign/world membership mismatch unexpectedly succeeded';
  EXCEPTION WHEN foreign_key_violation THEN NULL;
  END;

  INSERT INTO chronicle_entries(id,game_day,title,adventure_id,campaign_id,world_id)
  VALUES('00130000-0000-4000-8000-000000000004',871712,'Запись в той же кампании',adventure_id,north_campaign,north_world);

  BEGIN
    INSERT INTO chronicle_entries(id,game_day,title,adventure_id,campaign_id,world_id)
    VALUES('00130000-0000-4000-8000-000000000005',871713,'Запись из другой кампании',adventure_id,other_campaign,north_world);
    RAISE EXCEPTION 'cross-campaign adventure reference unexpectedly succeeded';
  EXCEPTION WHEN foreign_key_violation THEN NULL;
  END;

  INSERT INTO calendar_events(calendar_id,world_id,campaign_id,title,start_day,duration_days)
  SELECT c.id,north_world,NULL,'Общее событие мира',871712,1
  FROM calendars c WHERE c.world_id=north_world AND c.is_active;

  INSERT INTO calendar_events(calendar_id,world_id,campaign_id,adventure_id,title,start_day,duration_days)
  SELECT c.id,north_world,north_campaign,adventure_id,'Событие кампании',871713,1
  FROM calendars c WHERE c.world_id=north_world AND c.is_active;

  INSERT INTO calendar_events(calendar_id,world_id,campaign_id,title,start_day,duration_days)
  SELECT c.id,other_world,NULL,'Проверка разрешения мира по календарю',871714,1
  FROM calendars c WHERE c.world_id=north_world AND c.is_active;
  IF NOT EXISTS (
    SELECT 1 FROM calendar_events
    WHERE title='Проверка разрешения мира по календарю' AND world_id=north_world
  ) THEN RAISE EXCEPTION 'calendar event world was not derived from its calendar'; END IF;

  IF (SELECT game_day FROM chronicle_entries WHERE id='00130000-0000-4000-8000-000000000004')<>871712
     OR (SELECT start_game_day FROM adventures WHERE id=adventure_id)<>871712 THEN
    RAISE EXCEPTION 'migration or fixture changed absolute game days';
  END IF;

  IF EXISTS (
    SELECT 1 FROM (VALUES
      ('chronicle_entries'::text),('exploration_history'),('weather_records'),('character_history'),
      ('faction_reputation'),('faction_reputation_log'),('faction_relations'),('faction_relation_history'),('territory_history'),('political_events'),('territory_control'),
      ('ledger_transactions'),('adventures'),('rewards'),('expeditions'),('enterprises')
    ) scoped(table_name)
    WHERE NOT EXISTS (
      SELECT 1 FROM information_schema.columns c
      WHERE c.table_schema=current_schema() AND c.table_name=scoped.table_name
        AND c.column_name='campaign_id' AND c.is_nullable='NO'
    )
  ) THEN RAISE EXCEPTION 'a direct time-bearing table is missing mandatory campaign scope'; END IF;
END $$;
ROLLBACK;
