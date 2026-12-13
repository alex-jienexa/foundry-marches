BEGIN;

ALTER TABLE event_outbox
  ADD COLUMN IF NOT EXISTS discord_delivery_attempts integer NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS discord_delivery_lease_until timestamptz,
  ADD COLUMN IF NOT EXISTS discord_delivery_lease_token uuid,
  ADD COLUMN IF NOT EXISTS discord_delivered_at timestamptz,
  ADD COLUMN IF NOT EXISTS discord_delivery_error text;

CREATE INDEX IF NOT EXISTS event_outbox_adventure_discord_pending_idx
  ON event_outbox (id)
  WHERE kind = 'adventure.signup.offered' AND discord_delivered_at IS NULL;

CREATE OR REPLACE FUNCTION claim_adventure_discord_notifications(p_limit integer DEFAULT 25)
RETURNS TABLE (
  event_id bigint, lease_token uuid, discord_user_id text, adventure_id uuid,
  adventure_title text, signup_id uuid, character_name text, offer_expires_at timestamptz
)
LANGUAGE sql SECURITY DEFINER SET search_path = pg_catalog, public
AS $$
  WITH candidates AS (
    SELECT e.id, (e.payload->>'user_id')::uuid AS user_id,
           (e.payload->>'adventure_id')::uuid AS adventure_id,
           (e.payload->>'signup_id')::uuid AS signup_id
    FROM event_outbox e
    JOIN adventure_signups s ON s.id = (e.payload->>'signup_id')::uuid
    WHERE e.kind = 'adventure.signup.offered'
      AND e.discord_delivered_at IS NULL
      AND (e.discord_delivery_lease_until IS NULL OR e.discord_delivery_lease_until < now())
      AND s.state = 'offered' AND s.offer_expires_at > now()
      AND (e.payload->>'expires_at')::timestamptz = s.offer_expires_at
    ORDER BY e.id
    LIMIT GREATEST(1, LEAST(COALESCE(p_limit, 25), 100))
    FOR UPDATE OF e SKIP LOCKED
  ),
  claimed AS (
    UPDATE event_outbox e
    SET discord_delivery_lease_until = now() + interval '2 minutes',
        discord_delivery_lease_token = gen_random_uuid(),
        discord_delivery_attempts = e.discord_delivery_attempts + 1,
        discord_delivery_error = NULL
    FROM candidates c
    WHERE e.id = c.id
    RETURNING e.id, e.discord_delivery_lease_token
  )
  SELECT c.id, cl.discord_delivery_lease_token, da.discord_id::text, c.adventure_id,
         a.title::text, c.signup_id, ch.name::text, s.offer_expires_at
  FROM candidates c
  JOIN claimed cl ON cl.id = c.id
  JOIN adventures a ON a.id = c.adventure_id
  JOIN adventure_signups s ON s.id = c.signup_id
  JOIN characters ch ON ch.id = s.character_id
  JOIN discord_accounts da ON da.user_id = c.user_id AND da.in_guild = true
$$;

CREATE OR REPLACE FUNCTION complete_adventure_discord_notification(
  p_event_id bigint, p_lease_token uuid, p_delivered boolean, p_error text DEFAULT NULL
)
RETURNS boolean
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, public
AS $$
DECLARE v_updated integer;
BEGIN
  UPDATE event_outbox
  SET discord_delivered_at = CASE WHEN p_delivered THEN now() ELSE NULL END,
      discord_delivery_lease_until = CASE WHEN p_delivered THEN NULL ELSE now() + interval '30 seconds' END,
      discord_delivery_lease_token = NULL,
      discord_delivery_error = CASE WHEN p_delivered THEN NULL ELSE left(COALESCE(p_error, 'Discord delivery failed'), 1000) END
  WHERE id = p_event_id AND discord_delivered_at IS NULL
    AND discord_delivery_lease_token = p_lease_token
    AND discord_delivery_lease_until > now();
  GET DIAGNOSTICS v_updated = ROW_COUNT;
  RETURN v_updated = 1;
END
$$;

REVOKE ALL ON FUNCTION claim_adventure_discord_notifications(integer) FROM PUBLIC;
REVOKE ALL ON FUNCTION complete_adventure_discord_notification(bigint, uuid, boolean, text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION claim_adventure_discord_notifications(integer) TO foundry_api;
GRANT EXECUTE ON FUNCTION complete_adventure_discord_notification(bigint, uuid, boolean, text) TO foundry_api;

COMMIT;
