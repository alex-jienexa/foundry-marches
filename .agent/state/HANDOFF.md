## Latest checkpoint — TASK-005 adventure Discord UX complete in code (2026-12-09)

- Branch: `feat/v0.3`; latest feature commit: `b0929917ad64457f467cc9654d178b5aabd54bd8`; state checkpoint updated after its successful CI run.
- Feature commit: `a33718cd39dc2d8dad4a05a23e40068940396d8f` — state-aware GM cards, valid lifecycle buttons, localized next-step guidance, detailed API transition errors, draft editing and public Embed announcements with private character selection.
- Build/test correction: `b1838d12e3604e4fe9b181042250a91e9bf8c2df`; command registration regression coverage: `b0929917ad64457f467cc9654d178b5aabd54bd8`.
- GM card is shown after adventure create/manage/edit. It explains the current state and next allowed step; buttons are restricted to valid transitions. Actions requiring a reason or schedule fields remain in `/adventure-manage`; draft fields can be changed with `/adventure-edit`.
- `/adventure-announce` publishes an Embed to the channel where invoked. While registration is open, the GM card also offers an announce button. Players click **Записаться**, receive a private selector of their own active characters, and submit through the existing ownership/level/registration checks.
- API action `details` is protected by `adventures.publish` and scoped to the active campaign. Transition errors include current status and allowed actions.
- Project checks run `48255313348` passed on latest commit: backend formatting/tests/vet, Compose image build, operations, documentation, PostgreSQL 15/16/18 and isolated PostgreSQL 18 restore rehearsal.
- Manual DEV acceptance remains pending. Migrations 0016–0018 have not been applied to DEV or Production; no deployment was performed. Use `docs/testing/adventure-dev-acceptance.md` after explicit approval to apply them.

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

1. TASK-005: code and CI are complete through adventure management UX and player signup announcement. After explicit owner approval, back up DEV, apply migrations 0016–0018 and run docs/testing/adventure-dev-acceptance.md. Do not apply to Production or deploy automatically.
2. TASK-004: finish the remaining DEV acceptance for character-connect restrictions and sync outage/recovery matrix; do not infer acceptance from unit/CI tests.
3. TASK-003/TASK-014: complete RBAC route/audit review, verify Production backup schedule, off-host copy, isolated restore from a real Production archive, and host health report. No destructive Production operations.
4. TASK-017/TASK-018: retain release/deployment gates; no automatic Production CD without backup/restore gate and explicit owner approval.
5. TASK-006 remain unimplemented roadmap stages; do not label v0.3 as a complete stage release on the basis of calendar/chat work.

## Operating rules

- Keep changes on `feat/v0.3`; use minimal commits, one coherent function per commit, Conventional Commits in Russian.
- Do not rewrite history or force-push.
- Do not deploy or alter Production without explicit approval.
- User-facing DEV tests use only North; additional worlds belong in PostgreSQL CI fixtures.
