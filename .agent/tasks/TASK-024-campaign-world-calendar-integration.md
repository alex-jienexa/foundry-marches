---
id: TASK-024
title: Интегрировать кампании, игровые миры и календарь
status: done
priority: high
assignee: unassigned
created_at: 2026-12-02
updated_at: 2026-12-02
estimate: null
parent: null
depends_on:
  - TASK-022
  - TASK-023
requirement_ids: []
files_owned:
  - docs/database/migrations/0012_campaigns.sql
  - docs/database/migrations/0013_campaign_world_time_scope.sql
  - docs/database/migrations/0014_campaign_calendar_management.sql
  - docs/database/migrations/0015_campaign_creation_world_lookup.sql
  - tests/database/campaign_calendar_management_tests.sql
  - tests/database/campaign_time_scope_tests.sql
  - docs/development/campaign-world-acceptance.md
  - tests/database/campaign_tests.sql
  - src/backend/internal/discordapi/campaigns.go
  - src/backend/internal/discordapi/campaign_management.go
  - src/backend/internal/discordapi/calendar_management.go
  - src/backend/cmd/discord-bot/main.go
  - src/backend/internal/discordapi/calendar_api.go
  - src/backend/internal/discordapi/calendar_clock.go
  - src/backend/internal/discordapi/campaigns.go
labels:
  - campaign
  - calendar
  - database
  - discord-api
---

# Интегрировать кампании, игровые миры и календарь

## Objective

Ввести модель кампаний и связать её с игровыми мирами так, чтобы приложение одновременно обслуживало одну активную кампанию, кампания могла включать несколько миров, а один мир мог использоваться несколькими кампаниями. Игровые часы и календарь остаются принадлежащими миру.

## Решения владельца

- Одновременно активна ровно одна кампания на уровне приложения.
- Связь кампаний и миров — многие-ко-многим.
- Игровые часы независимы для каждого мира. Смена кампании не меняет absolute day.
- Для календарных операций мир выбирается явно при нескольких мирах; иначе используется default world кампании.
- Пользовательская DEV-приёмка использует только существующий мир Северного Королевства. Дополнительные миры проверяются только автоматическими PostgreSQL fixtures.
- Не использовать foundry_worlds как сущность игрового мира.

## Scope

### Included
- Campaign aggregate, campaign_worlds и singleton application_state.
- Forward-only migration и seed существующего Северного мира как default world первой кампании.
- DB invariants: минимум один и ровно один default world на кампанию после commit; одна активная кампания; защищённое переключение; запрет archived campaign.
- PostgreSQL tests для shared world, multiple worlds, default uniqueness, campaign switch и game-clock isolation.
- Следующие части этой задачи: campaign API/RBAC/audit, выбор мира в calendar API, campaign/world context временных игровых записей, Discord-команды и Embed.

### Excluded
- Создание дополнительных миров пользователем для DEV/Production acceptance.
- Изменение абсолютных дат, calendar versions и текущих game clocks.
- Изменения Foundry Actor/Relay, публичная web auth и автоматическое течение игрового времени.

## Plan

1. Добавить campaign aggregate и many-to-many membership миграцией 0012.
2. Добавить API чтения/переключения активной кампании.
3. Добавить выбор мира в calendar state/convert/clock-set с проверкой членства в активной кампании.
4. Определить и добавить campaign/world context временным игровым сущностям с безопасным backfill.
5. Подключить Discord-команды просмотра/переключения кампании и выбора мира.
6. Добавить PostgreSQL integration/race tests и обновить документацию.

## Acceptance criteria

- [x] БД представляет кампании и many-to-many связь с игровыми мирами.
- [x] Единственная активная кампания задаётся application_state singleton.
- [x] Северное Королевство — первая активная кампания с существующим primary world как default.
- [x] PostgreSQL fixture проверяет shared world и несколько миров в кампании.
- [x] PostgreSQL проверяет защищённое переключение без изменения game_clock.
- [x] API чтения/переключения кампании с RBAC и audit.
- [x] Calendar API принимает world_slug, проверяет membership активной кампании и выбирает default world при отсутствии параметра.
- [x] Временные игровые сущности получают однозначный campaign/world context; календарные события поддерживают world-global и campaign-scoped режимы.
- [x] Discord-команды позволяют просматривать/переключать кампанию и выбирать мир календаря.
- [x] Discord-команды `/campaign-create`, `/campaign-edit`, `/calendar-edit` создают/редактируют кампании и метаданные календаря с RBAC и аудитом.
- [x] CI PG15/16/18, Go format/tests/vet, Compose, docs и operations; runs 46851271512 (push) и 46851287260 (PR) прошли на commit aa14116, включая migration 0014 и runtime-grant fixture.
- [x] Первичная DEV acceptance на Северном мире: /campaign, /calendar, /calendar-set и изменение абсолютного дня пройдены владельцем 2026-12-02.
- [x] DEV acceptance новых команд подтверждена владельцем 2026-12-02: `/campaign-create`, `/campaign-edit`, `/calendar-edit` работают после применения migrations 0014–0015.
- [x] Production не затрагивается.

## Verification

- Baseline + migrations 0002–0015 на отдельной БД; повторное применение migrations 0013–0014.
- tests/database/campaign_tests.sql, campaign_time_scope_tests.sql и campaign_calendar_management_tests.sql; повторное применение migrations 0012–0015.
- PostgreSQL 15/16/18; Go gofmt, go test ./..., go vet ./....
- Ручная DEV-приёмка только на Северном Королевстве после отдельного решения о deploy.

## Risks and rollback

- Смена кампании не должна менять world clock.
- Нельзя присоединять календарь напрямую к campaign: мир может разделяться кампаниями.
- Игровые даты не пересчитывать; сохранять absolute day.
- Миграция forward-only; не удалять volumes и не переписывать историю.
- До завершения API/Discord задача остаётся in_progress.

## Progress log

- 2026-12-02 — Создана после согласования владельцем модели many-to-many и одной активной кампании.
- 2026-12-02 — Добавлены миграция 0012 и PostgreSQL fixtures для модели кампаний/миров.
- 2026-12-02 — Project checks runs 46839802283 и 46839810804 прошли успешно на PostgreSQL 15/16/18; backend, Compose, docs и operations зелёные.
- 2026-12-02 — Добавлены campaign state/activate endpoints и world_slug routing для calendar convert/state/clock-set. Clock set блокирует application_state FOR SHARE, чтобы переключение кампании не могло вклиниться между выбором мира и изменением его часов. CI дополнен PostgreSQL integration test membership.
- 2026-12-02 — Discord-команды `/campaign`, `/campaign-set`, `/calendar` и `/calendar-set` подключены к campaign API и выбору мира. Пользовательская приёмка по-прежнему требует только Северное Королевство; переключение на вторую кампанию/мир остаётся CI-only.
- 2026-12-02 — HEAD 26fb459 прошёл Project checks runs 46841742768 и 46841752839: Go, Compose, docs, operations и PostgreSQL 15/16/18. Следующий шаг TASK-024 — миграция campaign/world scope для time-bearing domain records.

- 2026-12-02 — Добавлена migration 0013: campaign/world scope и composite source FKs для временных сущностей; календарные события поддерживают world-global/campaign-scoped режимы; game-day значения не пересчитываются. Добавлены PostgreSQL fixtures, Compose/CI migration path и сценарий ручной DEV-приёмки только на Северном Королевстве. CI и DEV acceptance ожидаются.
- 2026-12-02 — Project checks run 46845360442 завершился success на c2d7332: migration 0013 и campaign_time_scope_tests прошли на PostgreSQL 15/16/18, migration re-run, runtime grants, Foundry persistence/sync integration, Go format/tests/vet, Compose, docs и operations зелёные. DEV acceptance остаётся открытой.

- 2026-12-02 — Владелец подтвердил ручную приёмку исходных /campaign, /calendar, /calendar-set на DEV: команды работают, абсолютный день меняется штатно; пожелания — управление метаданными календаря и создание/редактирование кампаний из Discord. Добавлены migration 0014, management API и slash-команды; новые проверки ещё ожидают CI и DEV.

- 2026-12-02 — Добавлены /campaign-create, /campaign-edit и /calendar-edit с RBAC settings.manage/calendar.manage, audit_log и узкими runtime grants (migration 0014). Migration 0014 добавлена в Compose/CI, календарные rules/version tables оставлены read-only. Исправление gofmt зафиксировано отдельным минимальным commit aa14116.
- 2026-12-02 — Project checks runs 46851271512 (push) и 46851287260 (PR) завершились success на aa14116: Go format/tests/vet, PostgreSQL 15/16/18 (включая migrations 0002–0014, migration re-run и campaign_calendar_management_tests.sql), Compose, docs и operations. Новые Discord-команды ожидают ручной DEV-приёмки.


- 2026-12-02 — DEV-приёмка завершена владельцем: все новые команды управления кампаниями и календарём работают. При первом запуске `/campaign-create` обнаружен недостаточный runtime grant на `game_worlds`; исправлено forward-only migration 0015, выдающей `SELECT(id, slug)` роли `foundry_api`. Удалён из lookup ненужный `FOR SHARE`, чтобы не расширять UPDATE-права. Project checks run 46856482055 завершился success на commit `deeaf6910b4dbec9e50735108171e9019c01f6ba`; владелец применил миграции и подтвердил работу команд. TASK-024 закрыта. Production не затрагивался.
