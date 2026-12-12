-- Functional checks for migration 0011. Run after migrations 0002–0011 on a disposable DB.
\set ON_ERROR_STOP on

BEGIN;
DO $$
DECLARE
    world_count integer;
    v_calendar_id uuid;
    v_version_id uuid;
    clock_day bigint;
    month_count integer;
    special_count integer;
    marker_count integer;
    gm_has_permission boolean;
    player_has_permission boolean;
    actor_id uuid;
BEGIN
    SELECT count(*) INTO world_count FROM game_worlds WHERE is_primary;
    IF world_count <> 1 THEN RAISE EXCEPTION 'expected exactly one primary game world, got %', world_count; END IF;

    SELECT c.id INTO v_calendar_id
      FROM calendars c
      JOIN game_worlds gw ON gw.id = c.world_id
     WHERE gw.is_primary AND c.name = 'Северный календарь';
    IF v_calendar_id IS NULL THEN RAISE EXCEPTION 'North calendar seed is missing'; END IF;

    SELECT v.id INTO v_version_id FROM calendar_versions v
     WHERE v.calendar_id = v_calendar_id AND v.version = 1;
    IF v_version_id IS NULL THEN RAISE EXCEPTION 'North calendar version is missing'; END IF;

    SELECT count(*) INTO month_count FROM calendar_months WHERE version_id = v_version_id;
    IF month_count <> 12 THEN RAISE EXCEPTION 'expected 12 North months, got %', month_count; END IF;
    IF EXISTS (SELECT 1 FROM calendar_months WHERE version_id = v_version_id AND days <> 30) THEN
        RAISE EXCEPTION 'North calendar months must contain 30 days';
    END IF;

    SELECT count(*) INTO special_count FROM calendar_special_days WHERE version_id = v_version_id;
    IF special_count <> 5 THEN RAISE EXCEPTION 'expected 5 intercalary days, got %', special_count; END IF;
    IF (SELECT array_agg(day_of_year ORDER BY ord) FROM calendar_special_days WHERE version_id = v_version_id)
       <> ARRAY[121,182,213,274,365] THEN
        RAISE EXCEPTION 'North intercalary day positions are incorrect';
    END IF;

    SELECT count(*) INTO marker_count FROM calendar_historical_markers WHERE version_id = v_version_id;
    IF marker_count <> 7 THEN RAISE EXCEPTION 'expected 7 historical markers, got %', marker_count; END IF;
    IF EXISTS (SELECT 1 FROM calendar_historical_markers WHERE version_id = v_version_id
                AND name IN ('Приход Бога-Тирана','Начало глобальной войны','Смерть Бога-Тирана','Начало Ренессанса')
                AND (precision <> 'month' OR day IS NOT NULL)) THEN
        RAISE EXCEPTION 'month-precision historical markers must not be rounded to a day';
    END IF;

    SELECT gc.current_day INTO clock_day
      FROM game_clock gc JOIN game_worlds gw ON gw.id = gc.world_id WHERE gw.is_primary;
    IF clock_day <> 871712 THEN RAISE EXCEPTION 'expected current absolute day 871712, got %', clock_day; END IF;
    IF EXISTS (SELECT 1 FROM game_clock WHERE mode <> 'manual' OR time_ratio <> 0 OR last_auto_tick IS NOT NULL) THEN
        RAISE EXCEPTION 'automatic game-clock mode must be disabled';
    END IF;
    IF NOT EXISTS (SELECT 1 FROM calendar_versions WHERE id = v_version_id AND sealed_at IS NOT NULL) THEN
        RAISE EXCEPTION 'calendar version reached by game clock must be sealed';
    END IF;

    SELECT EXISTS (
        SELECT 1 FROM role_permissions rp JOIN roles r ON r.id = rp.role_id
         WHERE r.key = 'gm' AND rp.permission_key = 'calendar.manage'
    ) INTO gm_has_permission;
    SELECT EXISTS (
        SELECT 1 FROM role_permissions rp JOIN roles r ON r.id = rp.role_id
         WHERE r.key = 'player' AND rp.permission_key = 'calendar.manage'
    ) INTO player_has_permission;
    IF NOT gm_has_permission OR player_has_permission THEN
        RAISE EXCEPTION 'calendar.manage must be granted to GM but not player';
    END IF;

    INSERT INTO users (display_name) VALUES ('calendar-test-gm') RETURNING id INTO actor_id;
    PERFORM set_config('app.user_id', '', true);
    PERFORM set_config('app.reason', '', true);
    PERFORM set_config('app.calendar_clock_write', 'off', true);

    BEGIN
        UPDATE game_clock SET current_day = current_day + 1;
        RAISE EXCEPTION 'unauthorized clock update unexpectedly succeeded';
    EXCEPTION WHEN insufficient_privilege THEN
        NULL;
    END;

    PERFORM set_config('app.user_id', actor_id::text, true);
    PERFORM set_config('app.reason', 'Проверка транзакционной истории', true);
    PERFORM set_config('app.calendar_clock_write', 'on', true);
    UPDATE game_clock SET current_day = current_day + 1;
    IF NOT EXISTS (SELECT 1 FROM game_clock_history WHERE changed_by = actor_id AND reason = 'Проверка транзакционной истории') THEN
        RAISE EXCEPTION 'game-clock trigger did not append history';
    END IF;
    BEGIN
        UPDATE game_clock_history SET reason = 'tamper';
        RAISE EXCEPTION 'append-only game_clock_history unexpectedly allowed UPDATE';
    EXCEPTION WHEN integrity_constraint_violation THEN
        NULL;
    END;
END $$;
ROLLBACK;
