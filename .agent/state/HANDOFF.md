## Latest checkpoint — TASK-024: migration 0013 verified (2026-12-02)

- Branch: feat/v0.3.
- Feature commit: c2d7332cfc538266f4edeadf60ef692f0e774b6e.
- Project checks run 46845360442 completed successfully on this commit.
- PostgreSQL 15/16/18: baseline, migrations 0002–0013, campaign/time-scope fixtures, migration re-run and runtime privilege checks passed.
- Backend Go format/tests/vet, Compose build, docs and operations checks passed. Foundry persistence and sync PostgreSQL integration tests passed.
- Migration 0013 adds campaign/world scope to direct time-bearing records and mutable faction state, composite source FKs, default active campaign/world values for existing insert paths, and world-global/campaign-scoped calendar events. Absolute game-day values are not recalculated.
- Compose bootstrap and CI both include migration 0013. Manual procedure: docs/development/campaign-world-acceptance.md.
- DEV and Production were not changed. DEV acceptance is still pending; use only the existing North world and do not create extra worlds/campaigns.

## Next action

The owner should perform the North-only DEV acceptance described in docs/development/campaign-world-acceptance.md after separately authorizing the DEV update. Record the observed results in TASK-024. Keep the task in_progress until the owner confirms acceptance. Do not deploy to Production.
