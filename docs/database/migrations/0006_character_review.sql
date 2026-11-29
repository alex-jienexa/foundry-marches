-- Persist the GM decision for a player-submitted Foundry Actor link.
-- Safe to apply repeatedly; existing linked actions remain unreviewed.

ALTER TABLE character_link_actions
    ADD COLUMN IF NOT EXISTS review_decision text,
    ADD COLUMN IF NOT EXISTS reviewed_at timestamptz,
    ADD COLUMN IF NOT EXISTS reviewed_by_user_id uuid REFERENCES users(id);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'character_link_actions_review_state_check'
          AND conrelid = 'character_link_actions'::regclass
    ) THEN
        ALTER TABLE character_link_actions
            ADD CONSTRAINT character_link_actions_review_state_check
            CHECK (
                (review_decision IS NULL AND reviewed_at IS NULL AND reviewed_by_user_id IS NULL)
                OR
                (review_decision IN ('approved', 'rejected')
                 AND reviewed_at IS NOT NULL
                 AND reviewed_by_user_id IS NOT NULL)
            );
    END IF;
END
$$;

COMMENT ON COLUMN character_link_actions.review_decision IS
    'Durable GM decision for the self-service character claim: approved or rejected.';
COMMENT ON COLUMN character_link_actions.reviewed_at IS
    'Timestamp of the GM decision; NULL until the action is reviewed.';
COMMENT ON COLUMN character_link_actions.reviewed_by_user_id IS
    'Application user who approved or rejected the self-service character claim.';

-- Approval metadata and NPC ownership metadata are application-managed.
GRANT UPDATE (approved_by, approved_at, former_owner_user_id, npc_wiki_page_id)
    ON characters TO foundry_api;

-- The runtime may only update the action lifecycle/review fields it owns.
REVOKE UPDATE ON TABLE character_link_actions FROM foundry_api;
GRANT UPDATE (state, undone_at, undone_by_user_id, review_decision, reviewed_at, reviewed_by_user_id)
    ON character_link_actions TO foundry_api;
