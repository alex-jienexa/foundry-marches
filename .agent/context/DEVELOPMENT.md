# Разработка — порядок и состояние

Проект находится в активной реализации. Полный [план](../../docs/development/roadmap.md), [контрольные точки](../../docs/development/milestones.md), [workflow](../../docs/development/workflow.md), [фактические проверки](../../docs/verification.md).

## Текущее состояние

- TASK-002 (этап 0) — `done` (2026-11-29): self-hosted Relay, read-only Actor/Item retrieval, lossless snapshots, Production API key scopes (entity:read, roll:read, chat:read, user:read, file:read, sheet:read, clients:read), SSE end-to-end через hooks, Headless lifecycle в Production с watchdog и фактические Relay limits/usage подтверждены. Per-key request count не ограничен; environment rate limit — 300 requests/min; global limits отсутствуют. WebDAV ETag/If-Match и Campaign Codex относятся к TASK-007.
- TASK-003 (этап 1) — `in_progress`: Go API, PostgreSQL/Compose, bot-to-API service auth, Discord bot и Production health/readiness работают. Полный RBAC/security audit, backup/restore drill, reproducible migrations/clean install и operational monitoring остаются незавершёнными. Browser OAuth/sessions исключены утверждённой Discord-first архитектурой.
- TASK-004 (этап 2) — `in_progress`: read-only Relay adapter, PF2e decoder/calculator, lossless Actor/Item snapshots, periodic Production sync (18 Actors / 5 min) и explicit Actor linking через Discord flow реализованы. Остаются approval/rejection, owner confirmation, slot limits, NPC lifecycle и durable sync retry/recovery.
- TASK-005…TASK-013 — backlog; этапы 3–11 не начаты.

Этап 0 закрыт. Этапы 1 и 2 остаются `in_progress` до полного выполнения scope и acceptance criteria. Следующая продуктовая цель v0.3 — TASK-005/006 (приключения, награды и экономика); см. docs/development/v0.3-requirements.md.

## Порядок реализации

Внутри этапа по возможности: миграции/DB tests → API/curl → bot → UI. Технические задачи разрешается переставлять при соблюдении зависимостей и без потери исходных продуктовых требований. Перед параллельной работой определить непересекающиеся owned files.

## Критические правила

- Не изменять Foundry Actor: текущая интеграция read-only.
- Не создавать application characters и не назначать владельцев автоматически.
- WorldID приложения — UUID; не заменять Relay world identifier.
- Не выполнять destructive DB operations и не удалять Docker volumes.
- Не добавлять production deployment или CD без отдельного одобрения владельца.
- CI workflow уже существует: documentation, database (PostgreSQL 15/16) и backend jobs. Удалённые workflow runs для текущей ветки на момент проверки отсутствовали; не заявлять успешный CI run без ссылки/результата.
- Не помещать секреты в репозиторий, логи, документы или чат.

Текущие blockers и действия — только в `state/current.yaml` и единственном `state/HANDOFF.md`. Вопросы владельца: [open-questions](../../docs/development/open-questions.md); отсутствующее ТЗ: [source-gaps](../../docs/development/source-gaps.md).
