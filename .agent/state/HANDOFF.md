## Latest checkpoint — TASK-024 campaign, world and calendar integration (2026-12-02)

- Branch: feat/v0.3
- HEAD: 26fb4595a6d671b2405a721b43a0c02a7a4bf228.
- Database foundation: commit d8c92a3 adds migration 0012 with campaigns, many-to-many campaign_worlds, exactly one default world per committed campaign, application_state singleton and protected active-campaign changes. «Северное Королевство» is seeded as the first active campaign using the existing primary game world as default.
- API: commit e0106c6 adds campaign state/activate endpoints with RBAC and audit, and world_slug routing for calendar convert/state/clock-set. Clock-set holds application_state FOR SHARE while locking/updating game_clock so a campaign switch cannot race with a clock update.
- Discord: commit f89ba54 adds /campaign and /campaign-set; /calendar and /calendar-set accept optional world_slug and use the default world when omitted. Backend authorizes campaign activation with settings.manage; calendar clock updates still require calendar.manage, expected_current_day and reason.
- Verification: Project checks runs 46841742768 and 46841752839 succeeded on HEAD 26fb459. Go formatting/tests/vet, Compose build, docs, operations, campaign fixtures, migration re-run and PostgreSQL 15/16/18 all passed.
- PostgreSQL tests create multiple campaigns sharing a world and multiple worlds in one campaign inside rollback-only fixtures. The owner does not need to create another world or calendar manually.
- Current DEV acceptance remains only the existing North world. No second campaign/world has been manually provisioned. DEV and Production were not changed.
- TASK-024 remains in_progress: the remaining domain step is to add explicit campaign/world context to direct time-bearing records and preserve absolute game days and source relationships. Calendar events require a deliberate distinction between world-global and campaign-scoped events.

## Next action

Inspect all direct game-day-bearing tables and their parent relationships, then design migration 0013 to add campaign/world scope only where it is authoritative. Backfill existing rows to the seeded North campaign/world without recalculating absolute days. Keep child records deriving context from their owning expedition/event where that relationship is guaranteed. Add PostgreSQL fixtures for shared-world campaigns and mismatched campaign/world foreign keys. Do not ask the owner to create test worlds; all multi-world coverage belongs in CI. Do not deploy to DEV or Production without a separate explicit request.

---
