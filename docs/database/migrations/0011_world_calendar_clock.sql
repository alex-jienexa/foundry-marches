-- 0011: game-world ownership, North calendar seed and GM-controlled manual clock.
-- Forward-only and safe to re-run. Apply after 0002–0010.
BEGIN;

CREATE TABLE IF NOT EXISTS game_worlds (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug text NOT NULL UNIQUE,
    name text NOT NULL,
    is_primary boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS game_worlds_one_primary
    ON game_worlds ((true)) WHERE is_primary;

INSERT INTO game_worlds (id, slug, name, is_primary)
VALUES ('00110000-0000-4000-8000-000000000001', 'north', 'Северный мир', true)
ON CONFLICT (slug) DO NOTHING;

ALTER TABLE calendars ADD COLUMN IF NOT EXISTS world_id uuid;
UPDATE calendars
   SET world_id = (SELECT id FROM game_worlds WHERE is_primary)
 WHERE world_id IS NULL;
ALTER TABLE calendars ALTER COLUMN world_id SET NOT NULL;
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'calendars_world_fk') THEN
        ALTER TABLE calendars ADD CONSTRAINT calendars_world_fk
            FOREIGN KEY (world_id) REFERENCES game_worlds(id);
    END IF;
END $$;
CREATE UNIQUE INDEX IF NOT EXISTS calendars_id_world_uidx ON calendars (id, world_id);
DROP INDEX IF EXISTS calendars_one_active;
CREATE UNIQUE INDEX IF NOT EXISTS calendars_one_active_per_world
    ON calendars (world_id) WHERE is_active;

ALTER TABLE calendar_versions
    ALTER COLUMN anchor_year TYPE bigint,
    ADD COLUMN IF NOT EXISTS days_per_year integer NOT NULL DEFAULT 365,
    ADD COLUMN IF NOT EXISTS has_year_zero boolean NOT NULL DEFAULT false;
ALTER TABLE calendar_months
    ADD COLUMN IF NOT EXISTS genitive_name text,
    ADD COLUMN IF NOT EXISTS season text NOT NULL DEFAULT 'Зимостояние';
-- Existing sealed versions are immutable: legacy genitive_name remains NULL.
-- The new North version is seeded below with explicit genitive forms.

CREATE TABLE IF NOT EXISTS calendar_special_days (
    version_id uuid NOT NULL REFERENCES calendar_versions(id) ON DELETE CASCADE,
    ord smallint NOT NULL CHECK (ord > 0),
    name text NOT NULL,
    after_month_ord smallint NOT NULL,
    day_of_year integer NOT NULL CHECK (day_of_year > 0),
    season text NOT NULL,
    PRIMARY KEY (version_id, ord),
    UNIQUE (version_id, day_of_year),
    FOREIGN KEY (version_id, after_month_ord) REFERENCES calendar_months(version_id, ord)
);

CREATE TABLE IF NOT EXISTS calendar_historical_markers (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    version_id uuid NOT NULL REFERENCES calendar_versions(id) ON DELETE CASCADE,
    name text NOT NULL,
    year bigint NOT NULL CHECK (year <> 0),
    month_ord smallint,
    day smallint,
    precision text NOT NULL CHECK (precision IN ('year', 'month', 'day')),
    description text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (
        (precision = 'year' AND month_ord IS NULL AND day IS NULL) OR
        (precision = 'month' AND month_ord IS NOT NULL AND day IS NULL) OR
        (precision = 'day' AND month_ord IS NOT NULL AND day IS NOT NULL AND day > 0)
    ),
    FOREIGN KEY (version_id, month_ord) REFERENCES calendar_months(version_id, ord)
);

-- Preserve legacy calendars and their sealed versions; make a separate North calendar active.
INSERT INTO calendars (id, world_id, name, year_name, epoch_name, is_active)
SELECT '00110000-0000-4000-8000-000000000002', gw.id,
       'Северный календарь', 'год', 'Рассвет', false
FROM game_worlds gw
WHERE gw.is_primary
ON CONFLICT (id) DO NOTHING;

UPDATE calendars
   SET is_active = false
 WHERE world_id = (SELECT id FROM game_worlds WHERE is_primary)
   AND id <> '00110000-0000-4000-8000-000000000002'
   AND is_active;
UPDATE calendars
   SET is_active = true
 WHERE id = '00110000-0000-4000-8000-000000000002'
   AND NOT is_active;

-- The supported North-calendar range starts at the first day representable by DayFromDate.
INSERT INTO calendar_versions (
    id, calendar_id, version, effective_from_day, anchor_year,
    anchor_month_ord, anchor_day, anchor_weekday_ord, days_per_year, has_year_zero
)
SELECT '00110000-0000-4000-8000-000000000003', c.id, 1,
       -9223372036854775150, -25269512429739110, 1, 1, 1, 365, false
FROM calendars c
WHERE c.id = '00110000-0000-4000-8000-000000000002'
  AND NOT EXISTS (SELECT 1 FROM calendar_versions v WHERE v.calendar_id = c.id)
ON CONFLICT DO NOTHING;

INSERT INTO calendar_months (version_id, ord, name, days, is_intercalary, genitive_name, season)
SELECT v.id, seed.ord, seed.name, 30, false, seed.genitive_name, seed.season
FROM calendar_versions v
JOIN (VALUES
    (1::smallint, 'Студень', 'Студеня', 'Зимостояние'),
    (2::smallint, 'Морозник', 'Морозника', 'Зимостояние'),
    (3::smallint, 'Капельник', 'Капельника', 'Зимостояние'),
    (4::smallint, 'Снеготай', 'Снеготая', 'Пробуждение'),
    (5::smallint, 'Зленень', 'Злененя', 'Пробуждение'),
    (6::smallint, 'Цветень', 'Цветеня', 'Пробуждение'),
    (7::smallint, 'Светозарь', 'Светозаря', 'Святолетье'),
    (8::smallint, 'Златень', 'Златеня', 'Святолетье'),
    (9::smallint, 'Листокраснь', 'Листокрасня', 'Увяданье'),
    (10::smallint, 'Листопадь', 'Листопада', 'Увяданье'),
    (11::smallint, 'Ветренник', 'Ветренника', 'Зимостояние'),
    (12::smallint, 'Темень', 'Темени', 'Зимостояние')
) AS seed(ord, name, genitive_name, season) ON true
WHERE v.id = '00110000-0000-4000-8000-000000000003'
  AND NOT EXISTS (SELECT 1 FROM calendar_months WHERE version_id = v.id)
ON CONFLICT (version_id, ord) DO NOTHING;

INSERT INTO calendar_weekdays (version_id, ord, name)
SELECT '00110000-0000-4000-8000-000000000003', seed.ord, seed.name
FROM (VALUES
    (1::smallint, 'Первосвет'),
    (2::smallint, 'Трудень'),
    (3::smallint, 'Среднедень'),
    (4::smallint, 'Сумречник'),
    (5::smallint, 'Покойник')
) AS seed(ord, name)
WHERE EXISTS (SELECT 1 FROM calendar_versions WHERE id = '00110000-0000-4000-8000-000000000003')
  AND NOT EXISTS (SELECT 1 FROM calendar_weekdays WHERE version_id = '00110000-0000-4000-8000-000000000003')
ON CONFLICT (version_id, ord) DO NOTHING;

INSERT INTO calendar_special_days (version_id, ord, name, after_month_ord, day_of_year, season)
SELECT '00110000-0000-4000-8000-000000000003', seed.ord, seed.name, seed.after_month_ord, seed.day_of_year, seed.season
FROM (VALUES
    (1::smallint, 'День Отчёта', 4::smallint, 121, 'Пробуждение'),
    (2::smallint, 'День Памяти', 6::smallint, 182, 'Святолетье'),
    (3::smallint, 'День Даров', 7::smallint, 213, 'Святолетье'),
    (4::smallint, 'День Тишины', 9::smallint, 274, 'Увяданье'),
    (5::smallint, 'День Ожидания', 12::smallint, 365, 'Зимостояние')
) AS seed(ord, name, after_month_ord, day_of_year, season)
WHERE EXISTS (SELECT 1 FROM calendar_versions WHERE id = '00110000-0000-4000-8000-000000000003')
  AND NOT EXISTS (SELECT 1 FROM calendar_special_days WHERE version_id = '00110000-0000-4000-8000-000000000003')
ON CONFLICT (version_id, ord) DO NOTHING;

INSERT INTO calendar_historical_markers (id, version_id, name, year, month_ord, day, precision, description)
SELECT seed.id, '00110000-0000-4000-8000-000000000003', seed.name, seed.year,
       seed.month_ord, seed.day, seed.precision, seed.description
FROM (VALUES
    ('00110000-0000-4000-8000-000000000011'::uuid, 'Исчезновение хвори', -89::bigint, NULL::smallint, NULL::smallint, 'year', 'Хворь покинула Северный мир'),
    ('00110000-0000-4000-8000-000000000012'::uuid, 'Рассвет', 1::bigint, NULL::smallint, NULL::smallint, 'year', 'Начало общевселенского летоисчисления'),
    ('00110000-0000-4000-8000-000000000013'::uuid, 'Эра Варяг', 4::bigint, NULL::smallint, NULL::smallint, 'year', 'Начало раздробленности варяжских племён'),
    ('00110000-0000-4000-8000-000000000014'::uuid, 'Приход Бога-Тирана', 985::bigint, 10::smallint, NULL::smallint, 'month', 'Объединение регионов в Северное королевство'),
    ('00110000-0000-4000-8000-000000000015'::uuid, 'Начало глобальной войны', 1365::bigint, 3::smallint, NULL::smallint, 'month', 'Начало войны с Южным Государством'),
    ('00110000-0000-4000-8000-000000000016'::uuid, 'Смерть Бога-Тирана', 1983::bigint, 1::smallint, NULL::smallint, 'month', 'Окончание глобальной войны'),
    ('00110000-0000-4000-8000-000000000017'::uuid, 'Начало Ренессанса', 1984::bigint, 1::smallint, NULL::smallint, 'month', 'Приход Снежной королевы')
) AS seed(id, name, year, month_ord, day, precision, description)
WHERE EXISTS (SELECT 1 FROM calendar_versions WHERE id = '00110000-0000-4000-8000-000000000003')
  AND NOT EXISTS (SELECT 1 FROM calendar_historical_markers WHERE version_id = '00110000-0000-4000-8000-000000000003')
ON CONFLICT (id) DO NOTHING;

-- Convert the legacy singleton clock to one row per game world.
ALTER TABLE game_clock ADD COLUMN IF NOT EXISTS world_id uuid;
UPDATE game_clock gc
   SET world_id = c.world_id
  FROM calendars c
 WHERE gc.calendar_id = c.id AND gc.world_id IS NULL;
-- Keep an existing absolute day, but move the primary world's clock onto the new North calendar.
UPDATE game_clock
   SET calendar_id = '00110000-0000-4000-8000-000000000002'
 WHERE world_id = (SELECT id FROM game_worlds WHERE is_primary)
   AND calendar_id <> '00110000-0000-4000-8000-000000000002';
UPDATE game_clock
   SET mode = 'manual', time_ratio = 0, last_auto_tick = NULL
 WHERE mode <> 'manual' OR time_ratio <> 0 OR last_auto_tick IS NOT NULL;

ALTER TABLE game_clock DROP CONSTRAINT IF EXISTS game_clock_id_check;
ALTER TABLE game_clock DROP CONSTRAINT IF EXISTS game_clock_pkey;
ALTER TABLE game_clock DROP COLUMN IF EXISTS id;
ALTER TABLE game_clock ALTER COLUMN world_id SET NOT NULL;
ALTER TABLE game_clock ADD CONSTRAINT game_clock_pkey PRIMARY KEY (world_id);
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'game_clock_world_fk') THEN
        ALTER TABLE game_clock ADD CONSTRAINT game_clock_world_fk
            FOREIGN KEY (world_id) REFERENCES game_worlds(id);
    END IF;
END $$;
ALTER TABLE game_clock DROP CONSTRAINT IF EXISTS game_clock_calendar_world_fk;
ALTER TABLE game_clock ADD CONSTRAINT game_clock_calendar_world_fk
    FOREIGN KEY (calendar_id, world_id) REFERENCES calendars(id, world_id);

INSERT INTO game_clock (calendar_id, current_day, mode, time_ratio, world_id)
SELECT c.id,
       CASE WHEN c.id = '00110000-0000-4000-8000-000000000002' THEN 871712 ELSE 0 END,
       'manual', 0, c.world_id
FROM calendars c
JOIN game_worlds gw ON gw.id = c.world_id AND gw.is_primary
WHERE c.is_active
  AND NOT EXISTS (SELECT 1 FROM game_clock gc WHERE gc.world_id = c.world_id)
ORDER BY c.created_at, c.id
LIMIT 1
ON CONFLICT (world_id) DO NOTHING;

ALTER TABLE game_clock_history ADD COLUMN IF NOT EXISTS world_id uuid;
UPDATE game_clock_history
   SET world_id = (SELECT id FROM game_worlds WHERE is_primary)
 WHERE world_id IS NULL;
ALTER TABLE game_clock_history ALTER COLUMN world_id SET NOT NULL;
ALTER TABLE game_clock_history DROP CONSTRAINT IF EXISTS game_clock_history_world_fk;
ALTER TABLE game_clock_history ADD CONSTRAINT game_clock_history_world_fk
    FOREIGN KEY (world_id) REFERENCES game_worlds(id);

ALTER TABLE game_clock DROP CONSTRAINT IF EXISTS game_clock_mode_check;
ALTER TABLE game_clock DROP CONSTRAINT IF EXISTS game_clock_manual_mode_check;
ALTER TABLE game_clock ADD CONSTRAINT game_clock_manual_mode_check
    CHECK (mode = 'manual' AND time_ratio = 0 AND last_auto_tick IS NULL);

CREATE OR REPLACE FUNCTION calendar_validate_version(p_version uuid) RETURNS void LANGUAGE plpgsql AS $$
DECLARE
    v calendar_versions%ROWTYPE;
    nm integer;
    mm integer;
    nw integer;
    mw integer;
BEGIN
    SELECT * INTO v FROM calendar_versions WHERE id = p_version;
    SELECT count(*), COALESCE(max(ord), 0) INTO nm, mm
      FROM calendar_months WHERE version_id = p_version;
    SELECT count(*), COALESCE(max(ord), 0) INTO nw, mw
      FROM calendar_weekdays WHERE version_id = p_version;
    IF nm = 0 OR nm <> mm THEN
        RAISE EXCEPTION 'calendar version %: months must be numbered 1..n without gaps', p_version;
    END IF;
    IF nw = 0 OR nw <> mw THEN
        RAISE EXCEPTION 'calendar version %: weekdays must be numbered 1..n without gaps', p_version;
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM calendar_months
         WHERE version_id = p_version
           AND ord = v.anchor_month_ord
           AND v.anchor_day BETWEEN 1 AND days
    ) THEN
        RAISE EXCEPTION 'calendar version %: the anchor date does not exist', p_version;
    END IF;
    IF v.anchor_weekday_ord < 1 OR v.anchor_weekday_ord > nw THEN
        RAISE EXCEPTION 'calendar version %: the anchor weekday does not exist', p_version;
    END IF;
    IF v.days_per_year <= 0 OR EXISTS (
        SELECT 1 FROM calendar_special_days
         WHERE version_id = p_version AND day_of_year > v.days_per_year
    ) THEN
        RAISE EXCEPTION 'calendar version %: invalid days-per-year or special-day position', p_version;
    END IF;
END $$;

DROP TRIGGER IF EXISTS trg_calendar_special_days_guard ON calendar_special_days;
CREATE TRIGGER trg_calendar_special_days_guard
    BEFORE INSERT OR UPDATE OR DELETE ON calendar_special_days
    FOR EACH ROW EXECUTE FUNCTION calendar_child_guard();
DROP TRIGGER IF EXISTS trg_calendar_historical_markers_guard ON calendar_historical_markers;
CREATE TRIGGER trg_calendar_historical_markers_guard
    BEFORE INSERT OR UPDATE OR DELETE ON calendar_historical_markers
    FOR EACH ROW EXECUTE FUNCTION calendar_child_guard();

CREATE OR REPLACE FUNCTION current_game_day() RETURNS bigint LANGUAGE sql STABLE AS
$$
    SELECT gc.current_day
      FROM game_clock gc
      JOIN game_worlds gw ON gw.id = gc.world_id
     WHERE gw.is_primary
     LIMIT 1
$$;

CREATE OR REPLACE FUNCTION guard_game_clock_write() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.mode <> 'manual' OR NEW.time_ratio <> 0 OR NEW.last_auto_tick IS NOT NULL THEN
        RAISE EXCEPTION 'automatic game-clock progression is disabled'
            USING ERRCODE = 'check_violation';
    END IF;
    IF NEW.current_day IS DISTINCT FROM OLD.current_day THEN
        IF current_setting('app.calendar_clock_write', true) IS DISTINCT FROM 'on'
           OR app_user() IS NULL OR app_reason() IS NULL THEN
            RAISE EXCEPTION 'game-clock changes require an authorized GM transaction'
                USING ERRCODE = 'insufficient_privilege';
        END IF;
    END IF;
    RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS trg_guard_game_clock_write ON game_clock;
CREATE TRIGGER trg_guard_game_clock_write
    BEFORE UPDATE OF current_day, mode, time_ratio, last_auto_tick ON game_clock
    FOR EACH ROW EXECUTE FUNCTION guard_game_clock_write();

CREATE OR REPLACE FUNCTION log_game_clock_change() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
    IF NEW.current_day IS DISTINCT FROM OLD.current_day THEN
        INSERT INTO game_clock_history (world_id, from_day, to_day, reason, changed_by)
        VALUES (NEW.world_id, OLD.current_day, NEW.current_day, app_reason(), app_user());
    END IF;
    RETURN NULL;
END $$;
DROP TRIGGER IF EXISTS trg_log_game_clock_change ON game_clock;
CREATE TRIGGER trg_log_game_clock_change
    AFTER UPDATE OF current_day ON game_clock
    FOR EACH ROW EXECUTE FUNCTION log_game_clock_change();

CREATE OR REPLACE FUNCTION seal_calendar_versions() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
BEGIN
    UPDATE calendar_versions SET sealed_at = now()
     WHERE calendar_id = NEW.calendar_id
       AND sealed_at IS NULL
       AND effective_from_day <= NEW.current_day;
    RETURN NEW;
END $$;

-- Re-run the version sealer after the seed clock exists; the current version becomes immutable.
UPDATE game_clock SET current_day = current_day;

INSERT INTO role_permissions (role_id, permission_key)
SELECT r.id, 'calendar.manage'
FROM roles r
JOIN permissions p ON p.key = 'calendar.manage'
WHERE r.key = 'gm'
ON CONFLICT DO NOTHING;

GRANT SELECT ON game_worlds, calendars, calendar_versions, calendar_months,
    calendar_weekdays, calendar_leap_rules, calendar_special_days,
    calendar_historical_markers, game_clock, game_clock_history,
    calendar_events, calendar_event_links TO foundry_api;
GRANT UPDATE (current_day, mode, time_ratio, last_auto_tick, updated_by, updated_at)
    ON game_clock TO foundry_api;

COMMIT;
