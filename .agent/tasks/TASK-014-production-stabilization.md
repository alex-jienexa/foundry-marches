---
id: TASK-014
title: Stabilize Production and prove backup recovery
status: in_progress
priority: critical
assignee: project-owner
created_at: '2026-11-25'
updated_at: '2026-11-29'
estimate: null
parent: null
depends_on:
- TASK-003
requirement_ids:
- FM-REQ-002
files_owned:
- docs/operations/
- docs/verification/
- scripts/
- deploy/systemd/
labels:
- production
- operations
---

# Stabilize Production and prove backup recovery

## Objective

Подтвердить, что текущий Production можно безопасно эксплуатировать и восстановить после сбоя, не затрагивая соседние сервисы.

## Context

Production запущен в отдельном Compose project `foundry-marches-prod`; API/Bot/PostgreSQL работают, Relay/Foundry доступны. Backup/restore drill ещё не подтверждён. Сервер ограничен примерно 1.9 GiB RAM и 19 GiB root disk.

## Scope

- Собрать обратную связь игроков и зарегистрировать дефекты.
- Проверить расписание и фактическое создание backup.
- Проверить целостность backup и выполнить restore только в отдельную тестовую БД/изолированную среду.
- Наблюдать RAM, OOM events, disk usage, Docker logs и health endpoints.
- Зафиксировать operational runbook и пороги реагирования.

## Safety constraints

Не трогать Compose project `jienexyz`, его volumes, Caddy, Redis, `catalog-container`, `rosochkinsad.ru`; не менять firewall; не удалять volumes; не выполнять destructive DB operations; не публиковать секреты.

## Acceptance criteria

- [ ] Игровая обратная связь собрана и заведён список проблем.
- [ ] Backup выполняется по расписанию и его артефакт проверяется.
- [ ] Restore успешно выполнен в отдельную пустую test DB; Production DB/volume не затрагивались.
- [ ] RAM/OOM/disk/log monitoring и предупреждения описаны и проверены.
- [x] Runbook содержит backup, restore, диагностику и восстановление API/Bot.
- [x] Repository work only; no Production host, Docker project, volumes or listed neighboring services were modified.

## Verification

Предоставить команды и выводы владельцу; зафиксировать отчёт в `docs/verification/`. Не отмечать задачу done до фактического restore drill.

## Progress log

- 2026-11-25 — Создана по результатам Production deployment.

- 2026-11-29 — Добавлены checksum verification и права 0600/0700 в backup script; создан изолированный restore rehearsal через временный PostgreSQL 18 container без volume/port/network; создан Production health report с disk/memory/container/API/OOM checks; добавлены systemd service/timer templates и инструкции. Фактическое включение расписания, копирование off-host, запуск health report и успешный restore drill остаются pending до проверки на сервере.

- 2026-11-29 — CI run `7045e57f` successfully created a custom-format dump from an ephemeral test database, verified SHA-256, restored it into an isolated PostgreSQL 18 container without published ports, volumes or network access, validated required tables and removed the temporary container. This validates the rehearsal script; a Production backup restore, scheduler installation, off-host copy and on-host health report are still pending.

- 2026-11-29 — Исправлен `scripts/backup-postgres.sh`: Compose project теперь явно задан как `foundry-marches-prod` по умолчанию, с возможностью переопределения через `COMPOSE_PROJECT_NAME`. Это предотвращает запуск systemd backup против случайного Compose project `foundry-marches`. Изменение проверено статически; фактический запуск systemd unit и production restore пока не подтверждены.
