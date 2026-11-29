-- Run only after baseline schema and migrations 0002–0004 in a disposable CI database.
\set ON_ERROR_STOP on
DO $$
DECLARE
  v_super boolean;
  v_createdb boolean;
  v_createrole boolean;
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
     OR has_table_privilege('foundry_api', 'public.inventory_items', 'DELETE') THEN
    RAISE EXCEPTION 'Foundry snapshot tables must not be deletable by foundry_api';
  END IF;
  IF has_schema_privilege('foundry_api', 'public', 'CREATE') THEN
    RAISE EXCEPTION 'foundry_api must not have CREATE on public schema';
  END IF;
END
$$;
SELECT 'PASS: foundry_api privilege boundary and append-only audit verified' AS result;
