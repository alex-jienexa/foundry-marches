---
id: FM-REQ-001
title: 0. Спайк интеграции Foundry Relay
type: functional
status: verified
priority: must
created_at: '2026-11-17'
updated_at: '2026-11-29'
verification: test
owner: project-owner
related_tasks:
- TASK-002
---

# 0. Спайк интеграции Foundry Relay

## Statement

Подтвердить self-hosted Relay как безопасный и надёжный транспорт read-only доступа к Foundry Actor/PF2e данным, world sync и синхронизации Actor snapshots. Foundry остаётся единственным источником истины для Actor sheet data и PF2e mechanics. Relay не используется для записи в Actor или другие Foundry documents.

## Rationale and source

[Foundry architecture](../../docs/architecture/foundry.md), [ADR-0003](../decisions/ADR-0003-foundry-authority-and-read-only-relay.md), [TASK-002](../tasks/TASK-002.md).

Историческое предложение записи XP/level и произвольных Actor fields отменено текущим решением владельца и не является частью требования. Единственное отдельное будущее исключение — GM-authorized add/remove Item по TASK-019; оно не расширяет обычные read-only credentials и не относится к этому требованию.

WebDAV, ETag/If-Match, Obsidian, Campaign Codex и Foundry journals относятся к TASK-007, а не к этому требованию.

## Acceptance criteria

- [x] Self-hosted Relay deployment, pairing и REST access проверены.
- [x] Read-only получение PF2e Actor и реальных Actor Items проверено.
- [x] Raw snapshot сохраняется без потери неизвестных полей, null и пустых структур; world sync проверен.
- [x] SSE/hooks проверены end-to-end; события поступают через hooks.
- [x] Headless lifecycle работает в Production и поддерживается watchdog.
- [x] Global/per-minute limits, per-key limits и usage accounting проверены и задокументированы в Relay repository.
- [x] Активный Production key имеет только read scopes: entity:read, roll:read, chat:read, user:read, file:read, sheet:read, clients:read.
- [x] Результаты проверок и эксплуатационные ограничения зафиксированы; проверки не изменяют Foundry Actor.

## Verification

Read-only Relay requests; SSE event test triggered by manual edit in Foundry UI; inspect effective non-secret Relay configuration and API key scopes. Сверить Actor snapshots до/после. Не проводить тесты записи XP/level/coins.

## Notes

Foundry — authority. Единственное разрешённое исключение для будущего приложения — GM-authorized add/remove Item по ADR-0003, отдельная задача TASK-019.


## Verification update — 2026-11-29

Production API key scopes: `entity:read`, `roll:read`, `chat:read`, `user:read`, `file:read`, `sheet:read`, `clients:read`. No write scopes are enabled. SSE is verified end-to-end through Foundry hooks; per-hook application handling is tracked separately. Headless lifecycle is active in Production and monitored/recovered by watchdog. Relay has no global limits, per-key request count is unlimited, and the environment-configured rate limit is 300 requests/minute. Configuration and usage counters are documented in the Relay repository.
