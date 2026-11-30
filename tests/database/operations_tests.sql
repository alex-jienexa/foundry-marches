-- Run only after baseline schema and migrations 0002–0010 in a disposable CI database.
\set ON_ERROR_STOP on
SELECT
  has_column_privilege('foundry_api', 'public.characters', 'owner_user_id', 'UPDATE') AS character_owner_update,
  has_column_privilege('foundry_api', 'public.characters', 'name', 'UPDATE') AS character_name_update,
  has_column_privilege('foundry_api', 'public.characters', 'gm_notes', 'UPDATE') AS character_gm_notes_update,
  has_column_privilege('foundry_api', 'public.foundry_actors', 'character_id', 'UPDATE') AS actor_link_update,
  has_column_privilege('foundry_api', 'public.foundry_actors', 'snapshot', 'UPDATE') AS actor_snapshot_update,
  has_column_privilege('foundry_api', 'public.foundry_actors', 'actor_uuid', 'UPDATE') AS actor_uuid_update,
  has_column_privilege('foundry_api', 'public.characters', 'owner_user_id', 'INSERT') AS character_owner_insert,
  has_column_privilege('foundry_api', 'public.characters', 'status', 'INSERT') AS character_status_insert;
DO $$
DECLARE
  v_super boolean;
  v_createdb boolean;
  v_createrole boolean;
  v_transfer_function text;
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'foundry_api') THEN
    RAISE EXCEPTION 'foundry_api role is missing';
  END IF;
  SELECT rolsuper, rolcreatedb, rolcreaterole
    INTO v_super, v_createdb, v_createrole
  FROM pg_roles WHERE rolname = 'foundry_api';
  IF v_super OR v_createdb OR v_createrole THEN
    RAISE EXCEPTION 'foundry_api has elevated role attributes';
  END IF;

  IF NOT has_table_privilege('foundry_api', 'public.users', 'SELECT') THEN
    RAISE EXCEPTION 'foundry_api must be able to read users';
  END IF;
  IF NOT has_table_privilege('foundry_api', 'public.audit_log', 'INSERT') THEN
    RAISE EXCEPTION 'foundry_api must be able to append audit records';
  END IF;
  IF has_table_privilege('foundry_api', 'public.audit_log', 'UPDATE')
     OR has_table_privilege('foundry_api', 'public.audit_log', 'DELETE')
     OR has_table_privilege('foundry_api', 'public.audit_log', 'TRUNCATE') THEN
    RAISE EXCEPTION 'audit_log must be append-only for foundry_api';
  END IF;
  IF has_table_privilege('foundry_api', 'public.foundry_actors', 'DELETE')
     OR has_table_privilege('foundry_api', 'public.characters', 'DELETE') THEN
    RAISE EXCEPTION 'application character and Foundry snapshot rows must not be deletable by foundry_api';
  END IF;
  IF has_table_privilege('foundry_api', 'public.characters', 'INSERT')
     OR has_table_privilege('foundry_api', 'public.characters', 'UPDATE')
     OR has_table_privilege('foundry_api', 'public.foundry_actors', 'INSERT')
     OR has_table_privilege('foundry_api', 'public.foundry_actors', 'UPDATE')
     OR has_table_privilege('foundry_api', 'public.inventory_items', 'UPDATE') THEN
    RAISE EXCEPTION 'foundry_api must use column-level grants instead of broad table-level DML';
  END IF;
  IF NOT has_column_privilege('foundry_api', 'public.characters', 'owner_user_id', 'UPDATE')
     OR NOT has_column_privilege('foundry_api', 'public.characters', 'name', 'UPDATE')
     OR has_column_privilege('foundry_api', 'public.characters', 'gm_notes', 'UPDATE') THEN
    RAISE EXCEPTION 'foundry_api character writes must be restricted to sync/link columns';
  END IF;
  IF NOT has_column_privilege('foundry_api', 'public.characters', 'approved_by', 'UPDATE')
     OR NOT has_column_privilege('foundry_api', 'public.characters', 'approved_at', 'UPDATE')
     OR NOT has_column_privilege('foundry_api', 'public.characters', 'former_owner_user_id', 'UPDATE')
     OR NOT has_column_privilege('foundry_api', 'public.characters', 'npc_wiki_page_id', 'UPDATE') THEN
    RAISE EXCEPTION 'foundry_api must have only the required application-owned character metadata grants';
  END IF;
  IF NOT has_column_privilege('foundry_api', 'public.foundry_actors', 'character_id', 'UPDATE')
     OR NOT has_column_privilege('foundry_api', 'public.foundry_actors', 'snapshot', 'UPDATE')
     OR has_column_privilege('foundry_api', 'public.foundry_actors', 'actor_uuid', 'UPDATE') THEN
    RAISE EXCEPTION 'foundry_api Foundry Actor writes must be restricted to sync/link metadata';
  END IF;
  IF NOT has_column_privilege('foundry_api', 'public.inventory_items', 'quantity', 'UPDATE')
     OR NOT has_table_privilege('foundry_api', 'public.inventory_items', 'DELETE') THEN
    RAISE EXCEPTION 'foundry_api needs only the DML required for guarded Foundry inventory reconciliation';
  END IF;
  IF has_table_privilege('foundry_api', 'public.character_link_actions', 'UPDATE') THEN
    RAISE EXCEPTION 'foundry_api must not have broad UPDATE on character_link_actions';
  END IF;
  IF NOT has_column_privilege('foundry_api', 'public.character_link_actions', 'state', 'UPDATE')
     OR NOT has_column_privilege('foundry_api', 'public.character_link_actions', 'review_decision', 'UPDATE')
     OR NOT has_column_privilege('foundry_api', 'public.character_link_actions', 'reviewed_at', 'UPDATE')
     OR has_column_privilege('foundry_api', 'public.character_link_actions', 'created_at', 'UPDATE') THEN
    RAISE EXCEPTION 'character_link_actions updates must be restricted to lifecycle/review fields';
  END IF;
  IF has_schema_privilege('foundry_api', 'public', 'CREATE') THEN
    RAISE EXCEPTION 'foundry_api must not have CREATE on public schema';
  END IF;
  IF NOT has_table_privilege('foundry_api', 'public.discord_chat_bridge_messages', 'SELECT')
     OR NOT has_table_privilege('foundry_api', 'public.discord_chat_bridge_messages', 'INSERT')
     OR NOT has_table_privilege('foundry_api', 'public.discord_chat_bridge_messages', 'UPDATE')
     OR has_table_privilege('foundry_api', 'public.discord_chat_bridge_messages', 'DELETE')
     OR has_table_privilege('foundry_api', 'public.discord_chat_bridge_messages', 'TRUNCATE') THEN
    RAISE EXCEPTION 'foundry_api chat bridge ledger access must be limited to SELECT/INSERT/UPDATE';
  END IF;

  INSERT INTO public.discord_chat_bridge_messages (
    discord_message_id, discord_user_id, discord_channel_id, status
  ) VALUES ('ci-chat-bridge-message-id', 'ci-chat-bridge-user', 'ci-chat-bridge-channel', 'pending')
  ON CONFLICT (discord_message_id) DO NOTHING;
  INSERT INTO public.discord_chat_bridge_messages (
    discord_message_id, discord_user_id, discord_channel_id, status
  ) VALUES ('ci-chat-bridge-message-id', 'different-user', 'different-channel', 'pending')
  ON CONFLICT (discord_message_id) DO NOTHING;
  IF (SELECT count(*) FROM public.discord_chat_bridge_messages
      WHERE discord_message_id = 'ci-chat-bridge-message-id') <> 1 THEN
    RAISE EXCEPTION 'Discord chat bridge message ID reservation is not unique';
  END IF;
  DELETE FROM public.discord_chat_bridge_messages
  WHERE discord_message_id = 'ci-chat-bridge-message-id';
  SELECT pg_get_functiondef('character_transfer_guard()'::regprocedure)
    INTO v_transfer_function;
  IF position('COALESCE(OLD.owner_user_id, OLD.former_owner_user_id)' IN v_transfer_function) = 0 THEN
    RAISE EXCEPTION 'NPC restoration must preserve the former player owner';
  END IF;
  IF NOT has_column_privilege('foundry_api', 'public.characters', 'owner_user_id', 'INSERT')
     OR NOT has_column_privilege('foundry_api', 'public.characters', 'status', 'INSERT') THEN
    RAISE EXCEPTION 'foundry_api must be able to insert self-connected characters using restricted column grants';
  END IF;
END
$$;
SELECT 'PASS: foundry_api privilege boundary and append-only audit verified' AS result;
