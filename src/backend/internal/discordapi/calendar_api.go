package discordapi

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/alex-jienexa/foundry-marches/internal/calendar"
)

type calendarDateInput struct {
	Year       int64 `json:"year"`
	Month      int   `json:"month"`
	Day        int   `json:"day"`
	SpecialDay int   `json:"special_day,omitempty"`
}
type calendarConvertRequest struct {
	identityRequest
	WorldSlug   string             `json:"world_slug,omitempty"`
	AbsoluteDay string             `json:"absolute_day,omitempty"`
	Date        *calendarDateInput `json:"date,omitempty"`
}
type calendarMonthView struct {
	Ordinal       int    `json:"ordinal"`
	Name          string `json:"name"`
	Genitive      string `json:"genitive"`
	Season        string `json:"season"`
	IsIntercalary bool   `json:"is_intercalary"`
}
type calendarWeekdayView struct {
	Ordinal int    `json:"ordinal"`
	Name    string `json:"name"`
}
type calendarSpecialDayView struct {
	Ordinal    int    `json:"ordinal"`
	Name       string `json:"name"`
	AfterMonth int    `json:"after_month"`
	Season     string `json:"season"`
}
type calendarDateView struct {
	Year       int64                   `json:"year"`
	Month      *calendarMonthView      `json:"month"`
	Day        int                     `json:"day"`
	SpecialDay *calendarSpecialDayView `json:"special_day"`
	Weekday    *calendarWeekdayView    `json:"weekday"`
	Season     string                  `json:"season"`
	Formatted  string                  `json:"formatted"`
}
type calendarConvertResponse struct {
	AbsoluteDay string           `json:"absolute_day"`
	Date        calendarDateView `json:"date"`
}

func (h *Handler) convertCalendarDate(w http.ResponseWriter, r *http.Request) {
	var req calendarConvertRequest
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
		writeError(w, http.StatusInternalServerError, "could not verify Discord registration")
		return
	}
	if !registered {
		writeError(w, http.StatusForbidden, "use /register before accessing the calendar")
		return
	}

	tx, err := h.db.BeginTx(r.Context(), &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось открыть снимок правил календаря")
		return
	}
	defer func() { _ = tx.Rollback() }()
	ref, err := loadActiveCampaignCalendarRef(r.Context(), tx, strings.TrimSpace(req.WorldSlug))
	if errors.Is(err, sql.ErrNoRows) && strings.TrimSpace(req.WorldSlug) != "" {
		writeError(w, http.StatusNotFound, "указанный игровой мир не входит в активную кампанию")
		return
	}
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "игровой мир или активный календарь не настроены")
		return
	}
	var dayHint *int64
	if req.AbsoluteDay != "" {
		day, parseErr := strconv.ParseInt(req.AbsoluteDay, 10, 64)
		if parseErr != nil {
			writeError(w, http.StatusBadRequest, "absolute_day must be a decimal int64 string")
			return
		}
		dayHint = &day
	}
	snapshot, err := loadCalendarSnapshot(r.Context(), tx, ref.CalendarID, dayHint)
	if errors.Is(err, errCalendarVersionNotFound) {
		writeError(w, http.StatusConflict, "для запрошенной даты не существует версии календаря")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось загрузить правила игрового календаря")
		return
	}
	absoluteDay, err := resolveCalendarInput(req, snapshot.Engine)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Date != nil && absoluteDay < snapshot.EffectiveFromDay {
		writeError(w, http.StatusConflict, "структурированная дата находится до начала выбранной версии календаря")
		return
	}
	response, err := calendarResponseForEngine(absoluteDay, snapshot.Engine)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось завершить чтение календаря")
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func resolveCalendarInput(req calendarConvertRequest, engine *calendar.Engine) (int64, error) {
	switch {
	case req.AbsoluteDay != "" && req.Date != nil:
		return 0, errors.New("provide either absolute_day or date, not both")
	case req.AbsoluteDay != "":
		day, err := strconv.ParseInt(req.AbsoluteDay, 10, 64)
		if err != nil {
			return 0, errors.New("absolute_day must be a decimal int64 string")
		}
		return day, nil
	case req.Date != nil:
		return engine.DayFromDate(calendar.Date{Year: req.Date.Year, Month: req.Date.Month, Day: req.Date.Day, SpecialDay: req.Date.SpecialDay})
	default:
		return 0, errors.New("absolute_day or date is required")
	}
}

func calendarResponseForEngine(absoluteDay int64, engine *calendar.Engine) (calendarConvertResponse, error) {
	date, err := engine.DateFromDay(absoluteDay)
	if err != nil {
		return calendarConvertResponse{}, err
	}
	formatted, err := engine.Format(date)
	if err != nil {
		return calendarConvertResponse{}, err
	}
	weekday, err := engine.WeekdayFor(date)
	if err != nil {
		return calendarConvertResponse{}, err
	}
	rules := engine.Rules()
	view := calendarDateView{Year: date.Year, Day: date.Day, Formatted: formatted}
	if weekday != nil {
		view.Weekday = &calendarWeekdayView{Ordinal: weekday.Ordinal, Name: weekday.Name}
	}
	if date.SpecialDay != 0 {
		s := rules.SpecialDays[date.SpecialDay-1]
		view.SpecialDay = &calendarSpecialDayView{Ordinal: s.Ordinal, Name: s.Name, AfterMonth: s.AfterMonth, Season: s.Season}
		view.Season = s.Season
	} else {
		m := rules.Months[date.Month-1]
		genitive := m.Genitive
		if genitive == "" {
			genitive = m.Name
		}
		view.Month = &calendarMonthView{Ordinal: m.Ordinal, Name: m.Name, Genitive: genitive, Season: m.Season, IsIntercalary: m.Intercalary}
		view.Season = m.Season
	}
	if view.SpecialDay == nil && view.Month == nil {
		return calendarConvertResponse{}, errors.New("calendar date has neither month nor special day")
	}
	return calendarConvertResponse{AbsoluteDay: strconv.FormatInt(absoluteDay, 10), Date: view}, nil
}
