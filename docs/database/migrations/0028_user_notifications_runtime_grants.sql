-- 0028: explicitly repair runtime inbox privileges on installations where 0027
-- was applied with a different owner/grant state. Keep the write surface narrow.
BEGIN;

REVOKE ALL ON TABLE user_notifications FROM PUBLIC;
GRANT SELECT ON TABLE user_notifications TO foundry_api;
GRANT UPDATE (read_at) ON TABLE user_notifications TO foundry_api;

COMMIT;
