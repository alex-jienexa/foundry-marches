-- 0021: надёжная маршрутизация событий Discord и регистрация публичного анонса.
-- Forward-only: migration 0020 не переписывается.
BEGIN;
CREATE INDEX IF NOT EXISTS event_outbox_adventure_discord_all_pending_idx ON event_outbox(id)
WHERE kind IN ('adventure.signup.offered','adventure.signup.expired','adventure.signup.created',
 'adventure.signup.requeued','adventure.signup.withdrawn','adventure.signup.accepted',
 'adventure.signup.declined','adventure.signup.removed','adventure.signup.cancelled',
 'adventure.lifecycle.notification','adventure.announcement.updated') AND discord_delivered_at IS NULL;
CREATE OR REPLACE FUNCTION claim_adventure_discord_notifications_v2(p_limit integer DEFAULT 25)
RETURNS TABLE (
  event_id bigint,
  lease_token uuid,
  event_kind text,
  discord_user_id text,
  adventure_id uuid,
  adventure_title text,
  description text,
  hook text,
  meeting_place text,
  adventure_status text,
  starts_at timestamptz,
  duration_min integer,
  min_level integer,
  max_level integer,
  seats integer,
  occupied integer,
  signup_id uuid,
  character_name text,
  offer_expires_at timestamptz,
  notification_reason text,
  announcement_guild_id text,
  announcement_channel_id text,
  announcement_message_id text
)
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
  WITH candidates AS (
    SELECT e.id,
           e.kind,
           COALESCE(NULLIF(e.payload->>'adventure_id', '')::uuid, e.entity_id) AS adventure_id,
           NULLIF(e.payload->>'signup_id', '')::uuid AS signup_id,
           CASE
             WHEN e.kind IN ('adventure.signup.offered', 'adventure.signup.expired')
               THEN NULLIF(e.payload->>'user_id', '')::uuid
             WHEN e.kind IN ('adventure.signup.created', 'adventure.signup.requeued',
                             'adventure.signup.withdrawn', 'adventure.signup.accepted',
                             'adventure.signup.declined')
               THEN a.gm_user_id
             WHEN e.kind IN ('adventure.signup.removed', 'adventure.signup.cancelled')
               THEN NULLIF(e.payload->>'user_id', '')::uuid
             WHEN e.kind = 'adventure.lifecycle.notification'
               THEN NULLIF(e.payload->>'recipient_user_id', '')::uuid
             ELSE NULL
           END AS recipient_user_id,
           CASE WHEN e.payload->>'event_type' IS NOT NULL
          THEN e.payload->>'event_type' || E'\n' || COALESCE(e.payload->>'reason','')
          ELSE e.payload->>'reason' END AS notification_reason
    FROM event_outbox e
    LEFT JOIN adventures a
      ON a.id = COALESCE(NULLIF(e.payload->>'adventure_id', '')::uuid, e.entity_id)
    WHERE e.kind IN (
      'adventure.signup.offered', 'adventure.signup.expired',
      'adventure.signup.created', 'adventure.signup.requeued',
      'adventure.signup.withdrawn', 'adventure.signup.accepted',
      'adventure.signup.declined', 'adventure.signup.removed',
      'adventure.signup.cancelled', 'adventure.lifecycle.notification',
      'adventure.announcement.updated'
    )
      AND e.discord_delivered_at IS NULL
      AND (e.kind <> 'adventure.announcement.updated' OR EXISTS (
        SELECT 1 FROM adventures announced
        WHERE announced.id = COALESCE(NULLIF(e.payload->>'adventure_id','')::uuid,e.entity_id)
          AND announced.discord_announcement_message_id IS NOT NULL
      ))
      AND (e.discord_delivery_lease_until IS NULL OR e.discord_delivery_lease_until < now())
      AND (
        e.kind <> 'adventure.signup.offered'
        OR EXISTS (
          SELECT 1 FROM adventure_signups s
          WHERE s.id = NULLIF(e.payload->>'signup_id', '')::uuid
            AND s.state = 'offered'
            AND s.offer_expires_at > now()
            AND s.offer_expires_at = (e.payload->>'expires_at')::timestamptz
        )
      )
      AND (
        e.kind <> 'adventure.signup.expired'
        OR EXISTS (
          SELECT 1 FROM adventure_signups s
          WHERE s.id = NULLIF(e.payload->>'signup_id', '')::uuid
            AND s.state = 'expired'
        )
      )
      AND (
        e.kind <> 'adventure.signup.removed'
        OR EXISTS (
          SELECT 1 FROM adventure_signups s
          WHERE s.id = NULLIF(e.payload->>'signup_id', '')::uuid
            AND s.state = 'removed'
        )
      )
      AND (
        e.kind = 'adventure.announcement.updated'
        OR EXISTS (
          SELECT 1 FROM discord_accounts da
          WHERE da.user_id = CASE
            WHEN e.kind IN ('adventure.signup.offered', 'adventure.signup.expired')
              THEN NULLIF(e.payload->>'user_id', '')::uuid
            WHEN e.kind IN ('adventure.signup.created', 'adventure.signup.requeued',
                            'adventure.signup.withdrawn', 'adventure.signup.accepted',
                            'adventure.signup.declined')
              THEN a.gm_user_id
            WHEN e.kind IN ('adventure.signup.removed', 'adventure.signup.cancelled')
              THEN NULLIF(e.payload->>'user_id', '')::uuid
            WHEN e.kind = 'adventure.lifecycle.notification'
              THEN NULLIF(e.payload->>'recipient_user_id', '')::uuid
            ELSE NULL
          END AND da.in_guild = true
        )
      )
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
  SELECT c.id, cl.discord_delivery_lease_token, c.kind, da.discord_id::text,
         a.id, a.title, a.description, a.hook, a.meeting_place, a.status,
         a.starts_at, a.duration_min, a.min_level, a.max_level, a.seats,
         (SELECT count(*)::integer FROM adventure_signups s
          WHERE s.adventure_id = a.id
            AND s.state IN ('pending_confirmation', 'confirmed', 'offered')),
         c.signup_id, ch.name, signup.offer_expires_at, c.notification_reason,
         a.discord_announcement_guild_id, a.discord_announcement_channel_id,
         a.discord_announcement_message_id
  FROM candidates c
  JOIN claimed cl ON cl.id = c.id
  JOIN adventures a ON a.id = c.adventure_id
  LEFT JOIN adventure_signups signup ON signup.id = c.signup_id
  LEFT JOIN characters ch ON ch.id = signup.character_id
  LEFT JOIN discord_accounts da ON da.user_id = c.recipient_user_id AND da.in_guild = true
$$;

CREATE OR REPLACE FUNCTION register_adventure_discord_announcement(
  p_adventure_id uuid, p_guild_id text, p_channel_id text, p_message_id text
)
RETURNS void
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE v_user_id uuid := NULLIF(current_setting('app.user_id', true), '')::uuid; v_status text;
BEGIN
  IF v_user_id IS NULL THEN RAISE EXCEPTION 'app.user_id is required'; END IF;
  IF COALESCE(trim(p_guild_id),'')='' OR COALESCE(trim(p_channel_id),'')='' OR COALESCE(trim(p_message_id),'')='' THEN
    RAISE EXCEPTION 'Discord announcement identifiers are required';
  END IF;
  SELECT a.status INTO v_status FROM adventures a
  JOIN application_state st ON st.singleton_id=1 AND st.active_campaign_id=a.campaign_id
  WHERE a.id=p_adventure_id FOR UPDATE OF a;
  IF NOT FOUND THEN RAISE EXCEPTION 'adventure is not in the active campaign'; END IF;
  IF v_status <> 'registration_open' THEN RAISE EXCEPTION 'registration must be open'; END IF;
  UPDATE adventures SET discord_announcement_guild_id=trim(p_guild_id),
    discord_announcement_channel_id=trim(p_channel_id), discord_announcement_message_id=trim(p_message_id),
    discord_announcement_updated_at=now(), updated_at=now() WHERE id=p_adventure_id;
  INSERT INTO event_outbox(kind,entity_type,entity_id,payload)
  VALUES ('adventure.announcement.updated','adventure',p_adventure_id,
    jsonb_build_object('adventure_id',p_adventure_id,'cause','announcement_registered'));
END;
$$;
REVOKE ALL ON FUNCTION register_adventure_discord_announcement(uuid,text,text,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION register_adventure_discord_announcement(uuid,text,text,text) TO foundry_api;

COMMIT;
