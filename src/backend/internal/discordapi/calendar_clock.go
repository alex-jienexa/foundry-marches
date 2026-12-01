package discordapi

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type calendarStateRequest struct {
	identityRequest
}

type calendarClockSetRequest struct {
	identityRequest
	ExpectedCurrentDay string `json:"expected_current_day"`
	AbsoluteDay        string `json:"absolute_day"`
	Reason             string `json:"reason"`
}

type calendarStateResponse struct {
	WorldID         string           `json:"world_id"`
	WorldSlug       string           `json:"world_slug"`
	WorldName       string           `json:"world_name"`
	CalendarID      string           `json:"calendar_id"`
	CalendarName    string           `json:"calendar_name"`
	CalendarVersion int              `json:"calendar_version"`
	VersionSealed   bool             `json:"version_sealed"`
	CurrentDay      string           `json:"current_day"`
	Date            calendarDateView `json:"date"`
	ClockMode       string           `json:"clock_mode"`
}

type calendarClockSetResponse struct {
	Status      string           `json:"status"`
	PreviousDay string           `json:"previous_day"`
	CurrentDay  string           `json:"current_day"`
	Date        calendarDateView `json:"date"`
	Reason      string           `json:"reason"`
}

func (h *Handler) getCalendarState(w http.ResponseWriter, r *http.Request) {
	var req calendarStateRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	if err := h.validateGuild(req.GuildID, req.DiscordUserID); err != nil {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}

	var registered bool
	err := h.db.QueryRowContext(r.Context(), `
SELECT EXISTS (
    SELECT 1
      FROM discord_accounts da
      JOIN users u ON u.id = da.user_id
     WHERE da.discord_id = $1 AND da.in_guild = true AND u.status = 'active'
)
`, req.DiscordUserID).Scan(&registered)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось проверить регистрацию Discord")
		return
	}
	if !registered {
		writeError(w, http.StatusForbidden, "сначала зарегистрируйтесь командой /register")
		return
	}

	var response calendarStateResponse
	var absoluteDay int64
	err = h.db.QueryRowContext(r.Context(), `
SELECT gw.id::text, gw.slug, gw.name,
       c.id::text, c.name, cv.version, (cv.sealed_at IS NOT NULL),
       gc.current_day, gc.mode
  FROM game_worlds gw
  JOIN game_clock gc ON gc.world_id = gw.id
  JOIN calendars c ON c.id = gc.calendar_id AND c.world_id = gw.id
  JOIN LATERAL (
      SELECT version, sealed_at
        FROM calendar_versions
       WHERE calendar_id = c.id AND effective_from_day <= gc.current_day
       ORDER BY effective_from_day DESC
       LIMIT 1
  ) cv ON true
 WHERE gw.is_primary = true
`).Scan(&response.WorldID, &response.WorldSlug, &response.WorldName,
		&response.CalendarID, &response.CalendarName, &response.CalendarVersion,
		&response.VersionSealed, &absoluteDay, &response.ClockMode)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusServiceUnavailable, "игровой мир или активная версия календаря не настроены")
		return
	}
	if err != nil {
		log.Printf("Discord calendar state query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось прочитать игровые часы")
		return
	}
	if response.CalendarName != "Северный календарь" {
		writeError(w, http.StatusServiceUnavailable, "для выбранного календаря ещё не реализовано преобразование дат")
		return
	}
	date, err := calendarResponseForDay(absoluteDay)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "текущая дата не поддерживается календарным движком")
		return
	}
	response.CurrentDay = strconv.FormatInt(absoluteDay, 10)
	response.Date = date.Date
	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) setCalendarClock(w http.ResponseWriter, r *http.Request) {
	var req calendarClockSetRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	userID, ok := h.authorize(w, r.Context(), req.identityRequest, "calendar.manage")
	if !ok {
		return
	}

	expectedDay, err := parseCalendarDay(req.ExpectedCurrentDay)
	if err != nil {
		writeError(w, http.StatusBadRequest, "expected_current_day должен быть десятичной строкой int64")
		return
	}
	targetDay, err := parseCalendarDay(req.AbsoluteDay)
	if err != nil {
		writeError(w, http.StatusBadRequest, "absolute_day должен быть допустимым абсолютным днём Северного календаря")
		return
	}
	targetDate, err := calendarResponseForDay(targetDay)
	if err != nil {
		writeError(w, http.StatusBadRequest, "absolute_day не соответствует Северному календарю")
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" || len([]rune(reason)) > 300 {
		writeError(w, http.StatusBadRequest, "reason обязателен и должен содержать не более 300 символов")
		return
	}

	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось начать изменение игровых часов")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var worldID, calendarID, calendarName string
	var currentDay int64
	err = tx.QueryRowContext(r.Context(), `
SELECT gc.world_id::text, gc.calendar_id::text, c.name, gc.current_day
  FROM game_clock gc
  JOIN game_worlds gw ON gw.id = gc.world_id
  JOIN calendars c ON c.id = gc.calendar_id AND c.world_id = gw.id
 WHERE gw.is_primary = true
 FOR UPDATE OF gc
`).Scan(&worldID, &calendarID, &calendarName, &currentDay)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusServiceUnavailable, "игровые часы не настроены")
		return
	}
	if err != nil {
		log.Printf("Discord game-clock lock failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось заблокировать игровые часы")
		return
	}
	if calendarName != "Северный календарь" {
		writeError(w, http.StatusServiceUnavailable, "для выбранного календаря ещё не реализовано преобразование дат")
		return
	}
	if currentDay != expectedDay {
		writeError(w, http.StatusConflict, "игровая дата уже изменена; обновите состояние и повторите запрос")
		return
	}
	var targetVersionExists bool
	if err := tx.QueryRowContext(r.Context(), `
SELECT EXISTS (
    SELECT 1 FROM calendar_versions
     WHERE calendar_id = $1 AND effective_from_day <= $2
)
`, calendarID, targetDay).Scan(&targetVersionExists); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось проверить версию календаря для целевой даты")
		return
	}
	if !targetVersionExists {
		writeError(w, http.StatusConflict, "для целевой даты не существует версии календаря")
		return
	}

	var configuredUserID, configuredReason, clockWriteContext string
	if err := tx.QueryRowContext(r.Context(), `
SELECT set_config('app.user_id', $1, true),
       set_config('app.reason', $2, true),
       set_config('app.calendar_clock_write', 'on', true)
`, userID, reason).Scan(&configuredUserID, &configuredReason, &clockWriteContext); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось подготовить авторизованную операцию")
		return
	}

	if targetDay != currentDay {
		result, updateErr := tx.ExecContext(r.Context(), `
UPDATE game_clock
   SET current_day = $1, updated_by = $2, updated_at = now()
 WHERE world_id = $3 AND current_day = $4
`, targetDay, userID, worldID, expectedDay)
		if updateErr != nil {
			log.Printf("Discord game-clock update failed: %v", updateErr)
			writeError(w, http.StatusInternalServerError, "не удалось изменить игровую дату")
			return
		}
		affected, rowsErr := result.RowsAffected()
		if rowsErr != nil || affected != 1 {
			writeError(w, http.StatusConflict, "игровая дата изменилась параллельно; обновите состояние")
			return
		}
	}

	if _, err := tx.ExecContext(r.Context(), `
INSERT INTO audit_log (actor_user_id, actor_kind, action, entity_type, entity_id, old_value, new_value)
VALUES ($1, 'user', 'calendar.clock.changed', 'game_clock', $2,
        jsonb_build_object('absolute_day', $3::text),
        jsonb_build_object('absolute_day', $4::text, 'reason', $5::text))
`, userID, worldID, strconv.FormatInt(currentDay, 10), strconv.FormatInt(targetDay, 10), reason); err != nil {
		log.Printf("Discord game-clock audit failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось записать аудит изменения игровых часов")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить игровую дату")
		return
	}

	status := "changed"
	if targetDay == currentDay {
		status = "unchanged"
	}
	writeJSON(w, http.StatusOK, calendarClockSetResponse{
		Status: status, PreviousDay: strconv.FormatInt(currentDay, 10),
		CurrentDay: strconv.FormatInt(targetDay, 10), Date: targetDate.Date, Reason: reason,
	})
}

func parseCalendarDay(raw string) (int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, errors.New("absolute day is required")
	}
	day, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, err
	}
	if _, err := calendarResponseForDay(day); err != nil {
		return 0, err
	}
	return day, nil
}
