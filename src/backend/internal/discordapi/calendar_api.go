package discordapi

import (
	"errors"
	"net/http"
	"strconv"

	northcalendar "github.com/alex-jienexa/foundry-marches/internal/calendar"
)

type calendarDateInput struct {
	Year       int64 `json:"year"`
	Month      int   `json:"month"`
	Day        int   `json:"day"`
	SpecialDay int   `json:"special_day,omitempty"`
}

type calendarConvertRequest struct {
	identityRequest
	AbsoluteDay string             `json:"absolute_day,omitempty"`
	Date        *calendarDateInput `json:"date,omitempty"`
}

type calendarMonthView struct {
	Ordinal  int    `json:"ordinal"`
	Name     string `json:"name"`
	Genitive string `json:"genitive"`
	Season   string `json:"season"`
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
  SELECT 1
  FROM discord_accounts da
  JOIN users u ON u.id = da.user_id
  WHERE da.discord_id = $1
    AND da.in_guild = true
    AND u.status = 'active'
)
`, req.DiscordUserID).Scan(&registered)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not verify Discord registration")
		return
	}
	if !registered {
		writeError(w, http.StatusForbidden, "use /register before accessing the calendar")
		return
	}

	absoluteDay, err := resolveCalendarInput(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	response, err := calendarResponseForDay(absoluteDay)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func resolveCalendarInput(req calendarConvertRequest) (int64, error) {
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
		return northcalendar.DayFromDate(northcalendar.Date{
			Year: req.Date.Year, Month: req.Date.Month, Day: req.Date.Day, SpecialDay: req.Date.SpecialDay,
		})
	default:
		return 0, errors.New("absolute_day or date is required")
	}
}

func calendarResponseForDay(absoluteDay int64) (calendarConvertResponse, error) {
	date, err := northcalendar.DateFromDay(absoluteDay)
	if err != nil {
		return calendarConvertResponse{}, err
	}
	formatted, err := northcalendar.Format(date)
	if err != nil {
		return calendarConvertResponse{}, err
	}
	weekday, err := northcalendar.WeekdayFor(date)
	if err != nil {
		return calendarConvertResponse{}, err
	}

	view := calendarDateView{Year: date.Year, Day: date.Day, Weekday: nil, Formatted: formatted}
	if weekday != nil {
		view.Weekday = &calendarWeekdayView{Ordinal: weekday.Ordinal, Name: weekday.Name}
	}
	if date.SpecialDay != 0 {
		special, lookupErr := northcalendar.SpecialDayByOrdinal(date.SpecialDay)
		if lookupErr != nil {
			return calendarConvertResponse{}, lookupErr
		}
		view.SpecialDay = &calendarSpecialDayView{
			Ordinal: special.Ordinal, Name: special.Name, AfterMonth: special.AfterMonth, Season: special.Season,
		}
		view.Season = special.Season
	} else {
		month, lookupErr := northcalendar.MonthByOrdinal(date.Month)
		if lookupErr != nil {
			return calendarConvertResponse{}, lookupErr
		}
		view.Month = &calendarMonthView{
			Ordinal: month.Ordinal, Name: month.Name, Genitive: month.Genitive, Season: month.Season,
		}
		view.Season = month.Season
	}

	if view.SpecialDay == nil && view.Month == nil {
		return calendarConvertResponse{}, errors.New("calendar date has neither month nor special day")
	}
	return calendarConvertResponse{AbsoluteDay: strconv.FormatInt(absoluteDay, 10), Date: view}, nil
}
