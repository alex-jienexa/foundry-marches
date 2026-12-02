## Latest checkpoint — TASK-024 completed; calendar acceptance next (2026-12-02)

- Branch: `feat/v0.3`.
- TASK-024 functional implementation: `9fe940831cf2f7fd79298419ddd9412ae9a74650`.
- Formatting correction: `aa14116b5bb6f262e6f73415cb5f19aee918113f`.
- Migration 0015 runtime-grant correction: `deeaf6910b4dbec9e50735108171e9019c01f6ba`.
- Project checks run `46856482055` completed successfully on `deeaf691`.
- Owner applied migrations 0014–0015 in DEV and confirmed that `/campaign-create`, `/campaign-edit`, and `/calendar-edit` work. The original `/campaign`, `/calendar`, and `/calendar-set` North-world flow had already been accepted.
- First `/campaign-create` attempt exposed missing runtime SELECT on `game_worlds`. Migration 0015 grants only `SELECT(id, slug)` to `foundry_api`; lookup no longer uses unnecessary `FOR SHARE`, avoiding broader UPDATE grants.
- TASK-024 is marked `done`; registry and `current.yaml` updated. No Production deployment or mutation was performed.

## Repository task audit

- TASK-001, TASK-002 and TASK-021: `done`.
- TASK-024: `done` after owner DEV acceptance and CI run 46856482055.
- TASK-003, TASK-004, TASK-014, TASK-017, TASK-022 and TASK-023: `in_progress`; each retains explicit incomplete acceptance criteria.
- TASK-015 and TASK-016: `ready`.
- TASK-005–TASK-013, TASK-018–TASK-020: `backlog`.
- Do not infer completion of a whole roadmap stage from a vertical feature. TASK-023 is a calendar engine slice, not completion of TASK-009.
- No repository-wide task status was bulk-changed: only TASK-024 had complete evidence and owner confirmation.

## Next actions

1. TASK-022/TASK-023: finish North-world DEV acceptance for player read state, denied player clock mutation, GM clock set, stale expected day returning HTTP 409, and DB-driven date roundtrips. Use only the existing North world.
2. TASK-004: finish the remaining DEV acceptance for character-connect restrictions and sync outage/recovery matrix; do not infer acceptance from unit/CI tests.
3. TASK-003/TASK-014: complete RBAC route/audit review, verify Production backup schedule, off-host copy, isolated restore from a real Production archive, and host health report. No destructive Production operations.
4. TASK-017/TASK-018: retain release/deployment gates; no automatic Production CD without backup/restore gate and explicit owner approval.
5. TASK-005 and TASK-006 remain unimplemented roadmap stages; do not label v0.3 as a complete stage release on the basis of calendar/chat work.

## Operating rules

- Keep changes on `feat/v0.3`; use minimal commits, one coherent function per commit, Conventional Commits in Russian.
- Do not rewrite history or force-push.
- Do not deploy or alter Production without explicit approval.
- User-facing DEV tests use only North; additional worlds belong in PostgreSQL CI fixtures.
