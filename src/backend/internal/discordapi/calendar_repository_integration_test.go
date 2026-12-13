package discordapi

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/lib/pq"

	"github.com/alex-jienexa/foundry-marches/internal/calendar"
)

func openCalendarRepositoryIntegrationDB(t *testing.T) *sql.DB {
	t.Helper()

	dsn := strings.TrimSpace(os.Getenv("FOUNDRY_TEST_DATABASE_URL"))
	if dsn == "" {
		t.Skip("set FOUNDRY_TEST_DATABASE_URL to an isolated PostgreSQL *_test database")
	}
	parsed, err := url.Parse(dsn)
	if err != nil || (parsed.Scheme != "postgres" && parsed.Scheme != "postgresql") {
		t.Fatal("FOUNDRY_TEST_DATABASE_URL must be a postgres:// URL")
	}
	databaseName := strings.TrimPrefix(parsed.Path, "/")
	if !strings.HasSuffix(databaseName, "_test") {
		t.Fatalf("refusing integration tests against database %q: database name must end in _test", databaseName)
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("open PostgreSQL test database: %v", err)
	}
	db.SetMaxOpenConns(4)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		t.Fatalf("connect to PostgreSQL test database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func calendarRepositoryTestUUID(t *testing.T) string {
	t.Helper()
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		t.Fatalf("generate calendar fixture UUID: %v", err)
	}
	encoded := hex.EncodeToString(raw[:])
	return fmt.Sprintf("%s-%s-%s-%s-%s", encoded[0:8], encoded[8:12], encoded[12:16], encoded[16:20], encoded[20:32])
}

func TestCalendarRepositoryPostgresIntegrationLoadsAlternativeCalendar(t *testing.T) {
	db := openCalendarRepositoryIntegrationDB(t)
	ctx := context.Background()

	var worldID string
	if err := db.QueryRowContext(ctx, "SELECT id::text FROM game_worlds WHERE is_primary = true").Scan(&worldID); err != nil {
		t.Fatalf("load primary game world: %v", err)
	}

	calendarID := calendarRepositoryTestUUID(t)
	versionID := calendarRepositoryTestUUID(t)
	effectiveFrom := int64(1_000_000)
	_, err := db.ExecContext(ctx, `
INSERT INTO calendars (id, world_id, name, year_name, epoch_name, is_active)
VALUES ($1, $2, 'Integration calendar', 'год', 'Epoch', false)
`, calendarID, worldID)
	if err != nil {
		t.Fatalf("insert alternative calendar: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), "DELETE FROM calendars WHERE id = $1", calendarID)
	})

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin calendar fixture transaction: %v", err)
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(ctx, `
INSERT INTO calendar_versions (
	id, calendar_id, version, effective_from_day, anchor_year,
	anchor_month_ord, anchor_day, anchor_weekday_ord, days_per_year, has_year_zero
)
VALUES ($1, $2, 1, $3, 0, 1, 1, 1, 6, true)
`, versionID, calendarID, effectiveFrom)
	if err != nil {
		t.Fatalf("insert alternative calendar version: %v", err)
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO calendar_months (version_id, ord, name, days, is_intercalary, genitive_name, season)
VALUES
	($1, 1, 'Alpha', 2, false, 'Alpha', 'First season'),
	($1, 2, 'Intercalary', 1, true, 'Intercalary', 'Between'),
	($1, 3, 'Beta', 2, false, NULL, 'Second season')
`, versionID)
	if err != nil {
		t.Fatalf("insert alternative calendar months: %v", err)
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO calendar_weekdays (version_id, ord, name)
VALUES ($1, 1, 'One'), ($1, 2, 'Two'), ($1, 3, 'Three')
`, versionID)
	if err != nil {
		t.Fatalf("insert alternative calendar weekdays: %v", err)
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO calendar_special_days (version_id, ord, name, after_month_ord, day_of_year, season)
VALUES ($1, 1, 'Festival', 3, 6, 'Festival season')
`, versionID)
	if err != nil {
		t.Fatalf("insert alternative calendar special day: %v", err)
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO calendar_leap_rules (version_id, every_n_years, offset_years, month_ord, extra_days)
VALUES ($1, 2, 1, 1, 1)
`, versionID)
	if err != nil {
		t.Fatalf("insert alternative calendar leap rule: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit alternative calendar fixture: %v", err)
	}

	snapshot, err := loadCalendarSnapshot(ctx, db, calendarID, &effectiveFrom)
	if err != nil {
		t.Fatalf("load alternative calendar snapshot: %v", err)
	}
	if snapshot.Version != 1 || snapshot.Sealed {
		t.Fatalf("unexpected calendar snapshot metadata: version=%d sealed=%v", snapshot.Version, snapshot.Sealed)
	}

	anchor, err := snapshot.Engine.DateFromDay(effectiveFrom)
	if err != nil {
		t.Fatalf("convert anchor day: %v", err)
	}
	if anchor != (calendar.Date{Year: 0, Month: 1, Day: 1}) {
		t.Fatalf("anchor date = %+v, want year 0 month 1 day 1", anchor)
	}

	leapDate := calendar.Date{Year: 1, Month: 1, Day: 3}
	leapDay, err := snapshot.Engine.DayFromDate(leapDate)
	if err != nil {
		t.Fatalf("convert leap-month date: %v", err)
	}
	if leapDay != effectiveFrom+8 {
		t.Fatalf("leap-month absolute day = %d, want %d", leapDay, effectiveFrom+8)
	}
	roundTrip, err := snapshot.Engine.DateFromDay(leapDay)
	if err != nil || roundTrip != leapDate {
		t.Fatalf("leap-month round trip = %+v, err=%v", roundTrip, err)
	}

	specialDate := calendar.Date{Year: 1, SpecialDay: 1}
	specialDay, err := snapshot.Engine.DayFromDate(specialDate)
	if err != nil {
		t.Fatalf("convert special day: %v", err)
	}
	if specialDay != effectiveFrom+12 {
		t.Fatalf("special day absolute day = %d, want %d", specialDay, effectiveFrom+12)
	}
	resolvedSpecial, err := snapshot.Engine.DateFromDay(specialDay)
	if err != nil || resolvedSpecial != specialDate {
		t.Fatalf("special day round trip = %+v, err=%v", resolvedSpecial, err)
	}

	intercalaryWeekday, err := snapshot.Engine.WeekdayFor(calendar.Date{Year: 1, Month: 2, Day: 1})
	if err != nil || intercalaryWeekday != nil {
		t.Fatalf("intercalary weekday = %+v, err=%v; want nil", intercalaryWeekday, err)
	}
	regularWeekday, err := snapshot.Engine.WeekdayFor(calendar.Date{Year: 1, Month: 3, Day: 1})
	if err != nil || regularWeekday == nil || regularWeekday.Ordinal != 2 {
		t.Fatalf("weekday after intercalary month = %+v, err=%v; want ordinal 2", regularWeekday, err)
	}

	intercalaryView, err := calendarResponseForEngine(effectiveFrom+9, snapshot.Engine)
	if err != nil || intercalaryView.Date.Month == nil || !intercalaryView.Date.Month.IsIntercalary || intercalaryView.Date.Weekday != nil {
		t.Fatalf("intercalary date view = %+v, err=%v", intercalaryView.Date, err)
	}
	legacyGenitiveView, err := calendarResponseForEngine(effectiveFrom+10, snapshot.Engine)
	if err != nil || legacyGenitiveView.Date.Month == nil || legacyGenitiveView.Date.Month.Genitive != "Beta" {
		t.Fatalf("fallback genitive date view = %+v, err=%v", legacyGenitiveView.Date, err)
	}

	for day := effectiveFrom; day < effectiveFrom+20; day++ {
		date, err := snapshot.Engine.DateFromDay(day)
		if err != nil {
			t.Fatalf("DateFromDay(%d): %v", day, err)
		}
		back, err := snapshot.Engine.DayFromDate(date)
		if err != nil || back != day {
			t.Fatalf("round trip %d -> %+v -> %d, err=%v", day, date, back, err)
		}
	}
}
