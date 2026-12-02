## Latest checkpoint — TASK-005 Discord integration complete in code (2026-12-02)

- Branch: `feat/v0.3`; latest commit: `834565d1670701efa935d477718d4ac81c10b8b0`.
- Functional Discord integration commit: `c52e5645dda28b43027ecc9768af012a2e7659f9` — player/GM slash commands, private ephemeral replies, offer DMs and leased transactional outbox delivery.
- Formatting/test correction: `9be0995eac96c4609daf77dec9e8dcb10aa34707`.
- Additional player isolation regression: `834565d1670701efa935d477718d4ac81c10b8b0` verifies a different user cannot withdraw the signup.
- Privacy correction: `ad7ea7fa54b6d52405c94ba3e1c0bda4c8dac91c` hides GM-reserved signups from `/adventure-mine` until the adventure is published; SQL fixture verifies they become visible after publication and do not generate offer DMs.
- Commands: `/adventures`, `/adventure-apply`, `/adventure-mine`, `/adventure-withdraw`, `/adventure-offer`, `/adventure-create`, `/adventure-manage`, `/adventure-reserve`.
- Migration 0018 adds leased Discord outbox delivery with unique lease tokens, retry state and delivered timestamp. Offer expiry snapshots prevent stale offer events from generating duplicate notifications. Delivery is at-least-once; a rare duplicate DM is possible if Discord accepted a message but the bot failed before ACK.
- Player isolation fixture uses three separate synthetic users/Discord IDs and verifies character ownership, cross-user offer decision and withdrawal denial, queue promotion and recipient mapping. This specifically covers player operations without requiring a second real Discord account.
- Final Project checks run `46923474876` passed on latest commit `834565d`: backend, Compose, operations, documentation and PostgreSQL 15/16/18.
- Manual DEV acceptance scenario: `docs/testing/adventure-dev-acceptance.md`. It uses only North / Северное Королевство and includes GM, player, reservation visibility and DM delivery checks.
- No DEV or Production migrations have been applied; no deployment was performed. Manual DEV acceptance remains pending explicit owner approval to apply migrations 0016–0018.

## Latest checkpoint — TASK-005 parts A/B implementation started (2026-12-02)

- Branch: `feat/v0.3`; parent checkpoint `9b84b0b4f93ae1c152fad48f09f6a12ee77a677e`.
- Owner confirmed rules for pre-publication GM reservations, immutable signup level snapshots, master-controlled reschedule/cancellation, readiness cancellation and nullable/unknown schedule.
- Current change adds migration 0016, DB lifecycle guards/history, internal adventure management endpoints and PostgreSQL/Go tests. Discord commands, player signup/queue, offer expiry and outbox are not implemented yet.
- Project checks run `46904273877` (push, run 624) passed on `e01a3a1`: documentation, Go formatting/tests/vet, Compose, operations, PostgreSQL 15/16/18 baseline and incremental migrations including 0016 rerun, runtime grants, adventure lifecycle fixture, Foundry persistence/sync integration; isolated PostgreSQL 18 restore rehearsal passed.
- Manual DEV acceptance is pending. No DEV or Production migration has been applied; no deployment performed.

## Latest checkpoint — TASK-022/TASK-023 completed (2026-12-02)

- Branch: `feat/v0.3`.
- TASK-024 functional implementation: `9fe940831cf2f7fd79298419ddd9412ae9a74650`.
- TASK-022 and TASK-023: owner confirmed all described DEV acceptance checks passed on the existing North world; the original game-clock value was restored.
- Formatting correction: `aa14116b5bb6f262e6f73415cb5f19aee918113f`.
- Migration 0015 runtime-grant correction: `deeaf6910b4dbec9e50735108171e9019c01f6ba`.
- Project checks run `46856482055` completed successfully on `deeaf691`.
- Owner applied migrations 0014–0015 in DEV and confirmed that `/campaign-create`, `/campaign-edit`, and `/calendar-edit` work. The original `/campaign`, `/calendar`, and `/calendar-set` North-world flow had already been accepted.
- First `/campaign-create` attempt exposed missing runtime SELECT on `game_worlds`. Migration 0015 grants only `SELECT(id, slug)` to `foundry_api`; lookup no longer uses unnecessary `FOR SHARE`, avoiding broader UPDATE grants.
- TASK-024 is marked `done`; registry and `current.yaml` updated. No Production deployment or mutation was performed.
- TASK-022 is marked `done`: player read state, denied player clock mutation, GM forward/backward clock set, stale expected day → HTTP 409; original clock value restored. Automated migration, DB guard/history/race and PostgreSQL 15/16/18 checks were previously green (runs `46749688823` and `46749704192`).
- TASK-023 is marked `done`: North absolute/date roundtrips, neighboring dates, state/convert/clock consistency and GM/player/stale-write behavior accepted by owner. Automated North 200-day regression, no-fallback and alternative-calendar fixture passed Project checks run `46833899687` on PostgreSQL 15/16/18.

## Repository task audit

- TASK-001, TASK-002 and TASK-021: `done`.
- TASK-024: `done` after owner DEV acceptance and CI run 46856482055.
- TASK-003, TASK-004, TASK-014 and TASK-017: `in_progress`; each retains explicit incomplete acceptance criteria.
- TASK-022 and TASK-023: `done` after owner-confirmed DEV acceptance and existing CI evidence.
- TASK-015 and TASK-016: `ready`.
- TASK-005: `in_progress`; TASK-006–TASK-013 and TASK-018–TASK-020: `backlog`.
- Do not infer completion of a whole roadmap stage from a vertical feature. TASK-023 is a calendar engine slice, not completion of TASK-009.
- No repository-wide task status was bulk-changed: only TASK-024 had complete evidence and owner confirmation.

## Next actions

1. TASK-005: review migration 0017/API, run CI and finish Discord slash commands/outbox delivery; defer manual DEV acceptance until all TASK-005 parts are complete. Apply migrations only after explicit owner approval; do not deploy automatically.
2. TASK-004: finish the remaining DEV acceptance for character-connect restrictions and sync outage/recovery matrix; do not infer acceptance from unit/CI tests.
3. TASK-003/TASK-014: complete RBAC route/audit review, verify Production backup schedule, off-host copy, isolated restore from a real Production archive, and host health report. No destructive Production operations.
4. TASK-017/TASK-018: retain release/deployment gates; no automatic Production CD without backup/restore gate and explicit owner approval.
5. TASK-006 remain unimplemented roadmap stages; do not label v0.3 as a complete stage release on the basis of calendar/chat work.

## Operating rules

- Keep changes on `feat/v0.3`; use minimal commits, one coherent function per commit, Conventional Commits in Russian.
- Do not rewrite history or force-push.
- Do not deploy or alter Production without explicit approval.
- User-facing DEV tests use only North; additional worlds belong in PostgreSQL CI fixtures.
