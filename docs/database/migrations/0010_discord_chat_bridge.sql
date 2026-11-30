-- Durable at-most-once reservation for messages forwarded from the single
-- configured Discord chat channel. Message bodies are deliberately not stored.
CREATE TABLE IF NOT EXISTS discord_chat_bridge_messages (
    discord_message_id text PRIMARY KEY,
    discord_user_id text NOT NULL,
    discord_channel_id text NOT NULL,
    status text NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'sent', 'unknown')),
    foundry_message_id text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (status <> 'sent' OR foundry_message_id IS NOT NULL)
);

CREATE INDEX IF NOT EXISTS discord_chat_bridge_messages_status_created_idx
    ON discord_chat_bridge_messages (status, created_at);

GRANT SELECT, INSERT, UPDATE ON discord_chat_bridge_messages TO foundry_api;

COMMENT ON TABLE discord_chat_bridge_messages IS
    'At-most-once delivery reservations for Discord-to-Foundry chat bridge; message bodies are never persisted.';
