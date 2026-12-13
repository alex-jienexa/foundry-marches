package calendar

import "testing"

func northRules() Rules {
	months := []MonthRule{
		{1, "Студень", "Студеня", "Зимостояние", 30, false}, {2, "Морозник", "Морозника", "Зимостояние", 30, false},
		{3, "Капельник", "Капельника", "Зимостояние", 30, false}, {4, "Снеготай", "Снеготая", "Пробуждение", 30, false},
		{5, "Зленень", "Злененя", "Пробуждение", 30, false}, {6, "Цветень", "Цветеня", "Пробуждение", 30, false},
		{7, "Светозарь", "Светозаря", "Святолетье", 30, false}, {8, "Златень", "Златеня", "Святолетье", 30, false},
		{9, "Листокраснь", "Листокрасня", "Увяданье", 30, false}, {10, "Листопадь", "Листопада", "Увяданье", 30, false},
		{11, "Ветренник", "Ветренника", "Зимостояние", 30, false}, {12, "Темень", "Темени", "Зимостояние", 30, false},
	}
	weekdays := []WeekdayRule{{1, "Первосвет"}, {2, "Трудень"}, {3, "Среднедень"}, {4, "Сумречник"}, {5, "Покойник"}}
	special := []SpecialDayRule{{1, "День Отчёта", 4, 121, "Пробуждение"}, {2, "День Памяти", 6, 182, "Святолетье"}, {3, "День Даров", 7, 213, "Святолетье"}, {4, "День Тишины", 9, 274, "Увяданье"}, {5, "День Ожидания", 12, 365, "Зимостояние"}}
	return Rules{YearName: "год", DaysPerYear: 365, EffectiveFromDay: 0, AnchorYear: 1, AnchorMonth: 1, AnchorDay: 1, AnchorWeekday: 1, Months: months, Weekdays: weekdays, SpecialDays: special}
}
func TestGenericEnginePreservesNorthCalendar(t *testing.T) {
	e, err := NewEngine(northRules())
	if err != nil {
		t.Fatal(err)
	}
	for day, want := range map[int64]Date{0: {Year: 1, Month: 1, Day: 1}, 871712: {Year: 2389, Month: 4, Day: 3}, 871740: {Year: 2389, SpecialDay: 1}, -1: {Year: -1, SpecialDay: 5}} {
		got, err := e.DateFromDay(day)
		if err != nil {
			t.Fatalf("DateFromDay(%d): %v", day, err)
		}
		if got != want {
			t.Errorf("DateFromDay(%d)=%+v want %+v", day, got, want)
		}
		back, err := e.DayFromDate(got)
		if err != nil || back != day {
			t.Errorf("round trip %d -> %+v -> %d (%v)", day, got, back, err)
		}
	}
	got, err := e.Format(Date{Year: 2389, Month: 4, Day: 3})
	if err != nil || got != "3 Снеготая 2389 года" {
		t.Fatalf("format=%q err=%v", got, err)
	}
	weekday, err := e.WeekdayFor(Date{Year: 2389, Month: 4, Day: 3})
	if err != nil || weekday == nil || weekday.Name != "Среднедень" {
		t.Fatalf("weekday=%+v err=%v", weekday, err)
	}
}
func TestGenericEngineLeapAndIntercalaryMonth(t *testing.T) {
	r := Rules{DaysPerYear: 6, EffectiveFromDay: 0, HasYearZero: true, AnchorYear: 0, AnchorMonth: 1, AnchorDay: 1, AnchorWeekday: 1,
		Months:      []MonthRule{{1, "A", "A", "", 2, false}, {2, "Intercalary", "Intercalary", "", 1, true}, {3, "B", "B", "", 2, false}},
		Weekdays:    []WeekdayRule{{1, "One"}, {2, "Two"}, {3, "Three"}},
		SpecialDays: []SpecialDayRule{{1, "Festival", 3, 6, ""}},
		LeapRules:   []LeapRule{{EveryNYears: 2, OffsetYears: 1, MonthOrdinal: 1, ExtraDays: 1}},
	}
	e, err := NewEngine(r)
	if err != nil {
		t.Fatal(err)
	}
	for day := int64(-30); day < 30; day++ {
		d, err := e.DateFromDay(day)
		if err != nil {
			t.Fatalf("day %d: %v", day, err)
		}
		back, err := e.DayFromDate(d)
		if err != nil || back != day {
			t.Fatalf("roundtrip %d => %+v => %d (%v)", day, d, back, err)
		}
	}
	if _, err := e.DayFromDate(Date{Year: 1, Month: 1, Day: 3}); err != nil {
		t.Fatalf("leap month day should exist: %v", err)
	}
	if w, err := e.WeekdayFor(Date{Year: 0, Month: 2, Day: 1}); err != nil || w != nil {
		t.Fatalf("intercalary weekday=%+v err=%v", w, err)
	}
}
func TestGenericEngineRejectsInvalidRules(t *testing.T) {
	r := northRules()
	r.DaysPerYear = 364
	if _, err := NewEngine(r); err == nil {
		t.Fatal("expected invalid days_per_year to be rejected")
	}
}

func TestGenericEngineUsesAnchorDateAndEffectiveDay(t *testing.T) {
	r := Rules{
		DaysPerYear: 6, EffectiveFromDay: 100, HasYearZero: true,
		AnchorYear: 10, AnchorMonth: 2, AnchorDay: 1, AnchorWeekday: 2,
		Months:      []MonthRule{{Ordinal: 1, Name: "A", Days: 2}, {Ordinal: 2, Name: "B", Days: 3}},
		Weekdays:    []WeekdayRule{{Ordinal: 1, Name: "One"}, {Ordinal: 2, Name: "Two"}, {Ordinal: 3, Name: "Three"}},
		SpecialDays: []SpecialDayRule{{Ordinal: 1, Name: "Festival", AfterMonth: 2, DayOfYear: 6}},
	}
	e, err := NewEngine(r)
	if err != nil {
		t.Fatal(err)
	}
	got, err := e.DayFromDate(Date{Year: 10, Month: 2, Day: 1})
	if err != nil || got != 100 {
		t.Fatalf("anchor date absolute day=%d err=%v, want 100", got, err)
	}
	date, err := e.DateFromDay(100)
	if err != nil || date != (Date{Year: 10, Month: 2, Day: 1}) {
		t.Fatalf("anchor date=%+v err=%v", date, err)
	}
	weekday, err := e.WeekdayFor(date)
	if err != nil || weekday == nil || weekday.Ordinal != 2 {
		t.Fatalf("anchor weekday=%+v err=%v", weekday, err)
	}
}

func TestGenericEngineMatchesNorthDatabaseAnchor(t *testing.T) {
	r := northRules()
	r.EffectiveFromDay = -9223372036854775150
	r.AnchorYear = -25269512429739110

	e, err := NewEngine(r)
	if err != nil {
		t.Fatal(err)
	}

	got, err := e.DateFromDay(871712)
	if err != nil {
		t.Fatal(err)
	}
	want := Date{Year: 2389, Month: 4, Day: 3}
	if got != want {
		t.Fatalf("DateFromDay(871712) = %+v, want %+v", got, want)
	}

	formatted, err := e.Format(Date{Year: 2389, SpecialDay: 1})
	if err != nil {
		t.Fatal(err)
	}
	if formatted != "День Отчёта 2389 года" {
		t.Fatalf("special day format = %q", formatted)
	}
}
