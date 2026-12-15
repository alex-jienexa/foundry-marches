-- 0027: личный inbox уведомлений на основе существующего event_outbox.
-- Событие домена, доставка Discord и прочтение пользователем — независимые состояния.
BEGIN;

CREATE TABLE IF NOT EXISTS user_notifications (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  source_event_id bigint NOT NULL REFERENCES event_outbox(id) ON DELETE CASCADE,
  event_kind text NOT NULL,
  event_type text NOT NULL DEFAULT '',
  adventure_id uuid,
  signup_id uuid,
  needs_action boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  read_at timestamptz,
  UNIQUE (source_event_id, user_id)
);

CREATE INDEX IF NOT EXISTS user_notifications_user_timeline_idx
  ON user_notifications(user_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS user_notifications_unread_idx
  ON user_notifications(user_id, created_at DESC)
  WHERE read_at IS NULL;

CREATE OR REPLACE FUNCTION enqueue_user_adventure_notification()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_user_id uuid;
  v_gm_user_id uuid;
  v_adventure_id uuid;
  v_signup_id uuid;
BEGIN
  IF NEW.kind NOT IN (
    'adventure.signup.offered', 'adventure.signup.expired',
    'adventure.signup.created', 'adventure.signup.requeued',
    'adventure.signup.withdrawn', 'adventure.signup.accepted',
    'adventure.signup.declined', 'adventure.signup.removed',
    'adventure.signup.cancelled', 'adventure.lifecycle.notification'
  ) THEN
    RETURN NEW;
  END IF;

  v_adventure_id := COALESCE(NULLIF(NEW.payload->>'adventure_id', '')::uuid, NEW.entity_id);
  v_signup_id := NULLIF(NEW.payload->>'signup_id', '')::uuid;

  CASE NEW.kind
    WHEN 'adventure.signup.offered', 'adventure.signup.expired',
         'adventure.signup.removed', 'adventure.signup.cancelled' THEN
      v_user_id := NULLIF(NEW.payload->>'user_id', '')::uuid;
    WHEN 'adventure.lifecycle.notification' THEN
      v_user_id := NULLIF(NEW.payload->>'recipient_user_id', '')::uuid;
    ELSE
      v_user_id := NULLIF(NEW.payload->>'user_id', '')::uuid;
      SELECT a.gm_user_id INTO v_gm_user_id
      FROM adventures a
      WHERE a.id = v_adventure_id;
  END CASE;

  IF v_user_id IS NOT NULL THEN
    INSERT INTO user_notifications(
      user_id, source_event_id, event_kind, event_type,
      adventure_id, signup_id, needs_action, created_at
    )
    VALUES (
      v_user_id, NEW.id, NEW.kind, COALESCE(NEW.payload->>'event_type', ''),
      v_adventure_id, v_signup_id, NEW.kind = 'adventure.signup.offered', NEW.created_at
    )
    ON CONFLICT (source_event_id, user_id) DO NOTHING;
  END IF;

  IF v_gm_user_id IS NOT NULL AND v_gm_user_id IS DISTINCT FROM v_user_id THEN
    INSERT INTO user_notifications(
      user_id, source_event_id, event_kind, event_type,
      adventure_id, signup_id, needs_action, created_at
    )
    VALUES (
      v_gm_user_id, NEW.id, NEW.kind, COALESCE(NEW.payload->>'event_type', ''),
      v_adventure_id, v_signup_id, false, NEW.created_at
    )
    ON CONFLICT (source_event_id, user_id) DO NOTHING;
  END IF;

  RETURN NEW;
END
$$;

DROP TRIGGER IF EXISTS trg_user_adventure_notification ON event_outbox;
CREATE TRIGGER trg_user_adventure_notification
AFTER INSERT ON event_outbox
FOR EACH ROW EXECUTE FUNCTION enqueue_user_adventure_notification();

REVOKE ALL ON TABLE user_notifications FROM PUBLIC;
GRANT SELECT ON TABLE user_notifications TO foundry_api;
GRANT UPDATE (read_at) ON TABLE user_notifications TO foundry_api;
REVOKE ALL ON FUNCTION enqueue_user_adventure_notification() FROM PUBLIC;

COMMIT;
