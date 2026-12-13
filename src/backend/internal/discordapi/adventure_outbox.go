package discordapi

import (
	"database/sql"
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
	EventID               int64   `json:"event_id"`
	LeaseToken            string  `json:"lease_token"`
	EventKind             string  `json:"event_kind"`
	DiscordUserID         *string `json:"discord_user_id,omitempty"`
	AdventureID           string  `json:"adventure_id"`
	AdventureTitle        string  `json:"adventure_title"`
	Description           string  `json:"description"`
	Hook                  string  `json:"hook"`
	MeetingPlace          string  `json:"meeting_place"`
	AdventureStatus       string  `json:"adventure_status"`
	StartsAt              *string `json:"starts_at,omitempty"`
	DurationMin           *int    `json:"duration_min,omitempty"`
	MinLevel              int     `json:"min_level"`
	MaxLevel              int     `json:"max_level"`
	Seats                 int     `json:"seats"`
	Occupied              int     `json:"occupied"`
	SignupID              *string `json:"signup_id,omitempty"`
	CharacterName         *string `json:"character_name,omitempty"`
	OfferExpiresAt        *string `json:"offer_expires_at,omitempty"`
	NotificationReason    *string `json:"notification_reason,omitempty"`
	AnnouncementGuildID   *string `json:"announcement_guild_id,omitempty"`
	AnnouncementChannelID *string `json:"announcement_channel_id,omitempty"`
	AnnouncementMessageID *string `json:"announcement_message_id,omitempty"`
}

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
SELECT event_id, lease_token::text, event_kind, discord_user_id, adventure_id::text, adventure_title,
 COALESCE(description,''), COALESCE(hook,''), COALESCE(meeting_place,''), adventure_status,
 starts_at::text, duration_min, min_level, max_level, seats, occupied, signup_id::text,
 character_name, offer_expires_at::text, notification_reason, announcement_guild_id,
 announcement_channel_id, announcement_message_id
FROM claim_adventure_discord_notifications_v2($1)`, req.Limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить Discord-уведомления о приключениях")
		return
	}
	defer rows.Close()
	items := make([]adventureDiscordNotification, 0)
	for rows.Next() {
		var item adventureDiscordNotification
		var discordUserID, startsAt, signupID, characterName, expires, reason, guildID, channelID, messageID sql.NullString
		var duration sql.NullInt64
		if err := rows.Scan(&item.EventID, &item.LeaseToken, &item.EventKind, &discordUserID, &item.AdventureID, &item.AdventureTitle,
			&item.Description, &item.Hook, &item.MeetingPlace, &item.AdventureStatus, &startsAt, &duration, &item.MinLevel, &item.MaxLevel,
			&item.Seats, &item.Occupied, &signupID, &characterName, &expires, &reason, &guildID, &channelID, &messageID); err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось прочитать Discord-уведомления")
			return
		}
		if discordUserID.Valid {
			item.DiscordUserID = &discordUserID.String
		}
		if startsAt.Valid {
			item.StartsAt = &startsAt.String
		}
		if duration.Valid {
			v := int(duration.Int64)
			item.DurationMin = &v
		}
		if signupID.Valid {
			item.SignupID = &signupID.String
		}
		if characterName.Valid {
			item.CharacterName = &characterName.String
		}
		if expires.Valid {
			item.OfferExpiresAt = &expires.String
		}
		if reason.Valid {
			item.NotificationReason = &reason.String
		}
		if guildID.Valid {
			item.AnnouncementGuildID = &guildID.String
		}
		if channelID.Valid {
			item.AnnouncementChannelID = &channelID.String
		}
		if messageID.Valid {
			item.AnnouncementMessageID = &messageID.String
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось прочитать Discord-уведомления")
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
	if err := h.db.QueryRowContext(r.Context(), `SELECT complete_adventure_discord_notification($1,$2::uuid,$3,NULLIF($4,''))`,
		req.EventID, req.LeaseToken, req.Delivered, req.Error).Scan(&updated); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить результат доставки уведомления")
		return
	}
	if !updated {
		writeError(w, http.StatusConflict, "уведомление уже обработано или срок аренды доставки истёк")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "acknowledged", "delivered": req.Delivered})
}
