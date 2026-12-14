# Tasks

Tasks are bounded execution units. A task must be small enough to review and have a clear completion contract.

## Naming and lifecycle

- File name: `TASK-NNN-short-name.md`; IDs use the `TASK-NNN` form.
- IDs are stable and never reused.
- Lifecycle: `backlog`, `ready`, `in_progress`, `blocked`, `review`, `done`, `cancelled`.
- `blocked` can be entered from any non-terminal state; record the blocker and owner.
- A task is `done` only when acceptance criteria and required checks pass, or an explicitly approved exception is documented.
- Reopening a completed task requires a reason in the task history.

Copy `TASK_TEMPLATE.md` for new work. Use `created_at`, `updated_at`, `depends_on`, and `requirement_ids` as defined in `schemas/task.schema.yaml`.

## Mandatory Foundry boundary

[ADR-0003](../decisions/ADR-0003-foundry-authority-and-read-only-relay.md) is binding for every task:
- Foundry is the only source of truth for Actor sheet data and PF2e mechanics.
- Relay access is read-only by default. Item writes are restricted by ADR-0005: fixed POST /give for GM grants and confirmed Actor-to-Actor deals; fixed POST /remove only for confirmed GM deals after exact Relay contract verification. Relay is not modified.
- Never implement a generic Relay write proxy. Every Item mutation requires Backend authorization, durable audit, idempotency and read-back. Broad Relay entity:write is not a security boundary; Backend code is.
- Currency, XP, level, attributes, ownership, permissions and arbitrary Actor writes remain forbidden.
- Application-owned campaign state remains writable in the application DB; this does not grant Foundry write authority.

## FoundryMarches — задачи реализации

Исходные этапы 0–11 сохранены. Небольшие вертикальные задачи могут выполняться раньше полного этапа, но не закрывают его автоматически.

| Этап / поток | Задача | Состояние | Зависит от |
|---|---|---|---|
| 0. Спайк Relay | [TASK-002](TASK-002.md) | done | TASK-001 |
| 1. Основа | [TASK-003](TASK-003.md) | in_progress | TASK-001 |
| 2. Персонажи / Foundry | [TASK-004](TASK-004.md) | in_progress | TASK-002, TASK-003 |
| 3. Приключения | [TASK-005](TASK-005.md) | done | TASK-004 |
| 4. Награды и экономика | [TASK-006](TASK-006.md) | backlog | TASK-005 |
| 5. Wiki / Obsidian / Codex | [TASK-007](TASK-007.md) | backlog | TASK-006 |
| 6. Карты | [TASK-008](TASK-008.md) | backlog | TASK-007 |
| 7. Календарь и погода | [TASK-009](TASK-009.md) | backlog | TASK-008 |
| 8. Экспедиции | [TASK-010](TASK-010.md) | backlog | TASK-009 |
| 9. Фракции | [TASK-011](TASK-011.md) | backlog | TASK-010 |
| 10. Торговое предприятие | [TASK-012](TASK-012.md) | backlog | TASK-011 |
| 11. Расширенное | [TASK-013](TASK-013.md) | backlog | TASK-012 |
| Расширенное управление приключениями | [TASK-025](TASK-025-adventure-gm-panel.md) | ready | TASK-005 |
| v0.2.6 — предметы Foundry и награды | [TASK-026](TASK-026-v026-foundry-items-rewards.md) | in_progress | TASK-006, TASK-015, TASK-019, TASK-025 |
| Выдача предметов персонажам приключения | [TASK-027](TASK-027-item-give-to-character.md) | in_progress | TASK-015, TASK-019, TASK-025, TASK-026 |
| Переговорные сделки и версии предложений | [TASK-030](TASK-030-item-deal-negotiation.md) | in_progress | TASK-027 |
| Исполнение обмена Actor → Actor | [TASK-031](TASK-031-actor-item-deal-execution.md) | in_progress | TASK-019, TASK-030 |
| Сделки с Мастером и удаление Item | [TASK-032](TASK-032-gm-item-deals.md) | in_progress | TASK-019, TASK-030 |
| Административный журнал сделок | [TASK-033](TASK-033-item-deal-admin-audit.md) | in_progress | TASK-030, TASK-031, TASK-032 |
| UX сделок обмена предметами | [TASK-034](TASK-034-item-deals-ux.md) | done (с отложенной межпользовательской приёмкой) | TASK-030, TASK-031, TASK-032, TASK-033 |
| Upstream Relay 4.0.0 adaptation | [TASK-035](TASK-035-relay-v4-adaptation.md) | review | TASK-021, TASK-026 |
| Production stabilization | [TASK-014](TASK-014-production-stabilization.md) | in_progress | TASK-003 |
| Foundry Item search (read-only) | [TASK-015](TASK-015-foundry-item-search.md) | in_progress | TASK-002, TASK-004 |
| NPC Discord webhooks | [TASK-016](TASK-016-npc-discord-webhooks.md) | ready | TASK-003 |
| Character roleplay via Discord webhook | [TASK-036](TASK-036-character-roleplay.md) | review | TASK-021 |
| GitHub Actions Release | [TASK-017](TASK-017-release-automation.md) | in_progress | TASK-003 |
| Server validation / safe deployment | [TASK-018](TASK-018-production-deploy-gate.md) | backlog | TASK-014 |
| GM Item add/remove exception | [TASK-019](TASK-019-gm-item-management.md) | in_progress | TASK-004, TASK-015 |
| Bot → API idle HTTP connections | [TASK-020](TASK-020-idle-http-connections.md) | backlog | TASK-003 |
| Foundry Chat ↔ Discord (public text bridge) | [TASK-021](TASK-021-foundry-chat-discord.md) | in_progress | TASK-002, TASK-003 |
| Calendar database and GM clock foundation | [TASK-022](TASK-022-calendar-clock-persistence.md) | done | TASK-003 |
| Универсальный DB-driven движок календарей | [TASK-023](TASK-023-db-driven-calendar-engine.md) | done | TASK-022 |
| Интеграция кампаний, игровых миров и календаря | [TASK-024](TASK-024-campaign-world-calendar-integration.md) | done | TASK-022, TASK-023 |

[TASK-001](TASK-001.md) — закрытый bootstrap: контекст и доступные проверки, не реализация основы приложения.

## Status interpretation

- Stage 0 is `done` (TASK-002 complete); stages 1–2 remain `in_progress`. Production deployment is an operational milestone, not full stage acceptance.
- Этап 3 / TASK-005 принят владельцем после успешной DEV-приёмки базового lifecycle, очереди и Discord-интеграции. Дополнительные GM-инструменты состава/очереди вынесены в TASK-025. Этапы 4–11 основной roadmap остаются в backlog; нумерация PR #6 отличается от основной roadmap.
- New tasks 014–021 are focused workstreams and do not replace the full stage acceptance criteria.
