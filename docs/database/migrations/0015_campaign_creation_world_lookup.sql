-- 0015: grant the runtime role the minimum lookup access required to create campaigns.
-- Forward-only and safe to re-run. Apply after 0002–0014.
BEGIN;

-- game_worlds is created by migration 0011, after the bootstrap's
-- GRANT SELECT ON ALL TABLES. Grant only the columns used by campaign creation.
GRANT SELECT (id, slug) ON game_worlds TO foundry_api;

COMMIT;
