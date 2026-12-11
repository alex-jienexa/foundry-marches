-- 0020: надёжное обновление Discord-анонсов и уведомления о жизненном цикле приключений.
-- События создаются в той же транзакции, что и изменение данных; доставка выполняется worker-ом.

BEGIN;

ALTER TABLE adventures
  ADD COLUMN IF NOT EXISTS discord_announcement_guild_id text,
  ADD COLUMN IF NOT EXISTS discord_announcement_channel_id text,
  ADD COLUMN IF NOT EXISTS discord_announcement_message_id text,
  ADD COLUMN IF NOT EXISTS discord_announcement_updated_at timestamptz;

DO $m0020$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conrelid = 'adventures'::regclass
      AND conname = 'adventures_discord_announcement_ref_check'
  ) THEN
    ALTER TABLE adventures
      ADD CONSTRAINT adventures_discord_announcement_ref_check
      CHECK (
        (discord_announcement_guild_id IS NULL
          AND discord_announcement_channel_id IS NULL
          AND discord_announcement_message_id IS NULL)
        OR
        (discord_announcement_guild_id IS NOT NULL
          AND discord_announcement_channel_id IS NOT NULL
          AND discord_announcement_message_id IS NOT NULL)
      );
  END IF;
END
$m0020$;

GRANT UPDATE (
  discord_announcement_guild_id, discord_announcement_channel_id,
  discord_announcement_message_id, discord_announcement_updated_at
) ON adventures TO foundry_api;

CREATE INDEX IF NOT EXISTS event_outbox_adventure_discord_pending_idx
  ON event_outbox (id)
  WHERE kind IN (
    'adventure.signup.offered', 'adventure.signup.expired',
    'adventure.signup.created', 'adventure.signup.requeued',
    'adventure.signup.withdrawn', 'adventure.signup.accepted',
    'adventure.signup.declined', 'adventure.signup.removed',
    'adventure.signup.cancelled', 'adventure.lifecycle.notification',
    'adventure.announcement.updated'
  ) AND discord_delivered_at IS NULL;

CREATE OR REPLACE FUNCTION enqueue_adventure_signup_discord_events()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
BEGIN
  IF TG_OP = 'UPDATE' AND NEW.state IS DISTINCT FROM OLD.state THEN
    IF NEW.state = 'removed' THEN
      INSERT INTO event_outbox(kind, entity_type, entity_id, payload)
      VALUES ('adventure.signup.removed', 'adventure_signup', NEW.id,
              jsonb_build_object('adventure_id', NEW.adventure_id, 'signup_id', NEW.id,
                                 'user_id', NEW.user_id, 'reason', NEW.decision_reason));
    ELSIF NEW.state = 'withdrawn'
      AND current_setting('app.adventure_lifecycle_transition', true) = 'on' THEN
      INSERT INTO event_outbox(kind, entity_type, entity_id, payload)
      VALUES ('adventure.signup.cancelled', 'adventure_signup', NEW.id,
              jsonb_build_object('adventure_id', NEW.adventure_id, 'signup_id', NEW.id,
                                 'user_id', NEW.user_id, 'reason', app_reason()));
    END IF;
  END IF;

  IF TG_OP = 'INSERT' OR NEW.state IS DISTINCT FROM OLD.state THEN
    INSERT INTO event_outbox(kind, entity_type, entity_id, payload)
    VALUES ('adventure.announcement.updated', 'adventure', NEW.adventure_id,
            jsonb_build_object('adventure_id', NEW.adventure_id, 'cause', 'signup'));
  END IF;
  RETURN NEW;
END
$$;

DROP TRIGGER IF EXISTS trg_adventure_signup_discord_events ON adventure_signups;
CREATE TRIGGER trg_adventure_signup_discord_events
AFTER INSERT OR UPDATE OF state ON adventure_signups
FOR EACH ROW EXECUTE FUNCTION enqueue_adventure_signup_discord_events();

CREATE OR REPLACE FUNCTION enqueue_adventure_lifecycle_discord_events()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_schedule_changed boolean;
  v_public_changed boolean;
  v_change_kind text;
BEGIN
  v_schedule_changed :=
    OLD.starts_at IS DISTINCT FROM NEW.starts_at
    OR OLD.duration_min IS DISTINCT FROM NEW.duration_min
    OR OLD.start_game_day IS DISTINCT FROM NEW.start_game_day
    OR OLD.end_game_day IS DISTINCT FROM NEW.end_game_day;

  v_public_changed :=
    OLD.status IS DISTINCT FROM NEW.status
    OR OLD.title IS DISTINCT FROM NEW.title
    OR OLD.description IS DISTINCT FROM NEW.description
    OR OLD.hook IS DISTINCT FROM NEW.hook
    OR OLD.meeting_place IS DISTINCT FROM NEW.meeting_place
    OR OLD.min_level IS DISTINCT FROM NEW.min_level
    OR OLD.max_level IS DISTINCT FROM NEW.max_level
    OR OLD.seats IS DISTINCT FROM NEW.seats
    OR v_schedule_changed;

  IF NOT v_public_changed THEN
    RETURN NEW;
  END IF;

  INSERT INTO event_outbox(kind, entity_type, entity_id, payload)
  VALUES ('adventure.announcement.updated', 'adventure', NEW.id,
          jsonb_build_object('adventure_id', NEW.id, 'cause', 'adventure'));

  IF v_schedule_changed THEN
    v_change_kind := 'schedule_changed';
  ELSIF NEW.status = 'completed' AND OLD.status IS DISTINCT FROM NEW.status THEN
    v_change_kind := 'completed';
  ELSIF NEW.status = 'cancelled' AND OLD.status IS DISTINCT FROM NEW.status THEN
    v_change_kind := 'cancelled';
  END IF;

  IF v_change_kind IS NOT NULL THEN
    INSERT INTO event_outbox(kind, entity_type, entity_id, payload)
    SELECT 'adventure.lifecycle.notification', 'adventure', NEW.id,
           jsonb_build_object('adventure_id', NEW.id, 'recipient_user_id', recipients.user_id,
                              'event_type', v_change_kind, 'reason', app_reason())
    FROM (
      SELECT NEW.gm_user_id AS user_id
      UNION
      SELECT s.user_id
      FROM adventure_signups s
      WHERE s.adventure_id = NEW.id
        AND s.state IN ('pending_confirmation', 'confirmed', 'offered', 'queued')
    ) recipients
    WHERE recipients.user_id IS NOT NULL;
  END IF;

  RETURN NEW;
END
$$;

DROP TRIGGER IF EXISTS trg_adventure_lifecycle_discord_events ON adventures;
CREATE TRIGGER trg_adventure_lifecycle_discord_events
AFTER UPDATE ON adventures
FOR EACH ROW EXECUTE FUNCTION enqueue_adventure_lifecycle_discord_events();

-- Keep migration 0018's offer-only contract intact. The extended event feed
-- uses a versioned function so replaying the migration chain never downgrades
-- or changes the return type of the original function.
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
           e.payload->>'reason' AS notification_reason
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

CREATE OR REPLACE FUNCTION complete_adventure_discord_notification(
  p_event_id bigint, p_lease_token uuid, p_delivered boolean, p_error text DEFAULT NULL
)
RETURNS boolean
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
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

REVOKE ALL ON FUNCTION claim_adventure_discord_notifications_v2(integer) FROM PUBLIC;
REVOKE ALL ON FUNCTION complete_adventure_discord_notification(bigint, uuid, boolean, text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION claim_adventure_discord_notifications_v2(integer) TO foundry_api;
GRANT EXECUTE ON FUNCTION complete_adventure_discord_notification(bigint, uuid, boolean, text) TO foundry_api;

COMMIT;
