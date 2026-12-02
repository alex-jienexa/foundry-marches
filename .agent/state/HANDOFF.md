## Latest checkpoint — TASK-024: Discord campaign/calendar metadata management (2026-12-02)

- Branch: feat/v0.3.
- Feature commit: 9fe940831cf2f7fd79298419ddd9412ae9a74650.
- Formatting correction: aa14116b5bb6f262e6f73415cb5f19aee918113f.
- Current HEAD / last verified commit: aa14116b5bb6f262e6f73415cb5f19aee918113f.
- Project checks passed: push run 46851271512 and PR run 46851287260.
- CI evidence on aa14116: Go format/tests/vet; Compose build; docs and operations; PostgreSQL 15/16/18 with baseline, migrations 0002–0014, migration rerun, campaign/calendar management runtime-grant fixture and existing persistence/sync integration tests.
- Owner confirmed DEV acceptance of original /campaign, /calendar, /calendar-set flow on the existing North world; the calendar day changed as expected.
- Added migration 0014: calendars.description plus narrowly scoped foundry_api INSERT/UPDATE grants for campaigns, campaign_worlds and calendar metadata. Calendar rule/version tables remain read-only.
- Added /campaign-create, /campaign-edit, /calendar-edit and corresponding internal API handlers. Campaign changes require settings.manage; calendar metadata changes require calendar.manage; operations are audited.
- Campaign creation requires an existing game_world slug, assigns it as default, and does not change application_state. No game-world creation UI is introduced.
- Calendar edit affects metadata for the active calendar of a world; calendar ownership is world-level, so metadata is shared by campaigns using that world. It does not mutate calendar_versions, rules, game_clock or absolute dates.
- Manual acceptance guide: docs/development/campaign-world-acceptance.md.
- DEV and Production were not changed by the agent. TASK-024 remains in_progress until new commands are accepted on DEV.

## Next action

The owner applies migration 0014 to DEV after a backup and verifies /campaign-create, /campaign-edit and /calendar-edit using the North-only procedure in docs/development/campaign-world-acceptance.md. Record the observed results in TASK-024. After explicit owner confirmation, close TASK-024. Do not deploy Production.
