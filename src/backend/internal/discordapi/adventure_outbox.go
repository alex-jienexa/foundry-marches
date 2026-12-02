package discordapi

import (
	"net/http"
	"strings"
)

const (
	AdventureOutboxClaimPath = "/api/internal/discord/adventure/outbox/claim"
	AdventureOutboxAckPath   = "/api/internal/discord/adventure/outbox/ack"
)

type adventureOutboxClaimRequest struct {
	Limit int `json:"limit"`
}
type adventureOutboxAckRequest struct {
	EventID    int64  `json:"event_id"`
	LeaseToken string `json:"lease_token"`
	Delivered  bool   `json:"delivered"`
	Error      string `json:"error,omitempty"`
}
type adventureDiscordNotification struct {
	EventID        int64  `json:"event_id"`
	LeaseToken     string `json:"lease_token"`
	DiscordUserID  string `json:"discord_user_id"`
	AdventureID    string `json:"adventure_id"`
	AdventureTitle string `json:"adventure_title"`
	SignupID       string `json:"signup_id"`
	CharacterName  string `json:"character_name"`
	OfferExpiresAt string `json:"offer_expires_at"`
}

// These endpoints are protected by the Discord service-token middleware at the API boundary.
// The outbox payload and registered account mapping are the only source of the recipient.
func (h *Handler) claimAdventureDiscordNotifications(w http.ResponseWriter, r *http.Request) {
	var req adventureOutboxClaimRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	if req.Limit <= 0 {
		req.Limit = 25
	}
	if req.Limit > 100 {
		req.Limit = 100
	}
	rows, err := h.db.QueryContext(r.Context(), `
SELECT event_id, lease_token::text, discord_user_id, adventure_id::text, adventure_title,
       signup_id::text, character_name, offer_expires_at::text
FROM claim_adventure_discord_notifications($1)
`, req.Limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить уведомления о предложениях приключений")
		return
	}
	defer rows.Close()
	items := make([]adventureDiscordNotification, 0)
	for rows.Next() {
		var item adventureDiscordNotification
		if err := rows.Scan(&item.EventID, &item.LeaseToken, &item.DiscordUserID, &item.AdventureID,
			&item.AdventureTitle, &item.SignupID, &item.CharacterName, &item.OfferExpiresAt); err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось прочитать уведомления о предложениях")
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось прочитать уведомления о предложениях")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"notifications": items})
}

func (h *Handler) acknowledgeAdventureDiscordNotification(w http.ResponseWriter, r *http.Request) {
	var req adventureOutboxAckRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	req.LeaseToken = strings.TrimSpace(req.LeaseToken)
	req.Error = strings.TrimSpace(req.Error)
	if req.EventID <= 0 || req.LeaseToken == "" || (!req.Delivered && req.Error == "") || len([]rune(req.Error)) > 1000 {
		writeError(w, http.StatusBadRequest, "event_id, lease_token и корректный результат доставки обязательны")
		return
	}
	var updated bool
	if err := h.db.QueryRowContext(r.Context(), `
SELECT complete_adventure_discord_notification($1, $2::uuid, $3, NULLIF($4, ''))
`, req.EventID, req.LeaseToken, req.Delivered, req.Error).Scan(&updated); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить результат доставки уведомления")
		return
	}
	if !updated {
		writeError(w, http.StatusConflict, "уведомление уже обработано или срок аренды доставки истёк")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "acknowledged", "delivered": req.Delivered})
}
