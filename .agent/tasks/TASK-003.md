---
id: TASK-003
title: 1. Основа приложения и Production operations
status: in_progress
priority: high
assignee: unassigned
created_at: '2026-11-17'
updated_at: '2026-11-29'
estimate: null
parent: null
depends_on:
- TASK-001
requirement_ids:
- FM-REQ-002
files_owned:
- src/backend/
- src/frontend/
- tests/
- docs/
- .github/workflows/ci.yml
labels:
- stage-1
- foundation
- production
---

# 1. Основа приложения

## Objective

Завершить основу приложения: устойчивый Go API, PostgreSQL, Discord-first identity/authorization, аудит, миграции, контейнеризация, backup/restore и безопасная эксплуатация.

## Context

- Решение владельца: Discord bot/guild — основной пользовательский интерфейс; browser Discord OAuth и browser sessions не входят в текущую архитектуру.
- Foundry credentials и Relay token не являются пользовательской авторизацией.
- Foundry authority boundary: [ADR-0003](../decisions/ADR-0003-foundry-authority-and-read-only-relay.md).
- Production уже развёрнут, но operational milestone не равен закрытию полного этапа.

## Scope

- Go backend/API, PostgreSQL schema/migrations and integration tests.
- Discord Gateway bot, registration, owner bootstrap, RBAC and revocation.
- Separate bot-to-API service authentication.
- Audit coverage for privileged actions and security-sensitive workflows.
- Docker Compose and reproducible clean installation.
- Production backup schedule, backup verification and restore drill.
- Resource/log monitoring and documented operational procedures.

## Excluded

- Discord OAuth/browser sessions unless separately approved.
- Any Foundry writes except the narrow GM Item add/remove exception in ADR-0003 / TASK-019.
- Automatic Production CD; gated by TASK-018 and explicit owner approval.

## Acceptance criteria

- [x] API, PostgreSQL, Discord bot and separate internal service authentication are deployed.
- [x] Production API health endpoints return HTTP 200; owner confirmed bot operation.
- [ ] RBAC administration/revocation and all privileged routes have complete authorization tests.
- [ ] Audit coverage is complete for privileged operations.
- [ ] Backup schedule is active and a restore into a separate empty test database is demonstrated.
- [x] Clean installation schema and migrations 0002–0005 are reproducible in CI from an empty PostgreSQL database; migration re-run is verified.
- [ ] Production resource/log monitoring and incident/rollback runbook are verified.
- [x] No Foundry write path exists outside the explicit Item exception (Relay adapter uses GET only; TASK-019 write exception is not implemented/enabled, so current application has no Foundry write path).

## Verification

- CI: backend unit/integration tests, gofmt, go vet, database schema tests.
- Runtime: health/readiness, bot registration and permission tests.
- Operations: create backup, validate it, restore to isolated test DB and verify application data; do not touch Production data or volumes during the drill.

## Progress log

- 2026-11-18 — Go API, PostgreSQL, Discord Gateway bot, internal service token, registration and baseline RBAC implemented.
- 2026-11-25 — Production API/Bot/PostgreSQL deployed in isolated Compose project; /livez and /readyz HTTP 200; Relay/Foundry reachable. Backup/restore and full audit acceptance remain open.


- 2026-11-29 — Повторно подтверждено Production состояние: API, PostgreSQL и Discord bot работают; bot-to-API service token используется отдельно от Foundry Relay credentials; health/readiness и integration-status отвечают успешно. Это закрывает deployment/bootstrap acceptance, но не полный RBAC/security audit, backup/restore drill, clean-install/migration и operational monitoring.

- 2026-11-29 — Добавлены прямые RBAC revoke/unmap операции для ролей player/gm с серверной проверкой settings.manage и audit_log; slash-команды /role-revoke и /role-unmap. Добавлена migration 0005 для удаления широких DML grants у foundry_api, CI-проверки миграций и ограничений DB privileges. Полный authorization test matrix, audit coverage, runtime deployment/migration и operational checks остаются открытыми.

- 2026-11-29 — CI green on `7045e57f`: documentation integrity, Go formatting/tests/vet, Compose config, SQL schema/concurrency checks on PostgreSQL 15/16/18, migrations 0002–0005 and idempotent re-run, least-privilege role assertions, ShellCheck and isolated backup restore rehearsal all passed. TASK-003 remains open for complete route authorization tests, audit coverage, Production backup schedule/restore and host monitoring.

- 2026-11-29 — В ветке `feat/v0.3` добавлен русскоязычный GM review flow для заявок self-connect с серверной проверкой `characters.approve`, транзакцией и аудитом. Backup script теперь явно использует Compose project `foundry-marches-prod` (или `COMPOSE_PROJECT_NAME`), чтобы systemd не обращался к проекту с именем по умолчанию. Полный RBAC route matrix, audit review и проверка backup job на Production host ещё не выполнены. Добавлена migration 0006 для аудируемого решения по заявке с ограничением UPDATE прав на character_link_actions; CI проверка обновлена, но ещё не запускалась.
