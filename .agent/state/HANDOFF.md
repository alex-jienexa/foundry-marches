# Передача контекста FoundryMarches

## Состояние на 2026-11-29

Рабочая ветка: `feat/conventional-commits`. Перед следующими изменениями обязательно проверить точный HEAD и повторно получить актуальные SHA файлов. Ветка создана от `main` commit `8a69f78fb2a1bafe44fb8203a3a5e82656a0d5eb`. Не создавать PR и не выполнять merge: владелец делает это самостоятельно.

## Состояние этапов и версия

- TASK-002 / этап 0 — `done`: scopes, SSE hooks, Production Headless lifecycle + watchdog и Relay limits/usage проверены.
- TASK-003 / этап 1 — `in_progress`: Production API/Bot/PostgreSQL работают; остаются полный RBAC/audit, backup/restore drill, clean-install/migrations и мониторинг.
- TASK-004 / этап 2 — `in_progress`: read-only sync (18 Actors / 5 min), Actor/Item snapshots и explicit Discord linking реализованы; остаются approval/ownership, slot limits, NPC lifecycle и durable sync retry/recovery.
- Текущая версия — v0.2beta; целевая — v0.3.0. Полные требования: [v0.3](../../docs/development/v0.3-requirements.md). Основной scope — TASK-005 (приключения) и TASK-006 (награды/экономика).

## Подтверждённая конфигурация Relay

- Production API key scopes: `entity:read`, `roll:read`, `chat:read`, `user:read`, `file:read`, `sheet:read`, `clients:read`; write scopes отсутствуют.
- SSE end-to-end работает через hooks; прикладная обработка каждого hook type должна быть раздельной.
- Headless session полноценно работает в Production и поддерживается watchdog.
- Per-key request count не ограничен; environment-configured rate limit — 300 requests/min; global limits отсутствуют. Конфигурация/usage counters записаны в Relay repository branch `fix/foundry-v14-headless-auth`.

## Действующее решение по Foundry

[ADR-0003](../decisions/ADR-0003-foundry-authority-and-read-only-relay.md) принято владельцем 2026-11-25.

- Foundry — единственный источник истины для Actor sheet data и PF2e mechanics.
- Relay integration read-only.
- Приложение не пишет XP, level, coins/currency, attributes, abilities, HP, AC, skills, class, ancestry, background, ownership/permissions, Actor flags или любые произвольные Actor fields.
- Единственное исключение — GM-authorized add/remove Item на существующем Actor (equipment, abilities и другие Items). Это отдельная узкая задача TASK-019.
- Item mutation требует server-side GM authorization, stable Item identifiers, dedicated least-privilege credential, operation ID/idempotency, audit, read-after-write verification и безопасного поведения при timeout/outage.
- Generic Relay write proxy запрещён. Read credentials остаются read-only; не выдавать write scope до завершения TASK-019 security review и owner approval.
- Ручные изменения в Foundry поступают в приложение через sync; приложение не перезаписывает их.
- App-owned campaign state хранится в PostgreSQL и не даёт приложению права записи в Foundry.

## Подтверждённый Production

- Production развёрнут в `/opt/foundry-marches/`, Compose project `foundry-marches-prod`.
- Отдельные API, Discord bot и PostgreSQL 18 Alpine; новая независимая Production БД, без переноса Dev данных.
- API доступен на loopback `127.0.0.1:8081`; PostgreSQL не опубликован на host port.
- Отдельные network и volume; API/Bot/PostgreSQL имеют memory limits и container hardening.
- Образы опубликованы в GHCR с immutable tag `sha-8a69f78`.
- Discord bot подключён к production guild.
- `/integration-status`: PostgreSQL, Foundry Relay и Foundry доступны; Foundry обнаруживает 18 Actor.
- Фоновая Foundry sync включена с интервалом 5 минут.
- `GET /livez` и `GET /readyz` вернули HTTP 200 `ok`.
- Владелец подтвердил работоспособность бота; пользовательская обратная связь ещё ожидается.
- Backup script, isolated restore rehearsal, host health report and systemd timer templates added to deployment bundle. CI restore rehearsal passed on 2026-11-29; no Production schedule enabled and no restore from a Production backup claimed yet.

### Изоляция и безопасность

Не трогать существующий Compose project `jienexyz`, его PostgreSQL volume/данные, Caddy, Redis, `catalog-container` и `rosochkinsad.ru`. Не удалять volumes и не выполнять destructive DB operations. Не просить/не публиковать значения `.env.prod`, токенов и ключей. Не менять firewall или Caddy без отдельного запроса.

Сервер Ubuntu 24.04, 1 vCPU, около 1.9 GiB RAM и 19 GiB root disk; свободное место после установки образов было около 4.7 GB. Наблюдать RAM/OOM и диск.

## Актуальные задачи

**Совместный активный фокус: TASK-003 + TASK-014.** Они выполняются как единый operational hardening workstream, сохраняя раздельные acceptance criteria.

Индекс: [tasks](../tasks/README.md); дорожная карта: [roadmap](../../docs/development/roadmap.md).

1. **TASK-003 + TASK-014 — foundation and Production operations:** review CI result; deploy migration 0005 only after backup; verify current backup schedule; copy backup off-host; run isolated restore rehearsal if disk allows; execute health report; complete RBAC/audit route matrix.
2. **TASK-005 — Adventures / stage 3:** full adventure lifecycle, applications, capacity and waitlist.
3. **TASK-006 — Rewards & economy / stage 4:** app-owned ledger, rewards, shops, treasure budgets and safe fulfillment.
4. **TASK-015 — Foundry Item search:** read-only Actor/Compendium search.
5. **TASK-016 — NPC Discord webhooks:** GM-only, dynamic NPC name/avatar, channel allow-list, secure credentials and audit.
6. **TASK-017 — Release automation:** GitHub Actions Release, SemVer validation and Conventional Commit release notes.
7. **TASK-020 — Idle HTTP connections:** preventive Bot → API keep-alive lifecycle improvement; low priority, not a production incident.
8. **TASK-021 — Foundry Chat → Discord:** read-only ordinary chat and existing dice roll results; per-hook handlers and privacy controls.
9. **TASK-004 — Characters/Foundry:** finish approval/rejection, ownership confirmation, slots, NPC lifecycle and sync retry/recovery.
10. **TASK-018 — Deployment gate:** immutable image update, health checks and rollback. Automatic CD stays disabled until gates pass and owner explicitly approves.
11. **TASK-019 — GM Item add/remove:** sole Foundry write exception, only after security review and narrow adapter design.

Continue full product stages 3–11; vertical tasks do not replace stage acceptance.

## Engineering process

- Conventional Commits 1.0.0 is mandatory; see `.agent/protocols/COMMIT_CONVENTIONS.md`.
- No PR/merge unless explicitly requested.
- Do not claim tests/build/CI passed without actual output or confirmed CI.
- Work only in `src/` for application code; docs and PAD remain outside `src/`.
- Before GitHub edits, verify branch HEAD and fetch current file SHA. Use separate Conventional Commit per file update per current project workflow.

## Known implementation constraints

- Preserve raw Actor snapshots, unknown fields, nulls and empty objects.
- Distinguish real `Actor.items[]` from Compendium references in `system.items`.
- Never use localized Item names as identifiers; use IDs, slugs, UUID and compendiumSource.
- Do not execute arbitrary PF2e Rule Elements.
- Do not create Actors automatically or infer ownership.
- Do not use Foundry sync token as user authentication.
- Never enable generic Relay write scopes or expose write credential to players.
- Never disturb unrelated host services or Production volumes.


## EOF observation — 2026-11-29

Bot → API integration-status вернул EOF один раз около 14:00 local time; за следующие 25 минут ошибка не повторилась и приложение продолжало работать. Не считать блокирующим production bug и не выполнять hotfix/restart. Возможное совпадение Bot health interval 60s и API IdleTimeout 60s остаётся гипотезой. Профилактика вынесена в TASK-020 для v0.3.

## TASK-003 + TASK-014 implementation — 2026-11-29

Repository-only changes in feat/conventional-commits:
- Added audited /role-revoke and /role-unmap Discord commands; server-side settings.manage check and role allow-list permit only player/gm.
- Added migration 0005_runtime_privilege_hardening.sql to remove legacy broad DML grants from foundry_api while retaining narrow column-level Foundry snapshot/inventory sync and Actor-link writes plus append-only audit access. Fresh Compose bootstrap also no longer grants broad DML.
- Added SQL privilege-boundary assertions and CI migration/re-run checks.
- Hardened backup artifact permissions/checksum; added isolated disposable PostgreSQL restore rehearsal, disk-space guard, host resource/container/API/OOM report and systemd backup service/timer templates.
- Deployment bundle now includes the new migration, scripts and unit files; production runbook documents installation and verification.

Pending human/host verification:
- GitHub Actions CI passed on commit 7045e57f: docs integrity, Go formatting/tests/vet, Compose validation, PostgreSQL 15/16/18 migrations/privileges, ShellCheck and isolated PostgreSQL 18 restore rehearsal.
- Apply migration 0005 to existing Production DB only after a fresh verified backup and approved deployment.
- Confirm whether cron/systemd backup schedule already exists before enabling the supplied timer; configure off-host copy.
- Verify Production backup/restore from a real Production archive and run the health report on server after checking available disk space.
- Complete full authorization and audit test matrix; TASK-003 and TASK-014 remain in_progress.
