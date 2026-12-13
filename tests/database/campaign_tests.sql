-- Functional checks for migration 0012. Run after migrations 0002–0012 on a disposable DB.
\set ON_ERROR_STOP on
BEGIN;
DO $$
DECLARE north_campaign uuid; alpha uuid; beta uuid; north_world uuid; east_world uuid; west_world uuid;
        actor_id uuid; active_campaign uuid; before_day bigint; after_day bigint;
BEGIN
    SELECT id INTO north_campaign FROM campaigns WHERE slug='north';
    SELECT id INTO north_world FROM game_worlds WHERE is_primary;
    IF north_campaign IS NULL OR north_world IS NULL THEN RAISE EXCEPTION 'North campaign/world seed missing'; END IF;
    SELECT active_campaign_id INTO active_campaign FROM application_state WHERE singleton_id=1;
    IF active_campaign IS DISTINCT FROM north_campaign THEN RAISE EXCEPTION 'North campaign must be active'; END IF;
    IF NOT EXISTS (SELECT 1 FROM campaign_worlds WHERE campaign_id=north_campaign AND world_id=north_world AND is_default) THEN
        RAISE EXCEPTION 'North primary world must be default campaign world';
    END IF;

    INSERT INTO game_worlds (id,slug,name,is_primary) VALUES
      ('00120000-0000-4000-8000-000000000011','campaign-test-east','Тестовый восточный мир',false),
      ('00120000-0000-4000-8000-000000000012','campaign-test-west','Тестовый западный мир',false)
    ON CONFLICT (slug) DO NOTHING;
    SELECT id INTO east_world FROM game_worlds WHERE slug='campaign-test-east';
    SELECT id INTO west_world FROM game_worlds WHERE slug='campaign-test-west';
    INSERT INTO campaigns (slug,name) VALUES ('campaign-test-alpha','Тестовая кампания Альфа') RETURNING id INTO alpha;
    INSERT INTO campaigns (slug,name) VALUES ('campaign-test-beta','Тестовая кампания Бета') RETURNING id INTO beta;
    INSERT INTO campaign_worlds (campaign_id,world_id,is_default) VALUES
      (alpha,north_world,true),(alpha,east_world,false),(beta,north_world,true),(beta,west_world,false);
    IF (SELECT count(*) FROM campaign_worlds WHERE campaign_id=alpha)<>2
       OR (SELECT count(*) FROM campaign_worlds WHERE campaign_id=beta)<>2 THEN
        RAISE EXCEPTION 'campaign must support multiple worlds';
    END IF;
    IF (SELECT count(*) FROM campaign_worlds WHERE world_id=north_world)<>3 THEN
        RAISE EXCEPTION 'one world must be shareable by multiple campaigns';
    END IF;
    BEGIN
      UPDATE campaign_worlds SET is_default=true WHERE campaign_id=alpha AND world_id=east_world;
      RAISE EXCEPTION 'duplicate default world unexpectedly succeeded';
    EXCEPTION WHEN unique_violation THEN NULL;
    END;

    INSERT INTO users (display_name) VALUES ('campaign-test-owner') RETURNING id INTO actor_id;
    SELECT current_day INTO before_day FROM game_clock WHERE world_id=north_world;
    BEGIN
      UPDATE application_state SET active_campaign_id=alpha,updated_by=actor_id;
      RAISE EXCEPTION 'unauthorized campaign switch unexpectedly succeeded';
    EXCEPTION WHEN insufficient_privilege THEN NULL;
    END;
    PERFORM set_config('app.user_id',actor_id::text,true);
    PERFORM set_config('app.campaign_write','on',true);
    UPDATE application_state SET active_campaign_id=alpha,updated_by=actor_id,updated_at=now() WHERE singleton_id=1;
    SELECT active_campaign_id INTO active_campaign FROM application_state WHERE singleton_id=1;
    IF active_campaign IS DISTINCT FROM alpha THEN RAISE EXCEPTION 'authorized campaign switch did not persist'; END IF;
    SELECT current_day INTO after_day FROM game_clock WHERE world_id=north_world;
    IF after_day IS DISTINCT FROM before_day THEN RAISE EXCEPTION 'campaign switch changed world game time'; END IF;

    UPDATE campaigns SET status='archived' WHERE id=beta;
    BEGIN
      UPDATE application_state SET active_campaign_id=beta,updated_by=actor_id;
      RAISE EXCEPTION 'archived campaign unexpectedly became active';
    EXCEPTION WHEN check_violation THEN NULL;
    END;
END $$;
ROLLBACK;
