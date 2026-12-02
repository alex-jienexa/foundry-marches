---
id: TASK-022
title: Добавить хранение Северного календаря и GM-контроль игровых часов
status: done
priority: high
assignee: unassigned
created_at: 2026-12-02
updated_at: 2026-12-02
estimate: null
parent: null
depends_on:
  - TASK-003
requirement_ids: []
files_owned:
  - docs/database/migrations/0011_world_calendar_clock.sql
  - src/backend/internal/discordapi/calendar_clock.go
  - tests/database/calendar_tests.sql
  - tests/database/calendar_clock_race_tests.sh
labels:
  - calendar
  - database
  - discord-api
---

# Добавить хранение Северного календаря и GM-контроль игровых часов

## Objective

Перенести текущее игровое время из статической логики в PostgreSQL, связать календарь с самостоятельным игровым миром и разрешить мастеру вручную устанавливать игровой день через защищённый внутренний Discord API.

## Context

- Foundry world — только интеграционный endpoint, не игровой мир.
- Северный календарь имеет 365 дней в году, 12 месяцев и 5 особых дней; текущая дата — 3 Снеготая 2389 года (absolute day 871712).
- Игровое время не синхронизируется с реальным временем и не продвигается автоматически после приключений.
- calendar.manage уже есть в permissions baseline, но GM role grant ранее отсутствовал.
- Discord API использует bot service token и Discord identity; browser sessions/OAuth не входят в задачу.
- Полный этап календаря TASK-009 зависит от TASK-008. Эта вертикальная инфраструктурная задача не закрывает TASK-009 и не отменяет её зависимость.

## Scope

### Included
- Отдельная сущность game_worlds; calendar ownership и clock world-scoped.
- Forward-only migration 0011 и North calendar seed, включая месяцы, сезоны, особые дни и historical markers с точностью year/month.
- Manual-only game clock, GM permission calendar.manage, append-only clock history и audit.
- Внутренние Discord API endpoints для чтения текущего состояния и GM установки абсолютного игрового дня с optimistic concurrency.
- PostgreSQL functional/race tests, Compose bootstrap, CI и документация.

### Excluded
- Web API, OAuth2, browser sessions и public visibility endpoints.
- Автоматическое продвижение игрового времени и часы внутри суток: доменная спецификация задаёт только игровые дни.
- GM CRUD календарных событий, arbitrary DB-driven calendar engine и интеграция с adventures.
- Изменения Foundry Actor или Relay.

## Plan

1. Сохранить legacy game clock и календарные данные при переводе singleton clock на world-scoped row.
2. Seed Северного календаря и первичную дату.
3. Ввести DB guard для ручных clock changes и history trigger.
4. Реализовать state/set endpoints в существующем Discord API.
5. Добавить SQL и Go tests, CI/Compose migration path и документацию.

## Acceptance criteria

- [x] Migration 0011 повторно применима и проходит PostgreSQL 15, 16 и 18.
- [x] Северный мир и календарь seeded с current day 871712, 12 месяцами, 5 особыми днями и 7 historical markers.
- [x] GM получает calendar.manage, player не получает.
- [x] State endpoint читает игровой день из PostgreSQL.
- [x] Clock set проверяет calendar.manage и expected_current_day; устаревшее значение возвращает HTTP 409.
- [x] Clock update, append-only history и audit выполняются атомарно.
- [x] Автоматический режим времени запрещён на уровне БД.
- [x] PostgreSQL concurrency tests, migration re-run, runtime grants и Go tests проходят на CI.
- [x] DEV guild acceptance: игрок читает состояние, игроку отказано в clock set, GM успешно меняет часы, stale-write возвращает HTTP 409.
- [x] Production не затрагивается.

## Verification

- psql -X -v ON_ERROR_STOP=1 -f docs/database/migrations/0011_world_calendar_clock.sql
- psql -X -v ON_ERROR_STOP=1 -f tests/database/calendar_tests.sql
- bash tests/database/calendar_clock_race_tests.sh
- cd src/backend && go test ./... && go vet ./...
- Full GitHub Actions matrix PostgreSQL 15/16/18 and backend.
- Manual DEV guild checks: registered player can read state but cannot set clock; GM can set forward/backward day; stale expected day rejected.

## Risks and rollback

- Migration is forward-only. Apply only after a fresh verified backup in DEV first; do not apply to Production without explicit release approval.
- Existing calendar rows are attached to the primary game world. Existing game clock day is preserved; if no clock exists, the North seed initializes 871712.
- Calendar version sealing remains permanent after the clock reaches its effective day; future calendar changes require a new version.
- API currently formats only the seeded North calendar; arbitrary DB-driven calendar rules remain future work.

## Progress log

- 2026-12-02 — Создана вертикальная задача по PostgreSQL persistence и GM clock API.

- 2026-12-02 — Первый CI PostgreSQL прогон выявил несовместимость backfill genitive_name с запечатанными legacy versions. Миграция исправлена: старые календари/версии сохраняются, Северный календарь создаётся отдельно и становится активным; повторное заполнение sealed rows исключено.

- 2026-12-02 — Второй CI прогон подтвердил выполнение миграции, но обнаружил, что schema_tests.sql оставляет тестовые game_clock данные (day 130) в общей БД. CI запускает schema checks в BEGIN/ROLLBACK, чтобы миграции проверялись на чистом baseline и seed 871712 не смешивался с фикстурами.

- 2026-12-02 — Полная транзакционная обёртка schema_tests.sql меняет семантику SET LOCAL и ломает независимый тест Foundry writer context. Вместо этого CI выделяет отдельную БД foundry_marches_migration_test для миграций, сохраняя исходные schema tests в autocommit.

- 2026-12-02 — PostgreSQL 16: migration 0011, calendar seed tests, guarded clock/history checks, race test и повторное применение migration прошли. Runtime privilege test initially ran against the baseline DB instead of the dedicated migration DB; CI step now points to foundry_marches_migration_test.

- 2026-12-02 — После разделения БД Foundry sync coordination integration test всё ещё указывал на baseline foundry_marches_test и не видел foundry_sync_runs. FOUNDRY_TEST_DATABASE_URL перенаправлен на foundry_marches_migration_test, где применяются migrations 0002–0011.

- 2026-12-02 — TestCoordinatedSyncRunnerPostgresIntegration использует FOUNDRY_SYNC_TEST_DATABASE_URL (не FOUNDRY_TEST_DATABASE_URL). Этот второй DSN также переключён с baseline DB на foundry_marches_migration_test, где присутствует foundry_sync_runs.

- 2026-12-02 — Full GitHub Actions run 46749688823 passed: PostgreSQL 15/16/18, migration re-run, calendar seed/guard/history/race tests, runtime grants, Foundry sync coordination integration, backend Go tests/vet, Compose, documentation and operations. PR run 46749704192 also passed.
- 2026-12-02 — Владелец подтвердил успешную DEV-приёмку: игрок читает календарь, clock set игроку запрещён, GM меняет часы вперёд/назад, stale expected day возвращает HTTP 409; исходное значение часов восстановлено. Все критерии TASK-022 приняты.
