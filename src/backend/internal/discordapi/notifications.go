package discordapi

import (
	"database/sql"
	"log"
	"net/http"
	"strings"
)

const UserNotificationsPath = "/api/internal/discord/notifications"

const userNotificationPageSize = 4

type userNotificationsRequest struct {
	identityRequest
	Action         string `json:"action"`
	Filter         string `json:"filter,omitempty"`
	Page           int    `json:"page,omitempty"`
	NotificationID string `json:"notification_id,omitempty"`
}

type userNotificationView struct {
	ID             string  `json:"id"`
	EventKind      string  `json:"event_kind"`
	EventType      string  `json:"event_type,omitempty"`
	AdventureID    *string `json:"adventure_id,omitempty"`
	AdventureTitle string `json:"adventure_title,omitempty"`
	SignupID       *string `json:"signup_id,omitempty"`
	CreatedAt      string  `json:"created_at"`
	ReadAt         *string `json:"read_at,omitempty"`
	NeedsAction    bool    `json:"needs_action"`
}

func (h *Handler) userNotifications(w http.ResponseWriter, r *http.Request) {
	var req userNotificationsRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	if err := h.validateGuild(req.GuildID, req.DiscordUserID); err != nil {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	var userID string
	err := h.db.QueryRowContext(r.Context(), `
SELECT da.user_id::text
FROM discord_accounts da
JOIN users u ON u.id = da.user_id
WHERE da.discord_id = $1 AND da.in_guild = true AND u.status = 'active'
`, req.DiscordUserID).Scan(&userID)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusForbidden, "сначала выполни /register")
		return
	}
	if err != nil {
		log.Printf("Discord notification identity lookup failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось определить аккаунт")
		return
	}

	switch strings.ToLower(strings.TrimSpace(req.Action)) {
	case "list":
		h.listUserNotifications(w, r, userID, req)
	case "read":
		h.markUserNotificationRead(w, r, userID, req.NotificationID)
	default:
		writeError(w, http.StatusBadRequest, "action должен быть list или read")
	}
}

func (h *Handler) listUserNotifications(w http.ResponseWriter, r *http.Request, userID string, req userNotificationsRequest) {
	filter := strings.ToLower(strings.TrimSpace(req.Filter))
	if filter == "" {
		filter = "all"
	}
	if filter != "all" && filter != "unread" && filter != "action" {
		writeError(w, http.StatusBadRequest, "filter должен быть all, unread или action")
		return
	}
	page := req.Page
	if page < 1 {
		page = 1
	}
	if page > 1000 {
		page = 1000
	}
	offset := (page - 1) * userNotificationPageSize

	where := "n.user_id = $1"
	switch filter {
	case "unread":
		where += " AND n.read_at IS NULL"
	case "action":
		where += " AND n.needs_action = true AND n.read_at IS NULL"
	}

	// Counts and page rows share one snapshot so unread/total metadata cannot
	// contradict the page while another interaction marks an item as read.
	tx, err := h.db.BeginTx(r.Context(), &sql.TxOptions{
		Isolation: sql.LevelRepeatableRead,
		ReadOnly:  true,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось открыть список уведомлений")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var total, unread int
	if err := tx.QueryRowContext(r.Context(), "SELECT count(*) FROM user_notifications n WHERE "+where, userID).Scan(&total); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить количество уведомлений")
		return
	}
	if err := tx.QueryRowContext(r.Context(), "SELECT count(*) FROM user_notifications WHERE user_id=$1 AND read_at IS NULL", userID).Scan(&unread); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить число непрочитанных уведомлений")
		return
	}
	rows, err := tx.QueryContext(r.Context(), `
SELECT n.id::text, n.event_kind, COALESCE(n.event_type,''), n.adventure_id::text,
       COALESCE(a.title,''), n.signup_id::text, n.created_at::text, n.read_at::text, n.needs_action
FROM user_notifications n
LEFT JOIN adventures a ON a.id = n.adventure_id
WHERE `+where+`
ORDER BY n.created_at DESC, n.id DESC
LIMIT $2 OFFSET $3
`, userID, userNotificationPageSize, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить уведомления")
		return
	}
	items := make([]userNotificationView, 0, userNotificationPageSize)
	for rows.Next() {
		var item userNotificationView
		var eventType, adventureID, adventureTitle, signupID, readAt sql.NullString
		if err := rows.Scan(&item.ID, &item.EventKind, &eventType, &adventureID, &adventureTitle,
			&signupID, &item.CreatedAt, &readAt, &item.NeedsAction); err != nil {
			_ = rows.Close()
			writeError(w, http.StatusInternalServerError, "не удалось прочитать уведомления")
			return
		}
		if eventType.Valid {
			item.EventType = eventType.String
		}
		if adventureID.Valid {
			item.AdventureID = &adventureID.String
		}
		if adventureTitle.Valid {
			item.AdventureTitle = adventureTitle.String
		}
		if signupID.Valid {
			item.SignupID = &signupID.String
		}
		if readAt.Valid {
			item.ReadAt = &readAt.String
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		writeError(w, http.StatusInternalServerError, "не удалось прочитать уведомления")
		return
	}
	if err := rows.Close(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось закрыть список уведомлений")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось завершить чтение уведомлений")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"notifications": items, "total": total, "unread_count": unread,
		"page": page, "page_size": userNotificationPageSize, "filter": filter,
	})
}

func (h *Handler) markUserNotificationRead(w http.ResponseWriter, r *http.Request, userID, notificationID string) {
	if !isNotificationUUID(notificationID) {
		writeError(w, http.StatusBadRequest, "некорректный идентификатор уведомления")
		return
	}
	var readAt string
	err := h.db.QueryRowContext(r.Context(), `
UPDATE user_notifications
SET read_at = COALESCE(read_at, now()),
    needs_action = CASE WHEN event_kind = 'adventure.signup.offered' THEN false ELSE needs_action END
WHERE id = $1::uuid AND user_id = $2
RETURNING read_at::text
`, notificationID, userID).Scan(&readAt)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "уведомление не найдено")
		return
	}
	if err != nil {
		log.Printf("Discord notification read update failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось отметить уведомление прочитанным")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "read", "read_at": readAt})
}

func isNotificationUUID(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) != 36 {
		return false
	}
	for index, char := range value {
		if index == 8 || index == 13 || index == 18 || index == 23 {
			if char != '-' {
				return false
			}
			continue
		}
		if !((char >= '0' && char <= '9') || (char >= 'a' && char <= 'f') || (char >= 'A' && char <= 'F')) {
			return false
		}
	}
	return true
}
