package discordapi

import (
	"context"
	"database/sql"
	"errors"
	"html"
	"net/http"
	"strings"
	"time"
	"unicode"
)

const ChatMessagePath = "/api/internal/discord/chat/message"

type PublicChatSender interface {
	SendPublicMessage(context.Context, string) (string, error)
}

type discordChatMessageRequest struct {
	GuildID       string `json:"guild_id"`
	ChannelID     string `json:"channel_id"`
	DiscordUserID string `json:"discord_user_id"`
	Username      string `json:"username"`
	MessageID     string `json:"message_id"`
	Content       string `json:"content"`
}

// SetChatBridge enables the one-channel Discord → Foundry bridge. The sender
// must use a Relay key scoped to chat:write and this single Foundry client.
func (h *Handler) SetChatBridge(channelID string, sender PublicChatSender) {
	h.chatChannelID = strings.TrimSpace(channelID)
	h.chatSender = sender
}

func (h *Handler) forwardDiscordChatMessage(w http.ResponseWriter, r *http.Request) {
	var req discordChatMessageRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	if h.chatSender == nil || h.chatChannelID == "" {
		writeError(w, http.StatusServiceUnavailable, "Discord chat bridge is not configured")
		return
	}
	if req.GuildID != h.guildID || req.ChannelID != h.chatChannelID {
		writeError(w, http.StatusForbidden, "Discord chat bridge accepts messages only from the configured server and channel")
		return
	}
	if !isDiscordSnowflake(req.DiscordUserID) || !isDiscordSnowflake(req.MessageID) {
		writeError(w, http.StatusBadRequest, "valid Discord user and message IDs are required")
		return
	}
	content, err := formatDiscordChatMessage(req.Username, req.Content)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Reserve the Discord message ID before calling Relay. POST /chat has no
	// idempotency key, so ambiguous outcomes must never be retried automatically.
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not reserve Discord chat message")
		return
	}
	defer func() { _ = tx.Rollback() }()
	result, err := tx.ExecContext(r.Context(), `
INSERT INTO discord_chat_bridge_messages (
    discord_message_id, discord_user_id, discord_channel_id, status
) VALUES ($1, $2, $3, 'pending')
ON CONFLICT (discord_message_id) DO NOTHING
`, req.MessageID, req.DiscordUserID, req.ChannelID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not reserve Discord chat message")
		return
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not inspect Discord chat reservation")
		return
	}
	if inserted == 0 {
		var status, foundryMessageID string
		err := tx.QueryRowContext(r.Context(), `
SELECT status, COALESCE(foundry_message_id, '')
FROM discord_chat_bridge_messages
WHERE discord_message_id = $1
`, req.MessageID).Scan(&status, &foundryMessageID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not inspect previous Discord chat delivery")
			return
		}
		if err := tx.Commit(); err != nil {
			writeError(w, http.StatusInternalServerError, "could not finish duplicate chat check")
			return
		}
		if status == "sent" {
			writeJSON(w, http.StatusOK, map[string]any{"status": "duplicate", "foundry_message_id": foundryMessageID})
			return
		}
		writeError(w, http.StatusConflict, "this Discord message was already reserved; delivery outcome is not safe to retry")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "could not commit Discord chat reservation")
		return
	}

	sendCtx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	foundryMessageID, err := h.chatSender.SendPublicMessage(sendCtx, content)
	if err != nil {
		_, updateErr := h.db.ExecContext(context.Background(), `
UPDATE discord_chat_bridge_messages
SET status = 'unknown', updated_at = now()
WHERE discord_message_id = $1 AND status = 'pending'
`, req.MessageID)
		if updateErr != nil {
			// The pending reservation still blocks a duplicate, which is the safe outcome.
			writeError(w, http.StatusBadGateway, "Foundry delivery failed and its outcome could not be recorded")
			return
		}
		writeError(w, http.StatusBadGateway, "Foundry delivery failed or its outcome is unknown; do not resend this Discord message automatically")
		return
	}
	if _, err := h.db.ExecContext(r.Context(), `
UPDATE discord_chat_bridge_messages
SET status = 'sent', foundry_message_id = $2, updated_at = now()
WHERE discord_message_id = $1 AND status = 'pending'
`, req.MessageID, foundryMessageID); err != nil {
		// Foundry has accepted the message. Keep the reservation as-is rather than
		// inviting a duplicate retry; operators can reconcile this rare state.
		writeError(w, http.StatusBadGateway, "Foundry accepted the message but delivery state could not be recorded")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "sent", "foundry_message_id": foundryMessageID})
}

func formatDiscordChatMessage(username, content string) (string, error) {
	username = strings.TrimSpace(username)
	content = strings.TrimSpace(content)
	if username == "" || len([]rune(username)) > 80 {
		return "", errors.New("Discord display name must contain 1..80 characters")
	}
	runes := []rune(content)
	if len(runes) == 0 || len(runes) > 2000 {
		return "", errors.New("Discord message must contain 1..2000 characters")
	}
	for _, r := range runes {
		if r == 0 || (unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t') {
			return "", errors.New("Discord message contains unsupported control characters")
		}
	}
	safeName := html.EscapeString(strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == '\t' {
			return ' '
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, username))
	safeContent := html.EscapeString(strings.ReplaceAll(strings.ReplaceAll(content, "\r\n", "\n"), "\r", "\n"))
	safeContent = strings.ReplaceAll(safeContent, "\n", "<br>")
	return "<strong>[" + safeName + "]</strong>: " + safeContent, nil
}

func isDiscordSnowflake(value string) bool {
	if len(value) < 17 || len(value) > 20 {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// Keep database/sql referenced in this file's contract tests without exposing
// the concrete driver to the Discord API package.
var _ = sql.ErrNoRows
