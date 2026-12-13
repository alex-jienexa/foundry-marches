---
id: ADR-0003
title: Foundry is authoritative; Relay integration is read-only except GM item management
status: accepted
date: "2026-11-25"
deciders:
  - project-owner
related_requirements:
  - FM-REQ-014
related_tasks:
  - TASK-002
  - TASK-004
  - TASK-015
  - TASK-019
---

# ADR-0003: Foundry is authoritative; Relay integration is read-only except GM item management

## Context

Foundry VTT with PF2e owns the authoritative Actor sheet and all PF2e-derived character state. The application mirrors snapshots and provides campaign workflows, but must not become a competing writer for the Actor sheet. Earlier imported architecture text described broad Relay writes (XP, level, coins, ownership and arbitrary actor updates); that proposal conflicts with the project owner's current explicit direction and is superseded by this ADR.

## Decision

1. Foundry is the sole source of truth for Actor data and PF2e mechanics.
2. The application's Foundry integration is read-only by default. Relay is used to read Actors, Items, Compendium data, world structure required for supported reads, and change notifications where supported.
3. The application MUST NOT write XP, level, abilities, attributes, HP, AC, skills, class, ancestry, background, currency, ownership/permissions, actor identity, arbitrary Actor flags/system fields, or any other Actor state.
4. The only permitted write exception is GM-authorized addition or removal of an Item on a specific Actor. This covers equipment, abilities and other Foundry Items. It does not authorize arbitrary Actor updates or creation/deletion of Actors.
5. Item mutations must be explicit, narrow operations, addressed by stable Item UUID/ID/slug/source identifiers rather than localized display names. The implementation must validate the GM permission, target Actor, world, Item source and operation intent; record an audit event and idempotency key; avoid blind retries; and read the Actor back from Foundry before reporting success.
6. If Relay is unavailable, item mutations remain pending/failed safely and must not be simulated by mutating the application's mirror. The Foundry snapshot remains the observed truth.
7. Application-owned campaign data (adventure status, approvals, reputation, expedition state, shop stock, ledgers, etc.) remains writable in the application database according to its own authorization and audit rules. This does not make Foundry writable.
8. Relay credentials used for ordinary application reads should not include write scopes. **Owner-approved DEV exception for v0.2.6:** Relay 3.4.1 exposes `entity:write` as a broad scope and has no Item-only scope. The owner has approved retaining the existing read-only `search` scope and adding the broad `entity:write` scope to the server-side `FOUNDRY_RELAY_API_KEY`; no new key or ENV variable is introduced. This is an explicit least-privilege deviation, not a claim that the credential is narrowly scoped. The key stays only in the Backend API process; only the fixed `GiveItem` method may invoke Relay `POST /give`; no generic endpoint proxy or client exposure is allowed. This approval is DEV-only: do not enable or deploy the write scope in Production until a separate security review and explicit Production approval.

## Credential exception record

- 2026-12-12 — Owner approved using the existing `FOUNDRY_RELAY_API_KEY` with Relay `search` + `entity:write` for the DEV Item reward vertical; `search` is read-only, while `entity:write` is broad. Relay 3.4.1 cannot restrict this scope to Item operations, so the residual risk is broad write capability at the credential boundary. Backend code must keep the only exposed write method fixed to `/give`, GM-only, operation-ledger-backed, idempotent and read-back-verified. No Production rollout is authorized by this decision.

## Consequences

- Earlier proposed XP/level/currency/ownership write flows are removed from the implementation plan.
- External edits in Foundry are ingested through snapshots/sync and must not be overwritten by the application.
- Item management is a separate privileged capability and must not be generalized into a generic Relay proxy.
- Proposed ADR-0004 describes a possible additional, narrowly scoped public ChatMessage creation operation for the Discord bridge. It is not accepted by ADR-0003 and is not authorized for implementation or credential issuance until separately approved after the Relay contract and privacy model are verified.
- Read-after-write verification, durable audit and idempotency are mandatory for the exception.
- Legacy architecture text below this decision is historical source material and must be interpreted through this ADR.

## Verification

- Code review and tests prove that no general Actor update/write operation is reachable from application flows.
- Tests prove that only GM-authorized Item add/remove operations can invoke Relay write methods.
- Integration tests verify idempotency, audit, read-back and safe behavior on Relay failure.

## Supersession

This ADR supersedes any conflicting proposed write behavior in the imported Foundry architecture plan. It does not delete the historical source text.

2026-12-13 scope clarification: ADR-0005 supersedes items 4–5 and fixed-writer details in item 8 only for its explicitly enumerated Item grant/deal use cases. The prohibition on currency and arbitrary Actor writes remains binding. Relay is not modified. The previously used Relay credential has since been revoked; do not use it.
