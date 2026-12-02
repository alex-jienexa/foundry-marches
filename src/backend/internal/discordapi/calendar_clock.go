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
	WorldSlug string `json:"world_slug,omitempty"`
}
type calendarClockSetRequest struct {
	identityRequest
	WorldSlug          string `json:"world_slug,omitempty"`
	ExpectedCurrentDay string `json:"expected_current_day"`
	AbsoluteDay        string `json:"absolute_day"`
	Reason             string `json:"reason"`
}
type calendarStateResponse struct {
	CampaignID          string           `json:"campaign_id"`
	CampaignName        string           `json:"campaign_name"`
	WorldSlug           string           `json:"world_slug"`
	WorldID             string           `json:"world_id"`
	WorldName           string           `json:"world_name"`
	CalendarID          string           `json:"calendar_id"`
	CalendarName        string           `json:"calendar_name"`
	CalendarDescription string           `json:"calendar_description"`
	YearName            string           `json:"year_name"`
	EpochName           string           `json:"epoch_name"`
	CalendarVersion     int              `json:"calendar_version"`
	VersionSealed       bool             `json:"version_sealed"`
	CurrentDay          string           `json:"current_day"`
	Date                calendarDateView `json:"date"`
	ClockMode           string           `json:"clock_mode"`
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
 SELECT 1 FROM discord_accounts da JOIN users u ON u.id=da.user_id
 WHERE da.discord_id=$1 AND da.in_guild=true AND u.status='active'
)`, req.DiscordUserID).Scan(&registered)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось проверить регистрацию Discord")
		return
	}
	if !registered {
		writeError(w, http.StatusForbidden, "сначала зарегистрируйтесь командой /register")
		return
	}

	readTx, err := h.db.BeginTx(r.Context(), &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось открыть снимок состояния календаря")
		return
	}
	defer func() { _ = readTx.Rollback() }()
	var response calendarStateResponse
	var absoluteDay int64
	ref, err := loadActiveCampaignCalendarRef(r.Context(), readTx, strings.TrimSpace(req.WorldSlug))
	if errors.Is(err, sql.ErrNoRows) && strings.TrimSpace(req.WorldSlug) != "" {
		writeError(w, http.StatusNotFound, "указанный игровой мир не входит в активную кампанию")
		return
	}
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "игровой мир или активный календарь не настроены")
		return
	}
	response.CampaignID = ref.CampaignID
	response.CampaignName = ref.CampaignName
	response.WorldID = ref.WorldID
	response.WorldSlug = ref.WorldSlug
	response.WorldName = ref.WorldName
	response.CalendarID = ref.CalendarID
	response.CalendarName = ref.CalendarName
	if err := readTx.QueryRowContext(r.Context(), `SELECT description,COALESCE(year_name,''),COALESCE(epoch_name,'') FROM calendars WHERE id=$1`, ref.CalendarID).Scan(&response.CalendarDescription, &response.YearName, &response.EpochName); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось прочитать описание календаря")
		return
	}
	err = readTx.QueryRowContext(r.Context(), `
SELECT current_day,mode FROM game_clock WHERE world_id=$1 AND calendar_id=$2
`, ref.WorldID, ref.CalendarID).Scan(&absoluteDay, &response.ClockMode)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusServiceUnavailable, "игровой мир или активный календарь не настроены")
		return
	}
	if err != nil {
		log.Printf("Discord calendar state query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось прочитать игровые часы")
		return
	}
	snapshot, err := loadCalendarSnapshot(r.Context(), readTx, response.CalendarID, &absoluteDay)
	if err != nil {
		log.Printf("Discord calendar rules load failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить правила игрового календаря")
		return
	}
	date, err := calendarResponseForEngine(absoluteDay, snapshot.Engine)
	if err != nil {
		log.Printf("Discord calendar date conversion failed: %v", err)
		writeError(w, http.StatusInternalServerError, "текущая дата не поддерживается правилами календаря")
		return
	}
	response.CalendarVersion = snapshot.Version
	response.VersionSealed = snapshot.Sealed
	response.CurrentDay = strconv.FormatInt(absoluteDay, 10)
	response.Date = date.Date
	if err := readTx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось завершить чтение состояния календаря")
		return
	}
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
		writeError(w, http.StatusBadRequest, "absolute_day должен быть десятичной строкой int64")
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
	var activeCampaignID string
	if err := tx.QueryRowContext(r.Context(), `
SELECT active_campaign_id::text FROM application_state WHERE singleton_id=1 FOR SHARE
`).Scan(&activeCampaignID); err != nil {
		writeError(w, http.StatusServiceUnavailable, "активная кампания не настроена")
		return
	}
	ref, err := loadActiveCampaignCalendarRef(r.Context(), tx, strings.TrimSpace(req.WorldSlug))
	if errors.Is(err, sql.ErrNoRows) && strings.TrimSpace(req.WorldSlug) != "" {
		writeError(w, http.StatusNotFound, "указанный игровой мир не входит в активную кампанию")
		return
	}
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "игровой мир или активный календарь не настроены")
		return
	}
	worldID, calendarID := ref.WorldID, ref.CalendarID
	var currentDay int64
	err = tx.QueryRowContext(r.Context(), `
SELECT current_day FROM game_clock WHERE world_id=$1 AND calendar_id=$2 FOR UPDATE
`, worldID, calendarID).Scan(&currentDay)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusServiceUnavailable, "игровые часы не настроены")
		return
	}
	if err != nil {
		log.Printf("Discord game-clock lock failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось заблокировать игровые часы")
		return
	}
	if currentDay != expectedDay {
		writeError(w, http.StatusConflict, "игровая дата уже изменена; обновите состояние и повторите запрос")
		return
	}

	snapshot, err := loadCalendarSnapshot(r.Context(), tx, calendarID, &targetDay)
	if errors.Is(err, errCalendarVersionNotFound) {
		writeError(w, http.StatusConflict, "для целевой даты не существует версии календаря")
		return
	}
	if err != nil {
		log.Printf("Discord calendar rules load failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось загрузить правила календаря для целевой даты")
		return
	}
	targetDate, err := calendarResponseForEngine(targetDay, snapshot.Engine)
	if err != nil {
		writeError(w, http.StatusBadRequest, "absolute_day не соответствует правилам выбранного календаря")
		return
	}

	var configuredUserID, configuredReason, clockWriteContext string
	if err := tx.QueryRowContext(r.Context(), `
SELECT set_config('app.user_id',$1,true),set_config('app.reason',$2,true),set_config('app.calendar_clock_write','on',true)
`, userID, reason).Scan(&configuredUserID, &configuredReason, &clockWriteContext); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось подготовить авторизованную операцию")
		return
	}
	if targetDay != currentDay {
		result, updateErr := tx.ExecContext(r.Context(), `
UPDATE game_clock SET current_day=$1,updated_by=$2,updated_at=now()
 WHERE world_id=$3 AND current_day=$4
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
INSERT INTO audit_log(actor_user_id,actor_kind,action,entity_type,entity_id,old_value,new_value)
VALUES($1,'user','calendar.clock.changed','game_clock',$2,
 jsonb_build_object('absolute_day',$3::text),
 jsonb_build_object('absolute_day',$4::text,'reason',$5::text))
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
	writeJSON(w, http.StatusOK, calendarClockSetResponse{Status: status, PreviousDay: strconv.FormatInt(currentDay, 10), CurrentDay: strconv.FormatInt(targetDay, 10), Date: targetDate.Date, Reason: reason})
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
	return day, nil
}
