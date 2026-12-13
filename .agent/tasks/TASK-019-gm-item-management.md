---
id: TASK-019
title: Implement GM-authorized Foundry Item add/remove
status: in_progress
priority: high
assignee: unassigned
created_at: '2026-11-25'
updated_at: '2026-12-12'
estimate: null
parent: null
depends_on:
- TASK-004
- TASK-015
requirement_ids:
- FM-REQ-014
- FM-REQ-003
files_owned:
- src/backend/
- tests/
- docs/architecture/foundry.md
labels:
- foundry
- relay-write-exception
- gm-only
- security
---

# Implement GM-authorized Foundry Item add/remove

## Objective

Реализовать единственное разрешённое исключение из read-only Foundry boundary: Мастер может добавить или удалить конкретный Item на существующем Actor.

## Allowed operations

- Add an existing Item to an existing Actor.
- Remove an existing Item from an existing Actor.
- Item categories include equipment, abilities and other supported Foundry Items.
- No Actor creation/deletion, no arbitrary Actor update, no XP/level/currency/attribute/ownership writes.

## Required controls

- GM permission checked server-side on every request.
- Explicit target Actor and Item identity; use stable UUID/ID/slug/compendiumSource, never localized name alone.
- Validate world, Actor type, Item compatibility, quantity and source before mutation.
- DEV v0.2.6 credential exception: the owner approved retaining Relay `search` and adding broad `entity:write` to the existing `FOUNDRY_RELAY_API_KEY`; `search` is read-only, while `entity:write` is broader than Item writes and Relay 3.4.1 offers no narrower scope. Do not add a new key/ENV. Keep the key server-side and expose only the fixed `GiveItem` method. Production remains disabled pending security review and explicit approval.
- No generic Relay URL/endpoint passthrough.
- Durable operation ID, idempotency and audit event; do not blindly retry uncertain outcomes.
- Read Actor back from Foundry and verify the intended Item state before reporting success.
- If Relay is unavailable or read-back is inconclusive, leave operation pending/needs-GM-review; never claim success from local DB mutation.
- Update application snapshot only from the read-back/sync result.

## Acceptance criteria

- [ ] GM can add a supported Item by stable identifier to a selected Actor.
- [ ] GM can remove a selected Item with confirmation and clear semantics for quantity/stacking.
- [ ] Non-GM and unlinked/unauthorized Actor requests are denied.
- [ ] Repeated request with same operation ID does not duplicate effects.
- [ ] Audit records actor, initiator, action, Item identity, operation ID and outcome without credentials.
- [ ] Read-back verifies final Actor Items; ambiguous outcomes require GM review.
- [ ] Tests prove XP, level, currency, attributes, ownership and arbitrary Actor updates cannot be written through this path.
- [ ] Relay outage/timeout does not cause unsafe retry or false success.
- [ ] Production write scopes are not enabled until security review and owner approval.

## Verification

Unit, authorization, idempotency and PostgreSQL tests; mocked Relay contract tests; isolated Foundry test-world integration; owner-approved production rollout after acceptance.

## Progress log

- 2026-11-25 — Created to encode the sole permitted Foundry write exception.
- 2026-12-12 — TASK-026 implements DEV-only GM Item addition through fixed Relay `POST /give`, durable adventure reward operation ledger, idempotency, audit, Actor read-back and mirror refresh. Item removal is not implemented; TASK-019 remains in_progress. Owner-approved reuse of the existing Relay key is recorded as a broad-scope DEV exception in ADR-0003.

- 2026-12-12 — Read-back проверки усилены до точного изменения количества; передача unstacked Item разрешена только в количестве 1 и подтверждается отсутствием Item в Actor источника. Регрессионные тесты и Project checks run `48986862804` passed на HEAD `fd4c14351213cd46fb85d93dc063f2b04d243920`. Удаление Item остаётся не реализовано.
