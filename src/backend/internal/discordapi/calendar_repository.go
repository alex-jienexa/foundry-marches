package discordapi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/alex-jienexa/foundry-marches/internal/calendar"
)

var errCalendarVersionNotFound = errors.New("calendar version is not effective for the requested day")

type calendarQueryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type calendarSnapshot struct {
	ID               string
	Name             string
	YearName         string
	Version          int
	EffectiveFromDay int64
	Sealed           bool
	Engine           *calendar.Engine
}

func loadCalendarSnapshot(ctx context.Context, q calendarQueryer, calendarID string, absoluteDay *int64) (calendarSnapshot, error) {
	var snapshot calendarSnapshot
	var versionID string
	var effectiveFrom int64
	var anchorYear int64
	var anchorMonth, anchorDay, anchorWeekday, daysPerYear int
	var hasYearZero, sealed bool
	err := q.QueryRowContext(ctx, `
SELECT c.name, COALESCE(c.year_name, 'год'),
       cv.id::text, cv.version, cv.effective_from_day, cv.anchor_year,
       cv.anchor_month_ord, cv.anchor_day, cv.anchor_weekday_ord,
       cv.days_per_year, cv.has_year_zero, (cv.sealed_at IS NOT NULL)
  FROM calendars c
  JOIN calendar_versions cv ON cv.calendar_id = c.id
 WHERE c.id = $1
   AND ($2::bigint IS NULL OR cv.effective_from_day <= $2)
 ORDER BY cv.effective_from_day DESC
 LIMIT 1
`, calendarID, nullableCalendarDay(absoluteDay)).Scan(
		&snapshot.Name, &snapshot.YearName, &versionID, &snapshot.Version,
		&effectiveFrom, &anchorYear, &anchorMonth, &anchorDay, &anchorWeekday,
		&daysPerYear, &hasYearZero, &sealed,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return calendarSnapshot{}, errCalendarVersionNotFound
	}
	if err != nil {
		return calendarSnapshot{}, fmt.Errorf("load calendar version: %w", err)
	}
	snapshot.ID = calendarID
	snapshot.EffectiveFromDay = effectiveFrom
	snapshot.Sealed = sealed

	rules := calendar.Rules{
		YearName: snapshot.YearName, HasYearZero: hasYearZero, DaysPerYear: daysPerYear,
		EffectiveFromDay: effectiveFrom, AnchorYear: anchorYear, AnchorMonth: anchorMonth,
		AnchorDay: anchorDay, AnchorWeekday: anchorWeekday,
	}
	rows, err := q.QueryContext(ctx, `
SELECT ord, name, COALESCE(genitive_name, ''), COALESCE(season, ''), days, is_intercalary
  FROM calendar_months WHERE version_id = $1 ORDER BY ord
`, versionID)
	if err != nil {
		return calendarSnapshot{}, fmt.Errorf("load calendar months: %w", err)
	}
	for rows.Next() {
		var m calendar.MonthRule
		if err := rows.Scan(&m.Ordinal, &m.Name, &m.Genitive, &m.Season, &m.Days, &m.Intercalary); err != nil {
			rows.Close()
			return calendarSnapshot{}, err
		}
		rules.Months = append(rules.Months, m)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return calendarSnapshot{}, err
	}
	rows.Close()

	rows, err = q.QueryContext(ctx, `
SELECT ord, name FROM calendar_weekdays WHERE version_id = $1 ORDER BY ord
`, versionID)
	if err != nil {
		return calendarSnapshot{}, fmt.Errorf("load calendar weekdays: %w", err)
	}
	for rows.Next() {
		var w calendar.WeekdayRule
		if err := rows.Scan(&w.Ordinal, &w.Name); err != nil {
			rows.Close()
			return calendarSnapshot{}, err
		}
		rules.Weekdays = append(rules.Weekdays, w)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return calendarSnapshot{}, err
	}
	rows.Close()

	rows, err = q.QueryContext(ctx, `
SELECT ord, name, after_month_ord, day_of_year, COALESCE(season, '')
  FROM calendar_special_days WHERE version_id = $1 ORDER BY ord
`, versionID)
	if err != nil {
		return calendarSnapshot{}, fmt.Errorf("load calendar special days: %w", err)
	}
	for rows.Next() {
		var s calendar.SpecialDayRule
		if err := rows.Scan(&s.Ordinal, &s.Name, &s.AfterMonth, &s.DayOfYear, &s.Season); err != nil {
			rows.Close()
			return calendarSnapshot{}, err
		}
		rules.SpecialDays = append(rules.SpecialDays, s)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return calendarSnapshot{}, err
	}
	rows.Close()

	rows, err = q.QueryContext(ctx, `
SELECT every_n_years, offset_years, month_ord, extra_days
  FROM calendar_leap_rules WHERE version_id = $1 ORDER BY id
`, versionID)
	if err != nil {
		return calendarSnapshot{}, fmt.Errorf("load calendar leap rules: %w", err)
	}
	for rows.Next() {
		var lr calendar.LeapRule
		if err := rows.Scan(&lr.EveryNYears, &lr.OffsetYears, &lr.MonthOrdinal, &lr.ExtraDays); err != nil {
			rows.Close()
			return calendarSnapshot{}, err
		}
		rules.LeapRules = append(rules.LeapRules, lr)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return calendarSnapshot{}, err
	}
	rows.Close()

	engine, err := calendar.NewEngine(rules)
	if err != nil {
		return calendarSnapshot{}, fmt.Errorf("calendar version %d has invalid rules: %w", snapshot.Version, err)
	}
	snapshot.Engine = engine
	return snapshot, nil
}

func nullableCalendarDay(day *int64) any {
	if day == nil {
		return nil
	}
	return *day
}

type primaryCalendarRef struct {
	CampaignID   string
	CampaignName string
	WorldID      string
	WorldSlug    string
	WorldName    string
	CalendarID   string
	CalendarName string
}

func loadActiveCampaignCalendarRef(ctx context.Context, q calendarQueryer, worldSlug string) (primaryCalendarRef, error) {
	var ref primaryCalendarRef
	err := q.QueryRowContext(ctx, `
SELECT campaign.id::text,campaign.name,gw.id::text,gw.slug,gw.name,c.id::text,c.name
  FROM application_state app
  JOIN campaigns campaign ON campaign.id=app.active_campaign_id AND campaign.status='active'
  JOIN campaign_worlds cw ON cw.campaign_id=campaign.id
  JOIN game_worlds gw ON gw.id=cw.world_id
  JOIN calendars c ON c.world_id=gw.id AND c.is_active=true
 WHERE app.singleton_id=1
   AND (($1='' AND cw.is_default) OR ($1<>'' AND gw.slug=$1))
`, worldSlug).Scan(&ref.CampaignID, &ref.CampaignName, &ref.WorldID, &ref.WorldSlug, &ref.WorldName, &ref.CalendarID, &ref.CalendarName)
	if err != nil {
		return primaryCalendarRef{}, err
	}
	return ref, nil
}

func loadPrimaryCalendarRef(ctx context.Context, q calendarQueryer) (primaryCalendarRef, error) {
	return loadActiveCampaignCalendarRef(ctx, q, "")
}
