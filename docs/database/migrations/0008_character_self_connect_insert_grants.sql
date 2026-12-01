-- Allow player self-connect to create a pending application character.
-- Keep INSERT privileges restricted to the exact application-owned columns.

GRANT INSERT (owner_user_id, status)
    ON TABLE characters TO foundry_api;