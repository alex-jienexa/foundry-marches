---
id: TASK-004
title: 2. Персонажи и read-only интеграция Foundry
status: in_progress
priority: high
assignee: unassigned
created_at: '2026-11-17'
updated_at: '2026-11-29'
estimate: null
parent: null
depends_on:
- TASK-002
- TASK-003
requirement_ids:
- FM-REQ-003
- FM-REQ-014
files_owned:
- src/backend/
- tests/
- docs/architecture/foundry.md
labels:
- stage-2
- characters
- foundry
- read-only
---

# 2. Персонажи и read-only интеграция Foundry

## Objective

Завершить жизненный цикл персонажа в приложении и надёжную синхронизацию Actor snapshots, не превращая приложение в альтернативный редактор листа PF2e.

## Binding architecture

[ADR-0003](../decisions/ADR-0003-foundry-authority-and-read-only-relay.md) is mandatory. Foundry owns Actor sheet data and PF2e mechanics. The application may read/snapshot and calculate presentation from the snapshot, but must not write XP, level, coins, attributes, abilities, HP, AC, skills, class, ancestry, background, ownership or arbitrary Actor fields. GM Item add/remove is handled only by TASK-019.

## Scope

- FoundryGateway read interface and Relay read-only adapter.
- Lossless Actor snapshots, PF2e decoding/calculation and periodic/event-driven sync.
- Explicit Actor linking with authorization and confirmation.
- Character approval/rejection, owner confirmation and active-slot limits in application DB.
- NPC lifecycle as application-side status/association; do not mutate Foundry Actor permissions or data.
- Durable sync jobs, retry/recovery, idempotent snapshot reconciliation and operational visibility.
- Detect and record external Foundry changes in application history where relevant.

## Excluded

- XP/level progression writes or application-managed level-up.
- Currency/coin updates in Foundry.
- Actor owner/permission changes in Foundry.
- Generic Actor update, create, delete or arbitrary flags.
- Item add/remove operations (separate TASK-019).

## Acceptance criteria

- [x] Read-only Relay GET adapter and Actor snapshot persistence exist.
- [x] World sync and explicit Actor linking through Discord flow exist.
- [x] Snapshot preservation tests cover unknown fields, nulls, empty objects and real Actor.items.
- [ ] Character approval/rejection and owner confirmation are implemented with audit and authorization.
- [x] Character slot limits are enforced transactionally (PostgreSQL advisory lock/trigger; concurrency checks in schema_race_tests.sh).
- [ ] NPC lifecycle is represented without writing to Foundry.
- [x] Background sync has bounded Relay retries, interrupted-run recovery, idempotent snapshot persistence and observable run states/history (`foundry_sync_runs`); no generic integration_jobs worker is enabled.
- [ ] A controlled manual Foundry Actor edit is confirmed visible in the application after sync; the application never writes Actor data back.
- [x] Periodic read-only world sync is active in Production (18 Actors, every 5 minutes).
- [ ] Forbidden Foundry writes (XP/level/coins/attributes/ownership/arbitrary Actor fields) are absent and covered by tests.
- [ ] Full stage verification is documented; the existence of deployed Production alone does not close this task.

## Verification

Unit and PostgreSQL integration tests for mapping, sync, linking, ownership, slot limits and job lifecycle. Relay integration tests must use read-only credentials. Inspect the full application for any generic write route or Relay write scope.

## Progress log

- 2026-11-18 — Actor snapshot persistence, Relay GET adapter, sync and explicit Discord linking implemented in slices.
- 2026-11-25 — Re-scoped to strict Foundry read-only integration. XP/level write requirements removed. Approval, ownership confirmation, slot limits, NPC lifecycle and robust job/retry remain open.


- 2026-11-29 — Production sync обнаруживает 18 Actors и запускается каждые 5 минут. Actor/Item read path остаётся read-only. Реализованы decoder/persistence и явная привязка Actor через Discord flow. Полный character approval/rejection, owner confirmation, slot limits, NPC lifecycle и durable job retry/recovery остаются открытыми; поэтому TASK-004 не закрыта.

- 2026-11-29 — Добавлен GM review flow для self-connect: игрокская привязка создаёт `pending_approval`, GM с `characters.approve` одобряет (`active`) или отклоняет (сохранённый `draft`, слот освобождается). Решение выполняется транзакционно, проверяет неизменность ownership/Actor link, пишет status history и append-only audit; повторное одинаковое решение идемпотентно. Уведомление в мастер-канале содержит кнопки одобрения/отклонения/отмены. Unit coverage пока ограничена проверкой декодирования запроса; полный PostgreSQL/Discord integration test и CI run ещё нужны. Добавлена migration 0006 с сохранением решения мастера и минимальными UPDATE grants для lifecycle/review полей; CI migration/idempotency checks обновлены, но ещё не запускались. В ветке `feat/v0.3` также добавлены `/character-npc` и `/character-restore`: перевод в NPC/возврат игроку, optional Wiki page, ownership transfer history, GM authorization и слот/экспедиционные guards через PostgreSQL. Migration 0007 сохраняет former owner при возврате NPC. Эти сценарии требуют CI/DB/Discord dev verification; sync runner recovery/retry criteria now covered by existing runner/history and Relay retry tests; end-to-end outage/partial-failure acceptance still needs dev verification.
