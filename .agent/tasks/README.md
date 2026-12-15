# Tasks

Tasks are bounded execution units. A task must have one clear objective, a complete user scenario when user-facing, dependencies, acceptance criteria and verification evidence.

## Naming and lifecycle

- IDs are stable and never reused.
- Lifecycle: backlog, ready, in_progress, blocked, review, done, cancelled.
- blocked requires a concrete blocker, owner and unblock condition.
- review means implementation is proposed complete but independent review, CI or required manual acceptance remains.
- done requires all acceptance criteria and required checks, or an explicitly owner-approved exception.
- The frontmatter in each task file is the canonical status. This table is an index and must match it.
- Reconcile status against code, tests, CI, acceptance docs and owner confirmation; never infer done from code presence.

Copy TASK_TEMPLATE.md for new work.

## Mandatory Foundry boundary

ADR-0003 applies to every task:
- Foundry is the only source of truth for Actor sheet data and PF2e mechanics.
- Relay is read-only by default. Item writes are restricted by ADR-0005 and the exact fixed Backend operations.
- Never implement a generic Relay write proxy. Every Item mutation requires Backend authorization, durable audit, idempotency, safe timeout handling and read-back.
- Currency, XP, level, attributes, ownership, permissions and arbitrary Actor writes remain forbidden.
- Application-owned campaign state remains writable in the application DB under its own authorization/audit rules.

## Product principle

**Одна игровая задача — один понятный пользовательский сценарий.** Design from the user's intent through confirmed outcome, feedback and safe recovery. Slash commands and buttons are entry points, not a reason to split one user goal into multiple disconnected flows. See [UX process](../../docs/development/ux-process.md) and PAD operating model.

## FoundryMarches — полный реестр задач

| ID | Задача | Статус |
|---|---|---|
| TASK-001 | Bootstrap контекста и процесса | done |
| TASK-002 | Спайк интеграции Foundry Relay | done |
| TASK-003 | Основа приложения и Production operations | in_progress |
| TASK-004 | Персонажи и read-only интеграция Foundry | in_progress |
| TASK-005 | Базовый lifecycle приключений | done |
| TASK-006 | Награды и экономика | backlog |
| TASK-007 | Wiki, Obsidian, Campaign Codex | backlog |
| TASK-008 | Карты | backlog |
| TASK-009 | Календарь и погода | backlog |
| TASK-010 | Экспедиции | backlog |
| TASK-011 | Фракции | backlog |
| TASK-012 | Торговое предприятие | backlog |
| TASK-013 | Расширенное | backlog |
| TASK-014 | Stabilize Production and prove backup recovery | in_progress |
| TASK-015 | Read-only Foundry Item search | in_progress |
| TASK-016 | NPC Discord webhooks | ready |
| TASK-017 | GitHub Releases automation | in_progress |
| TASK-018 | Production deploy gate | backlog |
| TASK-019 | GM Item add/remove exception | in_progress |
| TASK-020 | Bot → API idle HTTP connections | backlog |
| TASK-021 | Foundry Chat ↔ Discord bridge | done |
| TASK-022 | Calendar clock persistence | done |
| TASK-023 | DB-driven calendar engine | done |
| TASK-024 | Campaign/world/calendar integration | done |
| TASK-025 | Adventure GM panel | done |
| TASK-026 | v0.2.6 Foundry Items and rewards | in_progress |
| TASK-027 | Item give to character | in_progress |
| TASK-028 | PF2e Party Sheet research | blocked |
| TASK-029 | Adventure rewards management | in_progress |
| TASK-030 | Item deal negotiation | in_progress |
| TASK-031 | Actor-to-Actor deal execution | in_progress |
| TASK-032 | GM item deals | in_progress |
| TASK-033 | Deal admin audit | in_progress |
| TASK-034 | Item deals UX | done |
| TASK-035 | Upstream Relay 4.0.0 adaptation | done |
| TASK-036 | Character roleplay | review |
| TASK-037 | Player home /me | in_progress |
| TASK-038 | /say alias and single-character auto-selection | in_progress |
| TASK-039 | Adventure browser | in_progress |
| TASK-040 | User notification center | done |
| TASK-041 | Character card action hub | review |
| TASK-042 | Contextual /help refresh | review |
| TASK-043 | Scenario-first UX process and acceptance | review |

## Status notes and evidence boundaries

- TASK-021 is done per its task frontmatter and owner acceptance dated 2026-12-01; its acceptance on the custom Relay is historical. Upstream Relay 4.0.0 compatibility is separately tracked by TASK-035.
- TASK-025 is done: owner confirmed DEV acceptance on 2026-12-15; Project checks #1365 passed.
- TASK-026 and TASK-027 are in_progress: code paths are documented/partly implemented, but required manual DEV acceptance remains. Any Foundry write acceptance requires a new active credential and explicit owner approval; the previously revoked credential must not be used.
- TASK-028 is blocked pending read-only Party Sheet research and a separate owner decision; no Party Actor write is authorized.
- TASK-029 is in_progress: reward operation history exists; draft reward management and safe recovery remain.
- TASK-030–033 are in_progress: negotiation work exists, but execution, admin outbox delivery, full tests and safe Relay contract verification remain. No Production mutation.
- TASK-034 is done as a UX specification/implementation slice; multi-user live acceptance is limited by the current single-owner test setup and must not be represented as verified.
- TASK-035 is done: owner confirmed upstream Relay 4.0.0 DEV acceptance on 2026-12-15; Project checks #1365 passed. TASK-036 is review: owner clarified the HTTP 400 acknowledgement defect had already been fixed; final live acceptance evidence is not yet written into the task.
- TASK-003/004 remain in_progress while production operations, full RBAC/audit and sync outage/recovery acceptance are outstanding.
- TASK-006–013 are the long-term roadmap backlog; completed calendar/Discord vertical tasks do not close these stages.
- TASK-037, TASK-038 and TASK-040 were accepted by the owner after manual DEV verification on 2026-12-15 and are done. TASK-039 remains in_progress because its level-compatibility filter and full acceptance criteria are not complete. Project checks #1402 passed on `8508f65` (7/7 jobs), including the navigation, notification custom_id fix and adventure catalog/GM workspace. TASK-039 still has the compatibility filter and manual acceptance open. TASK-041 and TASK-042 have implementation and automated tests; manual Discord review remains. TASK-043 has the repeatable acceptance procedure and dated audit report; it remains in review pending independent owner review.

## Последний аудит и CI

- Project checks [#1435](https://github.com/alex-jienexa/foundry-marches/actions/runs/49559122453) завершился success на commit `3c66fc1` (7/7 jobs: Backend, Compose, Documentation, Operations, PostgreSQL 15/16/18). Проверены gofmt, `go test ./...`, `go vet ./...`, Compose build, документация и DB matrix. Включает TASK-041 contextual character card, TASK-042 role-aware /help, а также ранее реализованные UX сценарии.

- 2026-12-15: status audit TASK-001–043 recorded in [task status audit](../../docs/development/task-status-audit-2026-12-15.md). Status counts after owner acceptance: 13 done, 14 in_progress, 4 review, 1 ready, 10 backlog, 1 blocked. TASK-025 and TASK-035 closed on owner confirmation; TASK-036 is review after owner clarified the HTTP 400 was already fixed.
- Project checks [#1368](https://github.com/alex-jienexa/foundry-marches/actions/runs/49529794387) завершился success на commit `c2d8673` (7/7 jobs: Backend, Compose, Documentation, Operations, PostgreSQL 15/16/18). Backend gofmt, `go test ./...`, `go vet ./...`; Compose build; DB migration 0027, notification SQL tests, migration re-run, integration and concurrency tests прошли. Run включает режим «Мастер» в TASK-038. DEV acceptance TASK-037/038/040 остаётся открытой.

## Dependency and sequencing guidance

1. Preserve production/security blockers; record final TASK-036 live evidence and finish operational TASK-014/018 acceptance as environments permit.
2. TASK-043 establishes scenario-first process and status reconciliation.
3. Build player-facing entry points in a coherent order: TASK-037 (/me), TASK-038 (/say), TASK-039 (adventures), TASK-040 (notifications), TASK-041 (character card), TASK-042 (/help).
4. TASK-040 must audit and reuse existing outbox/inbox mechanisms before proposing schema changes.
5. TASK-041 connects only implemented capabilities; item write controls stay hidden until TASK-027 acceptance, and incomplete deal/reward workflows are not advertised in /help.
