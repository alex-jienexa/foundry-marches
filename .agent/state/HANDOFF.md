## Latest checkpoint — TASK-024: Discord campaign/calendar metadata management (2026-12-02)

- Branch: feat/v0.3; base HEAD c88a4c3a59993e598822b4fbd6ac0fc57fb0c39f.
- Owner confirmed DEV acceptance of the original /campaign, /calendar, /calendar-set flow on the existing North world; the calendar day changed as expected.
- New owner request: edit calendar metadata and create/edit campaign information directly in Discord.
- Prepared migration 0014: adds calendars.description and narrowly grants foundry_api INSERT/UPDATE columns for campaigns, campaign_worlds and calendar metadata. Calendar rule/version tables remain read-only.
- Added internal endpoints and Discord commands /campaign-create, /campaign-edit, /calendar-edit, using settings.manage/calendar.manage and audit_log.
- Campaign creation requires an existing game_world slug, assigns it as default, and does not change application_state. No game-world creation UI is introduced.
- Calendar edit affects metadata for the active calendar of a world; calendar ownership is world-level, so metadata is shared by campaigns using that world. It does not mutate calendar_versions, rules, game_clock or absolute dates.
- Migration 0014, SQL runtime-grant fixture, Go/API/bot changes and docs are prepared. Project checks and DEV acceptance of the new commands are pending.
- DEV and Production were not changed by the agent.

## Next action

Review the complete diff, ensure Go formatting/tests pass, then commit the coherent Discord management feature with migration 0014, Compose/CI, SQL fixture and acceptance guide. Check Project checks on PostgreSQL 15/16/18. After green CI, ask the owner to apply migration 0014 and verify the three new commands on DEV. Keep TASK-024 in_progress until that acceptance is confirmed. Do not deploy Production.
