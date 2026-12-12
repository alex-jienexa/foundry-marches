-- 0013: campaign/world scope for time-bearing domain records.
-- Forward-only; preserves stored absolute game days. Apply after 0002–0012.
BEGIN;
DO $m0013$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['chronicle_entries','exploration_history','weather_records','character_history','faction_reputation','faction_reputation_log','faction_relations','faction_relation_history','territory_history','political_events','territory_control','ledger_transactions','adventures','rewards','expeditions','enterprises'] LOOP
    EXECUTE format('ALTER TABLE %I ADD COLUMN IF NOT EXISTS campaign_id uuid',t);
    EXECUTE format('ALTER TABLE %I ADD COLUMN IF NOT EXISTS world_id uuid',t);
    EXECUTE format('UPDATE %I SET campaign_id=COALESCE(campaign_id,(SELECT id FROM campaigns WHERE slug=''north'')), world_id=COALESCE(world_id,(SELECT id FROM game_worlds WHERE is_primary)) WHERE campaign_id IS NULL OR world_id IS NULL',t);
    EXECUTE format('ALTER TABLE %I ALTER COLUMN campaign_id SET NOT NULL',t);
    EXECUTE format('ALTER TABLE %I ALTER COLUMN world_id SET NOT NULL',t);
  END LOOP;
END $m0013$;

-- Historical faction/territory rows retain an explicit scope; their owner relationship
-- is also constrained so history cannot point at a relation/event from another campaign.
ALTER TABLE faction_relation_history ADD COLUMN IF NOT EXISTS campaign_id uuid;
ALTER TABLE faction_relation_history ADD COLUMN IF NOT EXISTS world_id uuid;
UPDATE faction_relation_history h
SET campaign_id=fr.campaign_id, world_id=fr.world_id
FROM faction_relations fr
WHERE fr.id=h.relation_id AND (h.campaign_id IS NULL OR h.world_id IS NULL);
ALTER TABLE faction_relation_history ALTER COLUMN campaign_id SET NOT NULL;
ALTER TABLE faction_relation_history ALTER COLUMN world_id SET NOT NULL;

ALTER TABLE territory_history ADD COLUMN IF NOT EXISTS campaign_id uuid;
ALTER TABLE territory_history ADD COLUMN IF NOT EXISTS world_id uuid;
UPDATE territory_history
SET campaign_id=COALESCE(campaign_id,(SELECT id FROM campaigns WHERE slug='north')),
    world_id=COALESCE(world_id,(SELECT id FROM game_worlds WHERE is_primary))
WHERE campaign_id IS NULL OR world_id IS NULL;
ALTER TABLE territory_history ALTER COLUMN campaign_id SET NOT NULL;
ALTER TABLE territory_history ALTER COLUMN world_id SET NOT NULL;

ALTER TABLE calendar_events ADD COLUMN IF NOT EXISTS world_id uuid;
ALTER TABLE calendar_events ADD COLUMN IF NOT EXISTS campaign_id uuid;
UPDATE calendar_events ce SET world_id=c.world_id,
  campaign_id=CASE WHEN ce.adventure_id IS NOT NULL THEN (SELECT id FROM campaigns WHERE slug='north') ELSE ce.campaign_id END
FROM calendars c WHERE c.id=ce.calendar_id AND (ce.world_id IS NULL OR (ce.adventure_id IS NOT NULL AND ce.campaign_id IS NULL));
ALTER TABLE calendar_events ALTER COLUMN world_id SET NOT NULL;
ALTER TABLE calendar_events DROP CONSTRAINT IF EXISTS calendar_events_campaign_requires_adventure_scope;
ALTER TABLE calendar_events ADD CONSTRAINT calendar_events_campaign_requires_adventure_scope CHECK (adventure_id IS NULL OR campaign_id IS NOT NULL);

CREATE UNIQUE INDEX IF NOT EXISTS adventures_id_campaign_world_uidx ON adventures(id,campaign_id,world_id);
CREATE UNIQUE INDEX IF NOT EXISTS adventures_id_world_uidx ON adventures(id,world_id);
CREATE UNIQUE INDEX IF NOT EXISTS expeditions_id_campaign_world_uidx ON expeditions(id,campaign_id,world_id);
CREATE UNIQUE INDEX IF NOT EXISTS expeditions_id_world_uidx ON expeditions(id,world_id);
CREATE UNIQUE INDEX IF NOT EXISTS expeditions_id_map_campaign_world_uidx ON expeditions(id,map_id,campaign_id,world_id);
CREATE UNIQUE INDEX IF NOT EXISTS ledger_transactions_id_campaign_world_uidx ON ledger_transactions(id,campaign_id,world_id);
CREATE UNIQUE INDEX IF NOT EXISTS faction_reputation_log_id_campaign_world_uidx ON faction_reputation_log(id,campaign_id,world_id);
CREATE UNIQUE INDEX IF NOT EXISTS enterprises_id_campaign_world_uidx ON enterprises(id,campaign_id,world_id);
CREATE UNIQUE INDEX IF NOT EXISTS political_events_id_campaign_world_uidx ON political_events(id,campaign_id,world_id);
CREATE UNIQUE INDEX IF NOT EXISTS faction_relations_id_campaign_world_uidx ON faction_relations(id,campaign_id,world_id);
CREATE INDEX IF NOT EXISTS chronicle_entries_campaign_day_idx ON chronicle_entries(campaign_id,world_id,game_day);
CREATE INDEX IF NOT EXISTS exploration_history_campaign_day_idx ON exploration_history(campaign_id,world_id,game_day);
CREATE INDEX IF NOT EXISTS weather_records_campaign_day_idx ON weather_records(campaign_id,world_id,game_day);
CREATE INDEX IF NOT EXISTS character_history_campaign_day_idx ON character_history(campaign_id,world_id,game_day);
CREATE INDEX IF NOT EXISTS faction_reputation_log_campaign_day_idx ON faction_reputation_log(campaign_id,world_id,game_day);
CREATE INDEX IF NOT EXISTS faction_relations_campaign_since_day_idx ON faction_relations(campaign_id,world_id,since_game_day);
CREATE INDEX IF NOT EXISTS political_events_campaign_day_idx ON political_events(campaign_id,world_id,game_day);
CREATE INDEX IF NOT EXISTS territory_control_campaign_since_day_idx ON territory_control(campaign_id,world_id,since_game_day);
CREATE INDEX IF NOT EXISTS territory_history_campaign_day_idx ON territory_history(campaign_id,world_id,game_day);
CREATE INDEX IF NOT EXISTS faction_relation_history_campaign_day_idx ON faction_relation_history(campaign_id,world_id,game_day);
CREATE INDEX IF NOT EXISTS ledger_transactions_campaign_day_idx ON ledger_transactions(campaign_id,world_id,game_day);
CREATE INDEX IF NOT EXISTS adventures_campaign_start_day_idx ON adventures(campaign_id,world_id,start_game_day);
CREATE INDEX IF NOT EXISTS rewards_campaign_day_idx ON rewards(campaign_id,world_id,game_day);
CREATE INDEX IF NOT EXISTS expeditions_campaign_start_day_idx ON expeditions(campaign_id,world_id,start_game_day);
CREATE INDEX IF NOT EXISTS calendar_events_world_campaign_day_idx ON calendar_events(world_id,campaign_id,start_day);

-- Reputation aggregates and mutable faction state are campaign-local, not shared
-- accidentally between campaigns that happen to reference the same world.
ALTER TABLE faction_reputation DROP CONSTRAINT IF EXISTS faction_reputation_pkey;
ALTER TABLE faction_reputation ADD CONSTRAINT faction_reputation_pkey
    PRIMARY KEY (campaign_id, world_id, character_id, faction_id);

ALTER TABLE faction_relations DROP CONSTRAINT IF EXISTS faction_relations_faction_a_faction_b_key;
ALTER TABLE faction_relations DROP CONSTRAINT IF EXISTS faction_relations_campaign_world_pair_key;
ALTER TABLE faction_relations ADD CONSTRAINT faction_relations_campaign_world_pair_key
    UNIQUE (campaign_id, world_id, faction_a, faction_b);

ALTER TABLE territory_control DROP CONSTRAINT IF EXISTS territory_control_pkey;
ALTER TABLE territory_control ADD CONSTRAINT territory_control_pkey
    PRIMARY KEY (campaign_id, world_id, map_id, q, r, faction_id);
DROP INDEX IF EXISTS territory_one_controller;
CREATE UNIQUE INDEX territory_one_controller
    ON territory_control (campaign_id, world_id, map_id, q, r)
    WHERE control_type = 'controlled';

CREATE OR REPLACE FUNCTION apply_reputation_delta() RETURNS trigger LANGUAGE plpgsql AS $m0013$
BEGIN
  PERFORM set_config('app.rep_post', 'on', true);
  INSERT INTO faction_reputation (campaign_id, world_id, character_id, faction_id, value)
  VALUES (NEW.campaign_id, NEW.world_id, NEW.character_id, NEW.faction_id, NEW.delta)
  ON CONFLICT (campaign_id, world_id, character_id, faction_id)
  DO UPDATE SET value = faction_reputation.value + EXCLUDED.value, updated_at = now();
  PERFORM set_config('app.rep_post', 'off', true);
  RETURN NEW;
END $m0013$;


DO $m0013$
DECLARE t text; fk_name text;
BEGIN
  FOREACH t IN ARRAY ARRAY['chronicle_entries','exploration_history','weather_records','character_history','faction_reputation','faction_reputation_log','faction_relations','faction_relation_history','territory_history','political_events','territory_control','ledger_transactions','adventures','rewards','expeditions','enterprises'] LOOP
    fk_name:=t||'_campaign_world_fk';
    IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname=fk_name) THEN
      EXECUTE format('ALTER TABLE %I ADD CONSTRAINT %I FOREIGN KEY(campaign_id,world_id) REFERENCES campaign_worlds(campaign_id,world_id) ON DELETE RESTRICT',t,fk_name);
    END IF;
    EXECUTE format('CREATE INDEX IF NOT EXISTS %I ON %I(campaign_id,world_id)',t||'_campaign_world_idx',t);
  END LOOP;
END $m0013$;

DO $m0013$
BEGIN
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='game_clock_history_adventure_world_fk') THEN
    ALTER TABLE game_clock_history ADD CONSTRAINT game_clock_history_adventure_world_fk
      FOREIGN KEY(adventure_id,world_id) REFERENCES adventures(id,world_id);
  END IF;
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='game_clock_history_expedition_world_fk') THEN
    ALTER TABLE game_clock_history ADD CONSTRAINT game_clock_history_expedition_world_fk
      FOREIGN KEY(expedition_id,world_id) REFERENCES expeditions(id,world_id);
  END IF;
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='faction_relation_history_relation_scope_fk') THEN
    ALTER TABLE faction_relation_history ADD CONSTRAINT faction_relation_history_relation_scope_fk
      FOREIGN KEY(relation_id,campaign_id,world_id) REFERENCES faction_relations(id,campaign_id,world_id);
  END IF;
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='faction_relation_history_event_scope_fk') THEN
    ALTER TABLE faction_relation_history ADD CONSTRAINT faction_relation_history_event_scope_fk
      FOREIGN KEY(cause_event_id,campaign_id,world_id) REFERENCES political_events(id,campaign_id,world_id);
  END IF;
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='territory_history_event_scope_fk') THEN
    ALTER TABLE territory_history ADD CONSTRAINT territory_history_event_scope_fk
      FOREIGN KEY(cause_event_id,campaign_id,world_id) REFERENCES political_events(id,campaign_id,world_id);
  END IF;
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='calendar_events_calendar_world_fk') THEN
    ALTER TABLE calendar_events ADD CONSTRAINT calendar_events_calendar_world_fk FOREIGN KEY(calendar_id,world_id) REFERENCES calendars(id,world_id) ON DELETE RESTRICT;
  END IF;
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='calendar_events_campaign_world_fk') THEN
    ALTER TABLE calendar_events ADD CONSTRAINT calendar_events_campaign_world_fk FOREIGN KEY(campaign_id,world_id) REFERENCES campaign_worlds(campaign_id,world_id) ON DELETE RESTRICT;
  END IF;
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='calendar_events_adventure_scope_fk') THEN
    ALTER TABLE calendar_events ADD CONSTRAINT calendar_events_adventure_scope_fk FOREIGN KEY(adventure_id,campaign_id,world_id) REFERENCES adventures(id,campaign_id,world_id);
  END IF;
END $m0013$;

DO $m0013$
BEGIN
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='chronicle_entries_adventure_scope_fk') THEN
    ALTER TABLE chronicle_entries ADD CONSTRAINT chronicle_entries_adventure_scope_fk FOREIGN KEY(adventure_id,campaign_id,world_id) REFERENCES adventures(id,campaign_id,world_id);
  END IF;
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='chronicle_entries_expedition_scope_fk') THEN
    ALTER TABLE chronicle_entries ADD CONSTRAINT chronicle_entries_expedition_scope_fk FOREIGN KEY(expedition_id,campaign_id,world_id) REFERENCES expeditions(id,campaign_id,world_id);
  END IF;
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='exploration_history_adventure_scope_fk') THEN
    ALTER TABLE exploration_history ADD CONSTRAINT exploration_history_adventure_scope_fk FOREIGN KEY(adventure_id,campaign_id,world_id) REFERENCES adventures(id,campaign_id,world_id);
  END IF;
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='exploration_history_expedition_scope_fk') THEN
    ALTER TABLE exploration_history ADD CONSTRAINT exploration_history_expedition_scope_fk FOREIGN KEY(expedition_id,map_id,campaign_id,world_id) REFERENCES expeditions(id,map_id,campaign_id,world_id);
  END IF;
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='political_events_adventure_scope_fk') THEN
    ALTER TABLE political_events ADD CONSTRAINT political_events_adventure_scope_fk FOREIGN KEY(adventure_id,campaign_id,world_id) REFERENCES adventures(id,campaign_id,world_id);
  END IF;
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='political_events_expedition_scope_fk') THEN
    ALTER TABLE political_events ADD CONSTRAINT political_events_expedition_scope_fk FOREIGN KEY(expedition_id,campaign_id,world_id) REFERENCES expeditions(id,campaign_id,world_id);
  END IF;
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='ledger_transactions_adventure_scope_fk') THEN
    ALTER TABLE ledger_transactions ADD CONSTRAINT ledger_transactions_adventure_scope_fk FOREIGN KEY(adventure_id,campaign_id,world_id) REFERENCES adventures(id,campaign_id,world_id);
  END IF;
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='ledger_transactions_expedition_scope_fk') THEN
    ALTER TABLE ledger_transactions ADD CONSTRAINT ledger_transactions_expedition_scope_fk FOREIGN KEY(expedition_id,campaign_id,world_id) REFERENCES expeditions(id,campaign_id,world_id);
  END IF;
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='ledger_transactions_reversal_scope_fk') THEN
    ALTER TABLE ledger_transactions ADD CONSTRAINT ledger_transactions_reversal_scope_fk FOREIGN KEY(reversal_of,campaign_id,world_id) REFERENCES ledger_transactions(id,campaign_id,world_id);
  END IF;
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='expeditions_adventure_scope_fk') THEN
    ALTER TABLE expeditions ADD CONSTRAINT expeditions_adventure_scope_fk FOREIGN KEY(adventure_id,campaign_id,world_id) REFERENCES adventures(id,campaign_id,world_id);
  END IF;
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='rewards_adventure_scope_fk') THEN
    ALTER TABLE rewards ADD CONSTRAINT rewards_adventure_scope_fk FOREIGN KEY(adventure_id,campaign_id,world_id) REFERENCES adventures(id,campaign_id,world_id);
  END IF;
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='rewards_expedition_scope_fk') THEN
    ALTER TABLE rewards ADD CONSTRAINT rewards_expedition_scope_fk FOREIGN KEY(expedition_id,campaign_id,world_id) REFERENCES expeditions(id,campaign_id,world_id);
  END IF;
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='rewards_transaction_scope_fk') THEN
    ALTER TABLE rewards ADD CONSTRAINT rewards_transaction_scope_fk FOREIGN KEY(transaction_id,campaign_id,world_id) REFERENCES ledger_transactions(id,campaign_id,world_id);
  END IF;
  IF NOT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='faction_reputation_log_reversal_scope_fk') THEN
    ALTER TABLE faction_reputation_log ADD CONSTRAINT faction_reputation_log_reversal_scope_fk FOREIGN KEY(reversal_of,campaign_id,world_id) REFERENCES faction_reputation_log(id,campaign_id,world_id);
  END IF;
END $m0013$;

CREATE OR REPLACE FUNCTION log_relation_change() RETURNS trigger LANGUAGE plpgsql AS $m0013$
BEGIN
  IF TG_OP='UPDATE' AND OLD.standing=NEW.standing AND OLD.kind=NEW.kind THEN RETURN NULL; END IF;
  INSERT INTO faction_relation_history(
    relation_id,old_standing,new_standing,old_kind,new_kind,game_day,cause_event_id,author_id,campaign_id,world_id
  ) VALUES (
    NEW.id,CASE WHEN TG_OP='UPDATE' THEN OLD.standing END,NEW.standing,
    CASE WHEN TG_OP='UPDATE' THEN OLD.kind END,NEW.kind,current_game_day(),app_event(),app_user(),
    NEW.campaign_id,NEW.world_id
  );
  RETURN NULL;
END $m0013$;

CREATE OR REPLACE FUNCTION log_territory_change() RETURNS trigger LANGUAGE plpgsql AS $m0013$
BEGIN
  IF TG_OP='DELETE' THEN
    INSERT INTO territory_history(
      map_id,q,r,faction_id,old_control_type,new_control_type,old_strength,new_strength,
      game_day,cause_event_id,author_id,campaign_id,world_id
    ) VALUES (
      OLD.map_id,OLD.q,OLD.r,OLD.faction_id,OLD.control_type,NULL,OLD.strength,NULL,
      current_game_day(),app_event(),app_user(),OLD.campaign_id,OLD.world_id
    );
    RETURN OLD;
  END IF;
  IF TG_OP='UPDATE' AND OLD.control_type=NEW.control_type AND OLD.strength=NEW.strength THEN RETURN NULL; END IF;
  INSERT INTO territory_history(
    map_id,q,r,faction_id,old_control_type,new_control_type,old_strength,new_strength,
    game_day,cause_event_id,author_id,campaign_id,world_id
  ) VALUES (
    NEW.map_id,NEW.q,NEW.r,NEW.faction_id,
    CASE WHEN TG_OP='UPDATE' THEN OLD.control_type END,NEW.control_type,
    CASE WHEN TG_OP='UPDATE' THEN OLD.strength END,NEW.strength,
    current_game_day(),app_event(),app_user(),NEW.campaign_id,NEW.world_id
  );
  RETURN NULL;
END $m0013$;

CREATE OR REPLACE FUNCTION active_campaign_id() RETURNS uuid LANGUAGE sql STABLE AS $m0013$
  SELECT active_campaign_id FROM application_state WHERE singleton_id=1
$m0013$;
CREATE OR REPLACE FUNCTION active_campaign_world_id() RETURNS uuid LANGUAGE sql STABLE AS $m0013$
  SELECT cw.world_id FROM application_state app
  JOIN campaign_worlds cw ON cw.campaign_id=app.active_campaign_id AND cw.is_default
  WHERE app.singleton_id=1
$m0013$;

DO $m0013$
DECLARE t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['chronicle_entries','exploration_history','weather_records','character_history','faction_reputation','faction_reputation_log','faction_relations','faction_relation_history','territory_history','political_events','territory_control','ledger_transactions','adventures','rewards','expeditions','enterprises'] LOOP
    EXECUTE format('ALTER TABLE %I ALTER COLUMN campaign_id SET DEFAULT active_campaign_id()',t);
    EXECUTE format('ALTER TABLE %I ALTER COLUMN world_id SET DEFAULT active_campaign_world_id()',t);
  END LOOP;
END $m0013$;

CREATE OR REPLACE FUNCTION set_calendar_event_world() RETURNS trigger LANGUAGE plpgsql AS $m0013$
BEGIN
  IF TG_OP='INSERT' THEN
    SELECT world_id INTO NEW.world_id FROM calendars WHERE id=NEW.calendar_id;
  ELSIF NEW.calendar_id IS DISTINCT FROM OLD.calendar_id THEN
    SELECT world_id INTO NEW.world_id FROM calendars WHERE id=NEW.calendar_id;
  END IF;
  RETURN NEW;
END $m0013$;
DROP TRIGGER IF EXISTS trg_calendar_event_world ON calendar_events;
CREATE TRIGGER trg_calendar_event_world BEFORE INSERT OR UPDATE OF calendar_id ON calendar_events
FOR EACH ROW EXECUTE FUNCTION set_calendar_event_world();
ALTER TABLE calendar_events ALTER COLUMN campaign_id SET DEFAULT active_campaign_id();

CREATE OR REPLACE FUNCTION current_game_day() RETURNS bigint LANGUAGE sql STABLE AS $m0013$
  SELECT gc.current_day
  FROM application_state app
  JOIN campaign_worlds cw ON cw.campaign_id=app.active_campaign_id AND cw.is_default
  JOIN game_clock gc ON gc.world_id=cw.world_id
  WHERE app.singleton_id=1
$m0013$;
COMMIT;
