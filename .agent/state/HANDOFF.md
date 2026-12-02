## Latest checkpoint — TASK-024: migration 0013 (2026-12-02)

- Branch: feat/v0.3.
- Parent/base HEAD: 6493b000471e446abda00201871f753117628c07; this checkpoint is the commit containing this handoff and migration 0013.
- Added forward-only migration 0013. Direct time-bearing records receive campaign_id/world_id and a campaign_worlds membership FK; omitted scope defaults to the active campaign's default world for compatibility with existing insert paths.
- Faction reputation aggregates, faction relations and territory control are campaign/world isolated. Their generated history rows preserve scope. Expedition and enterprise child records inherit scope through their owner FK.
- Composite source FKs prevent adventures, expeditions, chronicles, political events, ledger transactions, rewards, calendar events and clock history from crossing campaign/world boundaries.
- Calendar events are world-owned; campaign_id NULL means world-global, otherwise the event is campaign-scoped. The world is derived from calendar_id.
- current_game_day() resolves the active campaign default world's clock. Stored absolute game-day values are not recalculated.
- Added rollback-only PostgreSQL fixtures, CI migration/re-run checks on PG15/16/18, Compose bootstrap mount, and docs/development/campaign-world-acceptance.md.
- Previous checkpoint CI on base HEAD 6493b000 succeeded (runs 46842470489 and 46842474427). CI for this migration commit is pending.
- No DEV or Production deployment was performed. TASK-024 remains in_progress until new CI is green and owner confirms DEV acceptance on the existing North world.

## Next action

Check Project checks for the current HEAD on PostgreSQL 15/16/18. Fix migration or fixture failures before handing off. After CI is green, provide docs/development/campaign-world-acceptance.md for owner-run DEV verification. Do not mark TASK-024 done before that verification and do not deploy without explicit approval.
