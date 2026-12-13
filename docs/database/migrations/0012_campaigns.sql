-- 0012: campaign aggregates, many-to-many world membership and one application-wide active campaign.
-- Forward-only and safe to re-run. Apply after 0002–0011.
BEGIN;
CREATE TABLE IF NOT EXISTS campaigns (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), slug text NOT NULL UNIQUE, name text NOT NULL,
 description text NOT NULL DEFAULT '', status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','archived')),
 created_by uuid REFERENCES users(id), created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS campaign_worlds (
 campaign_id uuid NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
 world_id uuid NOT NULL REFERENCES game_worlds(id) ON DELETE RESTRICT,
 is_default boolean NOT NULL DEFAULT false, created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY (campaign_id, world_id)
);
CREATE UNIQUE INDEX IF NOT EXISTS campaign_worlds_one_default ON campaign_worlds (campaign_id) WHERE is_default;
CREATE INDEX IF NOT EXISTS campaign_worlds_by_world ON campaign_worlds (world_id, campaign_id);
CREATE OR REPLACE FUNCTION ensure_campaign_world_membership() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE target_campaign uuid; member_count integer; default_count integer;
BEGIN
 target_campaign := CASE WHEN TG_OP='DELETE' THEN OLD.campaign_id ELSE NEW.campaign_id END;
 IF NOT EXISTS (SELECT 1 FROM campaigns WHERE id=target_campaign) THEN RETURN NULL; END IF;
 SELECT count(*),count(*) FILTER (WHERE is_default) INTO member_count,default_count
 FROM campaign_worlds WHERE campaign_id=target_campaign;
 IF member_count=0 OR default_count<>1 THEN
  RAISE EXCEPTION 'campaign % must have at least one world and exactly one default world',target_campaign USING ERRCODE='check_violation';
 END IF;
 RETURN NULL;
END $$;
DROP TRIGGER IF EXISTS trg_campaign_worlds_membership_complete ON campaign_worlds;
CREATE CONSTRAINT TRIGGER trg_campaign_worlds_membership_complete
AFTER INSERT OR UPDATE OR DELETE ON campaign_worlds DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW EXECUTE FUNCTION ensure_campaign_world_membership();
CREATE TABLE IF NOT EXISTS application_state (
 singleton_id smallint PRIMARY KEY DEFAULT 1 CHECK (singleton_id=1),
 active_campaign_id uuid NOT NULL REFERENCES campaigns(id) ON DELETE RESTRICT,
 updated_by uuid REFERENCES users(id), updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE OR REPLACE FUNCTION guard_application_campaign_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='DELETE' THEN
  RAISE EXCEPTION 'application state singleton cannot be deleted' USING ERRCODE='integrity_constraint_violation';
 END IF;
 IF NEW.active_campaign_id IS DISTINCT FROM OLD.active_campaign_id THEN
  IF current_setting('app.campaign_write',true) IS DISTINCT FROM 'on'
   OR NULLIF(current_setting('app.user_id',true),'') IS NULL
   OR NEW.updated_by::text IS DISTINCT FROM current_setting('app.user_id',true) THEN
   RAISE EXCEPTION 'active campaign changes require an authorized application transaction' USING ERRCODE='insufficient_privilege';
  END IF;
  IF NOT EXISTS (SELECT 1 FROM campaigns c WHERE c.id=NEW.active_campaign_id AND c.status='active') THEN
   RAISE EXCEPTION 'the selected campaign is not active' USING ERRCODE='check_violation';
  END IF;
  IF NOT EXISTS (SELECT 1 FROM campaign_worlds cw WHERE cw.campaign_id=NEW.active_campaign_id AND cw.is_default) THEN
   RAISE EXCEPTION 'the selected campaign has no default world' USING ERRCODE='check_violation';
  END IF;
 END IF;
 RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS trg_guard_application_campaign_change ON application_state;
CREATE TRIGGER trg_guard_application_campaign_change BEFORE UPDATE OR DELETE ON application_state
FOR EACH ROW EXECUTE FUNCTION guard_application_campaign_change();
INSERT INTO campaigns (id,slug,name,description,status)
VALUES ('00120000-0000-4000-8000-000000000001','north','Северное Королевство','Основная кампания Северного Королевства','active')
ON CONFLICT (slug) DO NOTHING;
-- Do not reset a default world chosen later by an administrator when this migration is re-run.
INSERT INTO campaign_worlds (campaign_id,world_id,is_default)
SELECT c.id,gw.id,true FROM campaigns c CROSS JOIN game_worlds gw WHERE c.slug='north' AND gw.is_primary
ON CONFLICT (campaign_id,world_id) DO NOTHING;
INSERT INTO application_state (singleton_id,active_campaign_id)
SELECT 1,id FROM campaigns WHERE slug='north' ON CONFLICT (singleton_id) DO NOTHING;
GRANT SELECT ON campaigns,campaign_worlds,application_state TO foundry_api;
GRANT UPDATE (active_campaign_id,updated_by,updated_at) ON application_state TO foundry_api;
COMMIT;
