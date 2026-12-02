---
id: TASK-023
title: Реализовать универсальный DB-driven движок календарей
status: done
priority: high
assignee: unassigned
created_at: 2026-12-02
updated_at: 2026-12-02
estimate: null
parent: null
depends_on:
  - TASK-022
requirement_ids: []
files_owned:
  - src/backend/internal/calendar/engine.go
  - src/backend/internal/calendar/engine_test.go
  - src/backend/internal/discordapi/calendar_repository.go
  - src/backend/internal/discordapi/calendar_api.go
  - src/backend/internal/discordapi/calendar_clock.go
labels:
  - calendar
  - database
  - discord-api
---

# Реализовать универсальный DB-driven движок календарей

## Objective

Заменить привязку календарных преобразований к Северному летоисчислению на универсальный движок, который загружает правила выбранной версии календаря из PostgreSQL и выполняет преобразования абсолютного игрового дня и структурированной даты.

## Context

- TASK-022 добавила world-scoped calendars, calendar_versions, months, weekdays, leap rules, special days и manual game clock.
- Северный календарь — регрессионный эталон; его absolute day 871712 должен отображаться как 3 Снеготая 2389 года.
- Calendar versions выбираются по effective_from_day; sealed versions и историческая интерпретация дат неизменны.
- Не создавать параллельные таблицы и не менять Foundry/Relay authority boundary.
- Текущая задача не закрывает полный этап TASK-009.

## Scope

### Included
- Чистый Go engine для правил конкретной calendar version.
- DB repository, загружающий calendar_versions и связанные months/weekdays/leap rules/special days.
- Поддержка переменного числа и длины месяцев, произвольной недели, special days вне недельного цикла, intercalary months, leap rules, negative years и configurable year zero.
- Использование одного DB-driven engine в calendar convert, state и clock set.
- Сохранение optimistic concurrency, GM RBAC, audit и append-only history.
- Unit и PostgreSQL integration tests для Северного и календаря иной структуры.

### Excluded
- GM CRUD календарей и calendar versions.
- Calendar events CRUD и integration с adventures.
- Public Web API, UI, weather и внутриигровые часы.
- Новые таблицы, если текущей схемы достаточно.
- Изменения Foundry Actor или Relay.

## Domain semantics

- Leap rule срабатывает, если календарный год удовлетворяет year ≡ offset_years (mod every_n_years); extra_days добавляются в month_ord.
- days_per_year — длина обычного года: сумма базовых длин месяцев и special days.
- Special days вставляются сразу после after_month_ord; day_of_year — их one-based позиция в обычном году.
- Intercalary months и special days не продвигают недельный цикл.
- Anchor date соответствует effective_from_day; anchor_weekday_ord задаёт weekday этой даты.
- При отсутствии года 0 календарные годы −1 и 1 соседние; правила leap years применяются к отображаемому номеру года.

## Acceptance criteria

- [x] Чистый engine не зависит от SQL/HTTP/Discord и поддерживает описанные календарные структуры.
- [x] Repository загружает неизменяемый snapshot конкретной calendar version из PostgreSQL.
- [x] Convert/state/clock set используют DB-driven engine вместо статического North calendar.
- [x] Северный календарь сохраняет текущую дату, форматирование, особые дни и weekday; DB regression проверяет roundtrip на 200 последовательных днях.
- [x] Добавлен PostgreSQL integration fixture для второго календаря с другой структурой и проверены roundtrip/leap/intercalary semantics.
- [x] Go tests/vet/format и PostgreSQL 15/16/18 CI проходят.
- [x] DEV acceptance проходит: North calendar state/convert/clock set согласованы, absolute↔date roundtrip проверен, права GM/player и stale-write HTTP 409 подтверждены.
- [x] Ошибка или отсутствие calendar version не приводит к fallback на Северный календарь.
- [x] Production не затрагивается.

## Verification

- cd src/backend && go test ./...
- cd src/backend && go vet ./...
- gofmt check для изменённых Go файлов.
- PostgreSQL integration tests на migration DB для North и второго календаря.
- Проверить API: convert absolute→date, date→absolute, state, GM clock set, stale expected day → HTTP 409.
- DEV guild acceptance; Production не менять.

## Risks and rollback

- Ошибочная трактовка offset_years, anchor или intercalary weekday может сдвинуть исторические даты. Семантика закреплена здесь и должна проверяться отдельными fixtures.
- Не менять migration 0011 и не переинтерпретировать уже сохранённые absolute days.
- При сбое откатывать только application commit; не менять и не удалять DB data/volumes.
- Не считать задачу завершённой до PostgreSQL и DEV verification.

## Progress log

- 2026-12-02 — Создана вертикальная задача после подтверждения работоспособности календарных Discord Embed.
- 2026-12-02 — Добавлен общий Go engine, DB snapshot loader и подключение convert/state/clock set к выбранной версии календаря.
- 2026-12-02 — Первый CI run 46832396861 остановился на gofmt; все шесть затронутых Go-файлов приведены к gofmt, добавлена проверка фактического DB anchor Северного календаря.
- 2026-12-02 — CI run 46833899687 подтвердил North DB regression (текущая дата, особый день, weekday, roundtrip на 200 дней), no-fallback и fixture альтернативного календаря на PostgreSQL 15/16/18.
- 2026-12-02 — Владелец подтвердил успешную DEV-приёмку: absolute→date→absolute roundtrip, соседние даты, согласованность state/convert/clock set, проверка GM/player permissions и stale-write HTTP 409. Все критерии TASK-023 приняты.
