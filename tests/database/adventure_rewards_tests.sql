-- PostgreSQL checks for the durable adventure Item reward ledger.
BEGIN;

DO $$
DECLARE
  gm uuid := '27000000-0000-4000-8000-000000000001';
  target uuid := '27000000-0000-4000-8000-000000000002';
  campaign uuid;
  world uuid;
  adventure uuid;
  operation uuid := '27000000-0000-4000-8000-000000000099';
  transfer_operation uuid := '27000000-0000-4000-8000-000000000098';
  inserted integer;
BEGIN
  IF NOT has_table_privilege('foundry_api','adventure_reward_operations','SELECT')
     OR NOT has_table_privilege('foundry_api','adventure_reward_operations','INSERT')
     OR NOT has_table_privilege('foundry_api','adventure_reward_operations','UPDATE')
     OR has_table_privilege('foundry_api','adventure_reward_operations','DELETE') THEN
    RAISE EXCEPTION 'foundry_api reward-ledger privileges are not least-privilege';
  END IF;

  INSERT INTO users(id,display_name) VALUES (gm,'Reward ledger GM')
    ON CONFLICT (id) DO NOTHING;
  INSERT INTO users(id,display_name) VALUES (target,'Reward ledger target')
    ON CONFLICT (id) DO NOTHING;
  PERFORM set_config('app.user_id',gm::text,true);
  PERFORM set_config('app.reason','Тест журнала наград',true);

  INSERT INTO characters(id,owner_user_id,name,status,level)
    VALUES ('27000000-0000-4000-8000-000000000012',target,'Reward ledger character','draft',1)
    ON CONFLICT (id) DO NOTHING;
  SELECT active_campaign_id INTO campaign FROM application_state WHERE singleton_id=1;
  SELECT world_id INTO world FROM campaign_worlds WHERE campaign_id=campaign AND is_default;
  IF campaign IS NULL OR world IS NULL THEN RAISE EXCEPTION 'active campaign fixture missing'; END IF;

  INSERT INTO adventures(title,creator_user_id,gm_user_id,campaign_id,world_id,min_level,max_level,seats)
    VALUES('Reward ledger fixture',gm,gm,campaign,world,1,5,1) RETURNING id INTO adventure;

  INSERT INTO adventure_reward_operations(operation_id,adventure_id,target_character_id,target_actor_uuid,
    item_uuid,item_name,quantity,initiated_by,status)
  VALUES(operation,adventure,'27000000-0000-4000-8000-000000000012','Actor.reward-target',
    'Compendium.pf2e.equipment-srd.Item.reward-item','Reward test item',1,gm,'processing');
  GET DIAGNOSTICS inserted = ROW_COUNT;
  IF inserted <> 1 THEN RAISE EXCEPTION 'first operation insert failed'; END IF;

  INSERT INTO adventure_reward_operations(operation_id,adventure_id,target_character_id,target_actor_uuid,
    item_uuid,item_name,quantity,initiated_by,status)
  VALUES(operation,adventure,'27000000-0000-4000-8000-000000000012','Actor.reward-target',
    'Compendium.pf2e.equipment-srd.Item.reward-item','Reward test item',1,gm,'processing')
  ON CONFLICT (operation_id) DO NOTHING;
  GET DIAGNOSTICS inserted = ROW_COUNT;
  IF inserted <> 0 THEN RAISE EXCEPTION 'idempotency key allowed a duplicate operation'; END IF;

  UPDATE adventure_reward_operations SET status='needs_review',error_message='ambiguous result'
    WHERE operation_id=operation;
  IF NOT EXISTS (SELECT 1 FROM adventure_reward_operations WHERE operation_id=operation AND status='needs_review') THEN
    RAISE EXCEPTION 'operation review state was not persisted';
  END IF;

  INSERT INTO adventure_reward_operations(operation_id,adventure_id,target_character_id,target_actor_uuid,
    item_uuid,item_name,quantity,initiated_by,status)
  VALUES(transfer_operation,NULL,'27000000-0000-4000-8000-000000000012','Actor.reward-target',
    'Compendium.pf2e.equipment-srd.Item.reward-item','Ordinary transfer test item',1,gm,'processing');
  IF NOT EXISTS (
    SELECT 1 FROM adventure_reward_operations
    WHERE operation_id=transfer_operation AND adventure_id IS NULL AND status='processing'
  ) THEN
    RAISE EXCEPTION 'ordinary transfer without adventure was not persisted';
  END IF;
END $$;

ROLLBACK;
