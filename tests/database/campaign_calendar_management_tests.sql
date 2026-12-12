-- Runtime privilege and schema checks for migration 0014.
-- Run after migrations 0002–0014 on a disposable CI database.
\set ON_ERROR_STOP on
BEGIN;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema='public' AND table_name='calendars'
          AND column_name='description' AND is_nullable='NO'
    ) THEN
        RAISE EXCEPTION 'calendars.description must exist and be NOT NULL';
    END IF;

    IF NOT has_column_privilege('foundry_api','campaigns','slug','INSERT')
       OR NOT has_column_privilege('foundry_api','campaigns','name','INSERT')
       OR NOT has_column_privilege('foundry_api','campaigns','description','INSERT')
       OR NOT has_column_privilege('foundry_api','campaigns','created_by','INSERT') THEN
        RAISE EXCEPTION 'foundry_api is missing campaign creation column grants';
    END IF;
    IF has_column_privilege('foundry_api','campaigns','status','UPDATE')
       OR has_column_privilege('foundry_api','campaigns','slug','UPDATE') THEN
        RAISE EXCEPTION 'foundry_api must not be able to change campaign status or slug';
    END IF;
    IF NOT has_column_privilege('foundry_api','campaigns','name','UPDATE')
       OR NOT has_column_privilege('foundry_api','campaigns','description','UPDATE') THEN
        RAISE EXCEPTION 'foundry_api is missing campaign metadata update grants';
    END IF;
    IF NOT has_column_privilege('foundry_api','game_worlds','id','SELECT')
       OR NOT has_column_privilege('foundry_api','game_worlds','slug','SELECT') THEN
        RAISE EXCEPTION 'foundry_api is missing the minimal game-world lookup grants';
    END IF;
    IF has_column_privilege('foundry_api','game_worlds','id','UPDATE')
       OR has_column_privilege('foundry_api','game_worlds','slug','UPDATE') THEN
        RAISE EXCEPTION 'foundry_api must not modify game-world identity through campaign creation';
    END IF;
    IF NOT has_column_privilege('foundry_api','campaign_worlds','campaign_id','INSERT')
       OR NOT has_column_privilege('foundry_api','campaign_worlds','world_id','INSERT')
       OR NOT has_column_privilege('foundry_api','campaign_worlds','is_default','INSERT') THEN
        RAISE EXCEPTION 'foundry_api is missing campaign-world creation grants';
    END IF;
    IF has_table_privilege('foundry_api','campaign_worlds','UPDATE')
       OR has_table_privilege('foundry_api','campaign_worlds','DELETE') THEN
        RAISE EXCEPTION 'foundry_api must not edit or delete campaign-world membership through generic DML';
    END IF;
    IF NOT has_column_privilege('foundry_api','calendars','name','UPDATE')
       OR NOT has_column_privilege('foundry_api','calendars','year_name','UPDATE')
       OR NOT has_column_privilege('foundry_api','calendars','epoch_name','UPDATE')
       OR NOT has_column_privilege('foundry_api','calendars','description','UPDATE') THEN
        RAISE EXCEPTION 'foundry_api is missing calendar metadata update grants';
    END IF;
    IF has_column_privilege('foundry_api','calendars','world_id','UPDATE')
       OR has_column_privilege('foundry_api','calendars','is_active','UPDATE') THEN
        RAISE EXCEPTION 'foundry_api must not move or activate calendars through metadata editing';
    END IF;
    IF has_table_privilege('foundry_api','calendar_versions','UPDATE')
       OR has_table_privilege('foundry_api','calendar_months','UPDATE')
       OR has_table_privilege('foundry_api','calendar_weekdays','UPDATE')
       OR has_table_privilege('foundry_api','calendar_special_days','UPDATE') THEN
        RAISE EXCEPTION 'calendar rule tables must remain read-only for foundry_api';
    END IF;
END $$;

ROLLBACK;
