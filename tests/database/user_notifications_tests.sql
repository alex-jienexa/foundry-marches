BEGIN;

DO $$
DECLARE
  v_user_id uuid;
  v_total integer;
  v_unread integer;
  v_action_required integer;
  v_other_user_id uuid;
  v_updated integer;
BEGIN
  INSERT INTO users(display_name, status)
  VALUES ('CI notification fixture', 'active')
  RETURNING id INTO v_user_id;

  INSERT INTO event_outbox(kind, entity_type, entity_id, payload)
  VALUES (
    'adventure.lifecycle.notification', 'adventure', NULL,
    jsonb_build_object('recipient_user_id', v_user_id::text, 'event_type', 'schedule_changed')
  );

  INSERT INTO event_outbox(kind, entity_type, entity_id, payload)
  VALUES (
    'adventure.signup.offered', 'adventure_signup', NULL,
    jsonb_build_object('user_id', v_user_id::text, 'signup_id', gen_random_uuid()::text)
  );

  SELECT count(*), count(*) FILTER (WHERE read_at IS NULL),
         count(*) FILTER (WHERE needs_action)
  INTO v_total, v_unread, v_action_required
  FROM user_notifications
  WHERE user_id = v_user_id;

  IF v_total <> 2 OR v_unread <> 2 OR v_action_required <> 1 THEN
    RAISE EXCEPTION 'inbox trigger mismatch: total %, unread %, action-required %',
      v_total, v_unread, v_action_required;
  END IF;

  -- Replaying the same source event for the same recipient is idempotent.
  INSERT INTO user_notifications(
    user_id, source_event_id, event_kind, event_type, adventure_id,
    signup_id, needs_action, created_at
  )
  SELECT user_id, source_event_id, event_kind, event_type, adventure_id,
         signup_id, needs_action, created_at
  FROM user_notifications
  WHERE user_id = v_user_id AND needs_action = true
  ON CONFLICT (source_event_id, user_id) DO NOTHING;

  SELECT count(*) INTO v_total FROM user_notifications WHERE user_id = v_user_id;
  IF v_total <> 2 THEN
    RAISE EXCEPTION 'replayed source event created a duplicate inbox row';
  END IF;

  INSERT INTO users(display_name, status)
  VALUES ('CI other notification user', 'active')
  RETURNING id INTO v_other_user_id;

  UPDATE user_notifications
  SET read_at = now()
  WHERE id = (SELECT id FROM user_notifications WHERE user_id = v_user_id LIMIT 1)
    AND user_id = v_other_user_id;
  GET DIAGNOSTICS v_updated = ROW_COUNT;
  IF v_updated <> 0 THEN
    RAISE EXCEPTION 'another user must not be able to update this inbox row';
  END IF;

  UPDATE user_notifications
  SET read_at = now()
  WHERE user_id = v_user_id
    AND needs_action = true;

  SELECT count(*) FILTER (WHERE read_at IS NULL),
         count(*) FILTER (WHERE needs_action)
  INTO v_unread, v_action_required
  FROM user_notifications
  WHERE user_id = v_user_id;

  IF v_unread <> 1 OR v_action_required <> 1 THEN
    RAISE EXCEPTION 'mark-read must not resolve the underlying action; unread %, actionable %',
      v_unread, v_action_required;
  END IF;

  IF NOT has_table_privilege('foundry_api', 'public.user_notifications', 'SELECT') THEN
    RAISE EXCEPTION 'foundry_api must be able to read its own notification projection';
  END IF;
  IF NOT has_column_privilege('foundry_api', 'public.user_notifications', 'read_at', 'UPDATE') THEN
    RAISE EXCEPTION 'foundry_api must be able to update read_at';
  END IF;
  IF has_column_privilege('foundry_api', 'public.user_notifications', 'needs_action', 'UPDATE') THEN
    RAISE EXCEPTION 'foundry_api must not rewrite actionable state by marking a notification read';
  END IF;
  IF has_column_privilege('foundry_api', 'public.user_notifications', 'event_kind', 'UPDATE') THEN
    RAISE EXCEPTION 'foundry_api must not rewrite notification domain metadata';
  END IF;
  IF has_table_privilege('foundry_api', 'public.user_notifications', 'DELETE') THEN
    RAISE EXCEPTION 'foundry_api must not delete inbox history';
  END IF;
END
$$;

ROLLBACK;
