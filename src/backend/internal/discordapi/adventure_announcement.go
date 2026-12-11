package discordapi

import (
	"net/http"
	"strings"
)

const AdventureAnnouncementPath = "/api/internal/discord/adventure/announcement"

type adventureAnnouncementRequest struct {
	identityRequest
	Action      string `json:"action"`
	AdventureID string `json:"adventure_id"`
	ChannelID   string `json:"announcement_channel_id"`
	MessageID   string `json:"announcement_message_id"`
}

func (h *Handler) registerAdventureAnnouncement(w http.ResponseWriter, r *http.Request) {
	var req adventureAnnouncementRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	req.Action = strings.ToLower(strings.TrimSpace(req.Action))
	req.AdventureID = strings.TrimSpace(req.AdventureID)
	req.ChannelID = strings.TrimSpace(req.ChannelID)
	req.MessageID = strings.TrimSpace(req.MessageID)
	userID, ok := h.authorize(w, r.Context(), req.identityRequest, "adventures.publish")
	if !ok {
		return
	}
	if req.Action != "register" || req.AdventureID == "" || req.GuildID == "" || req.ChannelID == "" || req.MessageID == "" {
		writeError(w, http.StatusBadRequest, "action=register и идентификаторы приключения и Discord-анонса обязательны")
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось начать регистрацию Discord-анонса")
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(r.Context(), `SELECT set_config('app.user_id',$1,true),set_config('app.reason',$2,true)`,
		userID, "Регистрация публичной Discord-карточки приключения"); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось установить контекст аудита")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `SELECT register_adventure_discord_announcement($1::uuid,$2,$3,$4)`,
		req.AdventureID, req.GuildID, req.ChannelID, req.MessageID); err != nil {
		writeError(w, http.StatusConflict, "не удалось зарегистрировать анонс: проверь активную кампанию и открытую регистрацию")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить Discord-анонс")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "registered", "adventure_id": req.AdventureID, "channel_id": req.ChannelID, "message_id": req.MessageID})
}
