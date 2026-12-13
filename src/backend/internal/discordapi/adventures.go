package discordapi

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"
)

const (
	AdventureManagePath  = "/api/internal/discord/adventure/manage"
	AdventureReservePath = "/api/internal/discord/adventure/reserve"
)

type adventureManageRequest struct {
	identityRequest
	Action        string     `json:"action"`
	AdventureID   string     `json:"adventure_id,omitempty"`
	WorldSlug     string     `json:"world_slug,omitempty"`
	Title         *string    `json:"title,omitempty"`
	Description   *string    `json:"description,omitempty"`
	Hook          *string    `json:"hook,omitempty"`
	StartsAt      *time.Time `json:"starts_at,omitempty"`
	DurationMin   *int       `json:"duration_min,omitempty"`
	MeetingPlace  *string    `json:"meeting_place,omitempty"`
	MinLevel      *int       `json:"min_level,omitempty"`
	MaxLevel      *int       `json:"max_level,omitempty"`
	Seats         *int       `json:"seats,omitempty"`
	StartGameDay  *int64     `json:"start_game_day,omitempty"`
	EndGameDay    *int64     `json:"end_game_day,omitempty"`
	ClearSchedule bool       `json:"clear_schedule,omitempty"`
	Reason        string     `json:"reason,omitempty"`
}

type adventureReserveRequest struct {
	identityRequest
	AdventureID string `json:"adventure_id"`
	CharacterID string `json:"character_id"`
	Reason      string `json:"reason"`
}

func (h *Handler) manageAdventure(w http.ResponseWriter, r *http.Request) {
	var req adventureManageRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	req.Action = strings.ToLower(strings.TrimSpace(req.Action))
	req.AdventureID = strings.TrimSpace(req.AdventureID)
	req.WorldSlug = strings.TrimSpace(req.WorldSlug)
	req.Reason = strings.TrimSpace(req.Reason)

	permission := "adventures.publish"
	if req.Action == "create" || req.Action == "submit" {
		permission = "adventures.create"
	} else if req.Action == "edit" {
		permission = "adventures.edit_others"
	}
	userID, ok := h.authorize(w, r.Context(), req.identityRequest, permission)
	if !ok {
		return
	}

	if req.Action == "create" {
		h.createAdventureDraft(w, r, userID, req)
		return
	}
	if req.Action == "edit" {
		h.editAdventureDraft(w, r, userID, req)
		return
	}
	if req.Action == "details" {
		h.getAdventureDetails(w, r, req.AdventureID)
		return
	}
	if req.AdventureID == "" {
		writeError(w, http.StatusBadRequest, "adventure_id обязателен")
		return
	}
	if req.Action == "return" || req.Action == "cancel" || req.Action == "cancel_readiness" {
		if req.Reason == "" {
			writeError(w, http.StatusBadRequest, "reason обязателен для возврата, отмены и отмены готовности")
			return
		}
	}
	if req.Action == "reschedule" && req.StartsAt == nil {
		writeError(w, http.StatusBadRequest, "starts_at обязателен для переноса; для неопределённой даты используй cancel_readiness")
		return
	}
	if req.DurationMin != nil && *req.DurationMin <= 0 {
		writeError(w, http.StatusBadRequest, "duration_min должен быть положительным")
		return
	}
	if req.StartsAt == nil && req.DurationMin != nil && req.Action == "reschedule" {
		writeError(w, http.StatusBadRequest, "duration_min нельзя задать без starts_at")
		return
	}

	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось начать операцию с приключением")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var currentStatus string
	err = tx.QueryRowContext(r.Context(), `
SELECT status FROM adventures WHERE id=$1 FOR UPDATE
`, req.AdventureID).Scan(&currentStatus)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "приключение не найдено")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось прочитать приключение")
		return
	}

	reason := req.Reason
	if reason == "" {
		reason = "Операция мастера: " + req.Action
	}
	if _, err := tx.ExecContext(r.Context(), `
SELECT set_config('app.user_id',$1,true), set_config('app.reason',$2,true)
`, userID, reason); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось установить контекст аудита")
		return
	}

	var targetStatus string
	switch req.Action {
	case "submit":
		targetStatus = "pending_approval"
	case "approve":
		targetStatus = "approved"
	case "return":
		targetStatus = "draft"
	case "publish":
		targetStatus = "published"
	case "open_registration":
		targetStatus = "registration_open"
	case "close_registration":
		targetStatus = "registration_closed"
	case "start":
		targetStatus = "running"
	case "complete":
		targetStatus = "completed"
	case "cancel":
		targetStatus = "cancelled"
	case "cancel_readiness":
		if currentStatus != "registration_closed" {
			writeError(w, http.StatusConflict, "отменить готовность можно только при закрытой регистрации. Текущее состояние: «"+adventureStatusName(currentStatus)+"». Доступно: "+adventureAllowedActions(currentStatus)+".")
			return
		}
		if _, err := tx.ExecContext(r.Context(), `
UPDATE adventures
SET starts_at=NULL, duration_min=NULL, start_game_day=NULL, end_game_day=NULL, updated_at=now()
WHERE id=$1
`, req.AdventureID); err != nil {
			writeError(w, http.StatusConflict, "не удалось сбросить дату приключения")
			return
		}
		targetStatus = "registration_open"
	case "reschedule":
		if currentStatus == "running" || currentStatus == "completed" || currentStatus == "cancelled" {
			writeError(w, http.StatusConflict, "перенос недоступен в состоянии «"+adventureStatusName(currentStatus)+"». Доступно: "+adventureAllowedActions(currentStatus)+".")
			return
		}
		if _, err := tx.ExecContext(r.Context(), `
UPDATE adventures
SET starts_at=$2, duration_min=$3, start_game_day=$4, end_game_day=$5, updated_at=now()
WHERE id=$1
`, req.AdventureID, req.StartsAt, req.DurationMin, req.StartGameDay, req.EndGameDay); err != nil {
			writeError(w, http.StatusConflict, "перенос создаёт конфликт расписания или некорректен")
			return
		}
		if _, err := tx.ExecContext(r.Context(), `
INSERT INTO audit_log(actor_user_id,actor_kind,action,entity_type,entity_id,new_value)
VALUES($1,'user','adventure.rescheduled','adventure',$2,jsonb_build_object('starts_at',$3::timestamptz,'reason',$4::text))
`, userID, req.AdventureID, req.StartsAt, reason); err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось записать аудит переноса")
			return
		}
		if err := tx.Commit(); err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось сохранить перенос")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "rescheduled", "adventure_id": req.AdventureID})
		return
	default:
		writeError(w, http.StatusBadRequest, "неизвестное действие с приключением")
		return
	}

	var newStatus string
	if err := tx.QueryRowContext(r.Context(), `
SELECT transition_adventure($1,$2)
`, req.AdventureID, targetStatus).Scan(&newStatus); err != nil {
		writeError(w, http.StatusConflict, "недопустимый переход из состояния «"+adventureStatusName(currentStatus)+"». Сейчас доступны: "+adventureAllowedActions(currentStatus)+".")
		return
	}
	if req.Action == "cancel" {
		if _, err := tx.ExecContext(r.Context(), `
UPDATE adventures SET cancel_reason=$2, updated_at=now() WHERE id=$1
`, req.AdventureID, reason); err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось сохранить причину отмены")
			return
		}
	}
	if _, err := tx.ExecContext(r.Context(), `
INSERT INTO audit_log(actor_user_id,actor_kind,action,entity_type,entity_id,old_value,new_value)
VALUES($1,'user',$2,'adventure',$3,jsonb_build_object('status',$4::text),
       jsonb_build_object('status',$5::text,'reason',$6::text))
`, userID, "adventure."+req.Action, req.AdventureID, currentStatus, newStatus, reason); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось записать аудит приключения")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить состояние приключения")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"status": newStatus, "adventure_id": req.AdventureID, "action": req.Action,
	})
}

func (h *Handler) createAdventureDraft(w http.ResponseWriter, r *http.Request, userID string, req adventureManageRequest) {
	if req.Title == nil || strings.TrimSpace(*req.Title) == "" || req.MinLevel == nil || req.MaxLevel == nil || req.Seats == nil {
		writeError(w, http.StatusBadRequest, "title, min_level, max_level и seats обязательны")
		return
	}
	if err := validateAdventureFields(*req.Title, req.Description, req.MinLevel, req.MaxLevel, req.Seats, req.StartsAt, req.DurationMin); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось начать создание приключения")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var campaignID, worldID string
	err = tx.QueryRowContext(r.Context(), `
SELECT c.id::text, cw.world_id::text
FROM application_state s
JOIN campaigns c ON c.id=s.active_campaign_id AND c.status='active'
JOIN campaign_worlds cw ON cw.campaign_id=c.id
JOIN game_worlds gw ON gw.id=cw.world_id
WHERE s.singleton_id=1
  AND CASE WHEN $1='' THEN cw.is_default ELSE gw.slug=$1 END
`, req.WorldSlug).Scan(&campaignID, &worldID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "активная кампания или указанный игровой мир не найдены")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось определить кампанию и игровой мир")
		return
	}
	description := ""
	if req.Description != nil {
		description = strings.TrimSpace(*req.Description)
	}
	hook := any(nil)
	if req.Hook != nil && strings.TrimSpace(*req.Hook) != "" {
		hook = strings.TrimSpace(*req.Hook)
	}
	meetingPlace := any(nil)
	if req.MeetingPlace != nil && strings.TrimSpace(*req.MeetingPlace) != "" {
		meetingPlace = strings.TrimSpace(*req.MeetingPlace)
	}
	var id string
	err = tx.QueryRowContext(r.Context(), `
SELECT set_config('app.user_id',$1,true), set_config('app.reason','Создание черновика приключения',true)
`, userID).Scan(new(string), new(string))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось установить контекст аудита")
		return
	}
	err = tx.QueryRowContext(r.Context(), `
INSERT INTO adventures(
 title,description,hook,creator_user_id,gm_user_id,campaign_id,world_id,
 starts_at,duration_min,meeting_place,min_level,max_level,seats,start_game_day,end_game_day
)
VALUES($1,$2,$3,$4,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
RETURNING id::text
`, strings.TrimSpace(*req.Title), description, hook, userID, campaignID, worldID,
		req.StartsAt, req.DurationMin, meetingPlace, *req.MinLevel, *req.MaxLevel, *req.Seats,
		req.StartGameDay, req.EndGameDay).Scan(&id)
	if err != nil {
		writeError(w, http.StatusConflict, "не удалось создать черновик приключения")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
INSERT INTO audit_log(actor_user_id,actor_kind,action,entity_type,entity_id,new_value)
VALUES($1,'user','adventure.created','adventure',$2,jsonb_build_object('title',$3::text,'campaign_id',$4::text,'world_id',$5::text))
`, userID, id, strings.TrimSpace(*req.Title), campaignID, worldID); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось записать аудит создания приключения")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить черновик")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "draft", "adventure_id": id})
}

func (h *Handler) editAdventureDraft(w http.ResponseWriter, r *http.Request, userID string, req adventureManageRequest) {
	if req.AdventureID == "" {
		writeError(w, http.StatusBadRequest, "adventure_id обязателен")
		return
	}
	if req.Title == nil && req.Description == nil && req.Hook == nil && req.StartsAt == nil &&
		req.DurationMin == nil && req.MeetingPlace == nil && req.MinLevel == nil &&
		req.MaxLevel == nil && req.Seats == nil && req.StartGameDay == nil && req.EndGameDay == nil &&
		!req.ClearSchedule {
		writeError(w, http.StatusBadRequest, "не указаны поля для изменения черновика")
		return
	}
	if req.Title != nil && strings.TrimSpace(*req.Title) == "" {
		writeError(w, http.StatusBadRequest, "title не может быть пустым")
		return
	}
	if req.DurationMin != nil && *req.DurationMin <= 0 {
		writeError(w, http.StatusBadRequest, "duration_min должен быть положительным")
		return
	}
	if req.MinLevel != nil && (*req.MinLevel < 1 || *req.MinLevel > 20) ||
		req.MaxLevel != nil && (*req.MaxLevel < 1 || *req.MaxLevel > 20) ||
		req.Seats != nil && *req.Seats < 1 {
		writeError(w, http.StatusBadRequest, "проверь min_level, max_level и seats")
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось начать изменение черновика")
		return
	}
	defer func() { _ = tx.Rollback() }()
	var status string
	if err := tx.QueryRowContext(r.Context(), `SELECT status FROM adventures WHERE id=$1 FOR UPDATE`, req.AdventureID).Scan(&status); errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "приключение не найдено")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось прочитать приключение")
		return
	}
	if status != "draft" {
		writeError(w, http.StatusConflict, "редактировать можно только черновик. Текущее состояние: «"+adventureStatusName(status)+"». Доступно: "+adventureAllowedActions(status)+".")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
SELECT set_config('app.user_id',$1,true), set_config('app.reason','Редактирование черновика приключения',true)
`, userID); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось установить контекст аудита")
		return
	}
	var startsAt any
	var duration any
	var startDay any
	var endDay any
	if req.ClearSchedule {
		startsAt, duration, startDay, endDay = nil, nil, nil, nil
	} else {
		startsAt, duration, startDay, endDay = req.StartsAt, req.DurationMin, req.StartGameDay, req.EndGameDay
	}
	_, err = tx.ExecContext(r.Context(), `
UPDATE adventures SET
 title=COALESCE($2,title),
 description=COALESCE($3,description),
 hook=COALESCE($4,hook),
 starts_at=CASE WHEN $5 THEN NULL ELSE COALESCE($6,starts_at) END,
 duration_min=CASE WHEN $5 THEN NULL ELSE COALESCE($7,duration_min) END,
 meeting_place=COALESCE($8,meeting_place),
 min_level=COALESCE($9,min_level),
 max_level=COALESCE($10,max_level),
 seats=COALESCE($11,seats),
 start_game_day=CASE WHEN $5 THEN NULL ELSE COALESCE($12,start_game_day) END,
 end_game_day=CASE WHEN $5 THEN NULL ELSE COALESCE($13,end_game_day) END,
 updated_at=now()
WHERE id=$1
`, req.AdventureID, nullableString(req.Title), nullableString(req.Description), nullableString(req.Hook),
		req.ClearSchedule, startsAt, duration, nullableString(req.MeetingPlace), req.MinLevel, req.MaxLevel,
		req.Seats, startDay, endDay)
	if err != nil {
		writeError(w, http.StatusConflict, "изменения черновика нарушают ограничения приключения")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить черновик")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "draft_updated", "adventure_id": req.AdventureID})
}

func (h *Handler) reserveAdventureCharacter(w http.ResponseWriter, r *http.Request) {
	var req adventureReserveRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	userID, ok := h.authorize(w, r.Context(), req.identityRequest, "adventures.approve_signups")
	if !ok {
		return
	}
	req.AdventureID = strings.TrimSpace(req.AdventureID)
	req.CharacterID = strings.TrimSpace(req.CharacterID)
	req.Reason = strings.TrimSpace(req.Reason)
	if req.AdventureID == "" || req.CharacterID == "" || req.Reason == "" || len([]rune(req.Reason)) > 300 {
		writeError(w, http.StatusBadRequest, "adventure_id, character_id и reason (до 300 символов) обязательны")
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось начать резервирование персонажа")
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(r.Context(), `
SELECT set_config('app.user_id',$1,true), set_config('app.reason',$2,true)
`, userID, req.Reason); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось установить контекст аудита")
		return
	}
	var signupID string
	if err := tx.QueryRowContext(r.Context(), `
SELECT reserve_adventure_character($1,$2)::text
`, req.AdventureID, req.CharacterID).Scan(&signupID); err != nil {
		writeError(w, http.StatusConflict, "мастер не смог закрепить персонажа за приключением")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
INSERT INTO audit_log(actor_user_id,actor_kind,action,entity_type,entity_id,new_value)
VALUES($1,'user','adventure.signup_reserved','adventure',$2,jsonb_build_object('signup_id',$3::text,'character_id',$4::text,'reason',$5::text))
`, userID, req.AdventureID, signupID, req.CharacterID, req.Reason); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось записать аудит резервирования")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить резервирование")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "reserved", "signup_id": signupID})
}

func validateAdventureFields(title string, description *string, minLevel, maxLevel, seats *int, startsAt *time.Time, duration *int) error {
	if strings.TrimSpace(title) == "" || len([]rune(title)) > 150 {
		return errors.New("title обязателен и не должен превышать 150 символов")
	}
	if description != nil && len([]rune(*description)) > 8000 {
		return errors.New("description не должен превышать 8000 символов")
	}
	if minLevel == nil || maxLevel == nil || seats == nil ||
		*minLevel < 1 || *maxLevel > 20 || *minLevel > *maxLevel || *seats < 1 || *seats > 100 {
		return errors.New("проверь min_level (1–20), max_level (1–20) и seats (1–100)")
	}
	if startsAt == nil && duration != nil {
		return errors.New("duration_min нельзя указать без starts_at")
	}
	if duration != nil && *duration <= 0 {
		return errors.New("duration_min должен быть положительным")
	}
	return nil
}

func nullableString(value *string) any {
	if value == nil {
		return nil
	}
	return strings.TrimSpace(*value)
}

func (h *Handler) getAdventureDetails(w http.ResponseWriter, r *http.Request, adventureID string) {
	if adventureID == "" {
		writeError(w, http.StatusBadRequest, "adventure_id обязателен")
		return
	}
	var result struct {
		ID                    string  `json:"id"`
		Title                 string  `json:"title"`
		Description           string  `json:"description"`
		Hook                  string  `json:"hook"`
		MeetingPlace          string  `json:"meeting_place"`
		Status                string  `json:"status"`
		StartsAt              *string `json:"starts_at"`
		DurationMin           *int    `json:"duration_min"`
		MinLevel              int     `json:"min_level"`
		MaxLevel              int     `json:"max_level"`
		Seats                 int     `json:"seats"`
		Occupied              int     `json:"occupied"`
		AnnouncementGuildID   string  `json:"announcement_guild_id,omitempty"`
		AnnouncementChannelID string  `json:"announcement_channel_id,omitempty"`
		AnnouncementMessageID string  `json:"announcement_message_id,omitempty"`
	}
	var starts sql.NullString
	var duration sql.NullInt64
	err := h.db.QueryRowContext(r.Context(), `
SELECT a.id::text, a.title, COALESCE(a.description,''), COALESCE(a.hook,''),
       COALESCE(a.meeting_place,''), a.status, a.starts_at::text, a.duration_min,
       a.min_level, a.max_level, a.seats,
       count(s.id) FILTER (WHERE s.state IN ('pending_confirmation','confirmed','offered'))::integer,
       COALESCE(a.discord_announcement_guild_id,''), COALESCE(a.discord_announcement_channel_id,''),
       COALESCE(a.discord_announcement_message_id,'')
FROM adventures a
JOIN application_state st ON st.singleton_id=1 AND st.active_campaign_id=a.campaign_id
LEFT JOIN adventure_signups s ON s.adventure_id=a.id
WHERE a.id=$1
GROUP BY a.id
`, adventureID).Scan(
		&result.ID, &result.Title, &result.Description, &result.Hook,
		&result.MeetingPlace, &result.Status, &starts, &duration,
		&result.MinLevel, &result.MaxLevel, &result.Seats, &result.Occupied,
		&result.AnnouncementGuildID, &result.AnnouncementChannelID, &result.AnnouncementMessageID,
	)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "приключение не найдено в активной кампании")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить карточку приключения")
		return
	}
	if starts.Valid {
		result.StartsAt = &starts.String
	}
	if duration.Valid {
		value := int(duration.Int64)
		result.DurationMin = &value
	}
	writeJSON(w, http.StatusOK, result)
}

func adventureStatusName(status string) string {
	names := map[string]string{
		"draft": "черновик", "pending_approval": "ожидает одобрения",
		"approved": "одобрено", "published": "опубликовано",
		"registration_open": "регистрация открыта", "registration_closed": "регистрация закрыта",
		"running": "идёт", "completed": "завершено", "cancelled": "отменено",
	}
	if name := names[status]; name != "" {
		return name
	}
	return status
}

func adventureAllowedActions(status string) string {
	actions := map[string][]string{
		"draft":               {"отправить на одобрение", "редактировать черновик", "полностью отменить", "перенести расписание"},
		"pending_approval":    {"одобрить", "вернуть в черновик с причиной", "полностью отменить", "перенести расписание"},
		"approved":            {"опубликовать", "полностью отменить", "перенести расписание"},
		"published":           {"открыть регистрацию", "полностью отменить", "перенести расписание"},
		"registration_open":   {"закрыть регистрацию", "начать приключение", "полностью отменить", "перенести расписание"},
		"registration_closed": {"снова открыть регистрацию", "начать приключение", "отменить готовность с причиной", "полностью отменить", "перенести расписание"},
		"running":             {"завершить", "полностью отменить"},
	}
	available := actions[status]
	if len(available) == 0 {
		return "дальнейшие переходы отсутствуют"
	}
	return strings.Join(available, ", ")
}
