-- 0014: audited Discord management of campaign and calendar metadata.
-- Forward-only and safe to re-run. Apply after 0002–0013.
BEGIN;

ALTER TABLE calendars
    ADD COLUMN IF NOT EXISTS description text NOT NULL DEFAULT '';

-- Campaign metadata is editable by settings.manage; slug/status remain immutable
-- through the Discord API. Membership creation is allowed only as part of campaign creation.
GRANT INSERT (slug, name, description, status, created_by)
    ON campaigns TO foundry_api;
GRANT UPDATE (name, description, updated_at)
    ON campaigns TO foundry_api;
GRANT INSERT (campaign_id, world_id, is_default)
    ON campaign_worlds TO foundry_api;

-- Calendar identity and rules are deliberately not writable here. Only presentation
-- metadata may be edited; calendar_versions and their rule tables remain immutable.
GRANT UPDATE (name, year_name, epoch_name, description, updated_at)
    ON calendars TO foundry_api;

COMMIT;
