package discordapi

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
)

const AdventurePanelPath = "/api/internal/discord/adventure/panel"

type adventurePanelRequest struct {
	identityRequest
	Action      string `json:"action"`
	AdventureID string `json:"adventure_id"`
	SignupID    string `json:"signup_id,omitempty"`
	Position    int    `json:"position,omitempty"`
	Delta       int    `json:"delta,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

type adventurePanelSignup struct {
	SignupID       string  `json:"signup_id"`
	CharacterID    string  `json:"character_id"`
	CharacterName  string  `json:"character_name"`
	DiscordUserID  string  `json:"discord_user_id,omitempty"`
	State          string  `json:"state"`
	LevelAtSignup  int     `json:"level_at_signup"`
	QueuedAt       string  `json:"queued_at"`
	OfferExpiresAt *string `json:"offer_expires_at,omitempty"`
	ManualOrder    *int    `json:"manual_order,omitempty"`
	QueuePosition  *int    `json:"queue_position,omitempty"`
	GMReserved     bool    `json:"is_gm_reserved"`
}

type adventurePanelView struct {
	ID                    string                 `json:"id"`
	Title                 string                 `json:"title"`
	Status                string                 `json:"status"`
	MinLevel              int                    `json:"min_level"`
	MaxLevel              int                    `json:"max_level"`
	Seats                 int                    `json:"seats"`
	Occupied              int                    `json:"occupied"`
	Queued                int                    `json:"queued"`
	AnnouncementGuildID   string                 `json:"announcement_guild_id"`
	AnnouncementChannelID string                 `json:"announcement_channel_id"`
	AnnouncementMessageID string                 `json:"announcement_message_id"`
	Signups               []adventurePanelSignup `json:"signups"`
	Events                []adventurePanelEvent  `json:"events"`
}

type adventurePanelEvent struct {
	Kind       string `json:"kind"`
	FromStatus string `json:"from_status"`
	ToStatus   string `json:"to_status"`
	Reason     string `json:"reason"`
	CreatedAt  string `json:"created_at"`
}

func (h *Handler) adventurePanel(w http.ResponseWriter, r *http.Request) {
	var req adventurePanelRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	req.Action = strings.ToLower(strings.TrimSpace(req.Action))
	req.AdventureID = strings.TrimSpace(req.AdventureID)
	req.SignupID = strings.TrimSpace(req.SignupID)
	req.Reason = strings.TrimSpace(req.Reason)
	userID, ok := h.authorize(w, r.Context(), req.identityRequest, "adventures.publish")
	if !ok {
		return
	}
	if req.AdventureID == "" {
		writeError(w, http.StatusBadRequest, "adventure_id обязателен")
		return
	}

	switch req.Action {
	case "view":
		h.readAdventurePanel(w, r, req.AdventureID)
	case "reorder":
		if req.SignupID == "" || req.Position < 1 {
			writeError(w, http.StatusBadRequest, "signup_id и position от 1 обязательны")
			return
		}
		h.withAdventurePanelTx(w, r, userID, req, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(r.Context(), "SELECT reorder_adventure_signup($1,$2,$3)", req.AdventureID, req.SignupID, req.Position)
			return err
		})
	case "remove":
		if req.SignupID == "" || req.Reason == "" {
			writeError(w, http.StatusBadRequest, "signup_id и reason обязательны")
			return
		}
		h.withAdventurePanelTx(w, r, userID, req, func(tx *sql.Tx) error {
			var state string
			err := tx.QueryRowContext(r.Context(), "SELECT remove_adventure_signup($1,$2)", req.SignupID, req.Reason).Scan(&state)
			return err
		})
	case "capacity":
		if req.Delta != -1 && req.Delta != 1 {
			writeError(w, http.StatusBadRequest, "delta должен быть -1 или 1")
			return
		}
		h.changeAdventureCapacity(w, r, userID, req)
	default:
		writeError(w, http.StatusBadRequest, "action должен быть view, reorder, remove или capacity")
	}
}

func (h *Handler) withAdventurePanelTx(w http.ResponseWriter, r *http.Request, userID string, req adventurePanelRequest, operation func(*sql.Tx) error) {
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось начать изменение панели приключения")
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(r.Context(), `
SELECT set_config('app.user_id',$1,true), set_config('app.reason',$2,true)
`, userID, req.Reason); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось установить контекст аудита")
		return
	}
	if req.Action == "remove" || req.Action == "reorder" {
		var belongsToAdventure bool
		if err := tx.QueryRowContext(r.Context(), `
SELECT EXISTS (
  SELECT 1
  FROM adventure_signups s
  JOIN adventures a ON a.id=s.adventure_id
  JOIN application_state st ON st.singleton_id=1 AND st.active_campaign_id=a.campaign_id
  WHERE s.id=$1 AND s.adventure_id=$2
)
`, req.SignupID, req.AdventureID).Scan(&belongsToAdventure); err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось проверить принадлежность заявки приключению")
			return
		}
		if !belongsToAdventure {
			writeError(w, http.StatusNotFound, "заявка не найдена в этом приключении")
			return
		}
	}
	if err := operation(tx); err != nil {
		writeError(w, http.StatusConflict, "операция не выполнена: проверь состояние заявки, очередь и активную кампанию")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить изменение панели")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "adventure_id": req.AdventureID})
}

func (h *Handler) changeAdventureCapacity(w http.ResponseWriter, r *http.Request, userID string, req adventurePanelRequest) {
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось начать изменение вместимости")
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(r.Context(), `
SELECT set_config('app.user_id',$1,true), set_config('app.reason','Изменение вместимости приключения из панели мастера',true)
`, userID); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось установить контекст аудита")
		return
	}
	var currentSeats, occupied int
	var status string
	err = tx.QueryRowContext(r.Context(), `
SELECT a.seats, a.status
FROM adventures a
JOIN application_state st ON st.singleton_id=1 AND st.active_campaign_id=a.campaign_id
WHERE a.id=$1
FOR UPDATE OF a
`, req.AdventureID).Scan(&currentSeats, &status)
	if err == nil {
		err = tx.QueryRowContext(r.Context(), `
SELECT count(*) FILTER (WHERE state IN ('pending_confirmation','confirmed','offered'))::integer
FROM adventure_signups WHERE adventure_id=$1
`, req.AdventureID).Scan(&occupied)
	}
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "приключение не найдено в активной кампании")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось прочитать вместимость приключения")
		return
	}
	if status != "registration_open" && status != "registration_closed" {
		writeError(w, http.StatusConflict, "вместимость через панель можно менять только при открытой или закрытой регистрации")
		return
	}
	nextSeats := currentSeats + req.Delta
	if nextSeats < 1 || nextSeats > 100 || nextSeats < occupied {
		writeError(w, http.StatusConflict, "нельзя установить вместимость ниже занятого числа мест или вне диапазона 1–100")
		return
	}
	if _, err := tx.ExecContext(r.Context(), "UPDATE adventures SET seats=$2, updated_at=now() WHERE id=$1", req.AdventureID, nextSeats); err != nil {
		writeError(w, http.StatusConflict, "не удалось изменить вместимость приключения")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить вместимость")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "capacity_updated", "adventure_id": req.AdventureID, "seats": nextSeats})
}

func (h *Handler) readAdventurePanel(w http.ResponseWriter, r *http.Request, adventureID string) {
	var result adventurePanelView
	err := h.db.QueryRowContext(r.Context(), `
SELECT a.id::text, a.title, a.status, a.min_level, a.max_level, a.seats,
       count(s.id) FILTER (WHERE s.state IN ('pending_confirmation','confirmed','offered'))::integer,
       count(s.id) FILTER (WHERE s.state='queued')::integer,
       COALESCE(a.discord_announcement_guild_id,''), COALESCE(a.discord_announcement_channel_id,''),
       COALESCE(a.discord_announcement_message_id,'')
FROM adventures a
JOIN application_state st ON st.singleton_id=1 AND st.active_campaign_id=a.campaign_id
LEFT JOIN adventure_signups s ON s.adventure_id=a.id
WHERE a.id=$1
GROUP BY a.id
`, adventureID).Scan(&result.ID, &result.Title, &result.Status, &result.MinLevel, &result.MaxLevel, &result.Seats, &result.Occupied, &result.Queued,
		&result.AnnouncementGuildID, &result.AnnouncementChannelID, &result.AnnouncementMessageID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "приключение не найдено в активной кампании")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить панель приключения")
		return
	}

	rows, err := h.db.QueryContext(r.Context(), `
WITH queued AS (
  SELECT id, row_number() OVER (ORDER BY manual_order NULLS LAST, queued_at, id)::integer AS queue_position
  FROM adventure_signups
  WHERE adventure_id=$1 AND state='queued'
)
SELECT s.id::text, s.character_id::text, c.name, COALESCE(da.discord_id::text,''),
       s.state, s.level_at_signup, s.queued_at::text, s.offer_expires_at::text,
       s.manual_order, q.queue_position, s.is_gm_reserved
FROM adventure_signups s
JOIN characters c ON c.id=s.character_id
LEFT JOIN discord_accounts da ON da.user_id=s.user_id AND da.in_guild=true
LEFT JOIN queued q ON q.id=s.id
WHERE s.adventure_id=$1
  AND s.state IN ('pending_confirmation','confirmed','offered','queued')
ORDER BY CASE s.state WHEN 'confirmed' THEN 1 WHEN 'pending_confirmation' THEN 2 WHEN 'offered' THEN 3 ELSE 4 END,
         q.queue_position NULLS LAST, s.queued_at, s.id
LIMIT 100
`, adventureID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить состав и очередь приключения")
		return
	}
	defer rows.Close()
	result.Signups = make([]adventurePanelSignup, 0)
	for rows.Next() {
		var item adventurePanelSignup
		var expires, discordID sql.NullString
		var manualOrder, queuePosition sql.NullInt64
		if err := rows.Scan(&item.SignupID, &item.CharacterID, &item.CharacterName, &discordID,
			&item.State, &item.LevelAtSignup, &item.QueuedAt, &expires, &manualOrder, &queuePosition, &item.GMReserved); err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось прочитать состав и очередь")
			return
		}
		if discordID.Valid {
			item.DiscordUserID = discordID.String
		}
		if expires.Valid {
			item.OfferExpiresAt = &expires.String
		}
		if manualOrder.Valid {
			value := int(manualOrder.Int64)
			item.ManualOrder = &value
		}
		if queuePosition.Valid {
			value := int(queuePosition.Int64)
			item.QueuePosition = &value
		}
		result.Signups = append(result.Signups, item)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось прочитать состав и очередь")
		return
	}
	result.Events = make([]adventurePanelEvent, 0, 5)
	eventRows, err := h.db.QueryContext(r.Context(), `
SELECT event_kind, COALESCE(from_status,''), COALESCE(to_status,''), COALESCE(reason,''), created_at::text
FROM adventure_events
WHERE adventure_id=$1
ORDER BY created_at DESC, id DESC
LIMIT 5
`, adventureID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить историю приключения")
		return
	}
	defer eventRows.Close()
	for eventRows.Next() {
		var event adventurePanelEvent
		if err := eventRows.Scan(&event.Kind, &event.FromStatus, &event.ToStatus, &event.Reason, &event.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось прочитать историю приключения")
			return
		}
		result.Events = append(result.Events, event)
	}
	if err := eventRows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось прочитать историю приключения")
		return
	}
	writeJSON(w, http.StatusOK, result)
}
