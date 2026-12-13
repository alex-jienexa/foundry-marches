package discordapi

import (
	"encoding/json"
	"testing"

	"github.com/alex-jienexa/foundry-marches/internal/calendar"
)

func northEngineForTest(t *testing.T) *calendar.Engine {
	t.Helper()
	months := []calendar.MonthRule{
		{Ordinal: 1, Name: "Студень", Genitive: "Студеня", Season: "Зимостояние", Days: 30},
		{Ordinal: 2, Name: "Морозник", Genitive: "Морозника", Season: "Зимостояние", Days: 30},
		{Ordinal: 3, Name: "Капельник", Genitive: "Капельника", Season: "Зимостояние", Days: 30},
		{Ordinal: 4, Name: "Снеготай", Genitive: "Снеготая", Season: "Пробуждение", Days: 30},
		{Ordinal: 5, Name: "Зленень", Genitive: "Злененя", Season: "Пробуждение", Days: 30},
		{Ordinal: 6, Name: "Цветень", Genitive: "Цветеня", Season: "Пробуждение", Days: 30},
		{Ordinal: 7, Name: "Светозарь", Genitive: "Светозаря", Season: "Святолетье", Days: 30},
		{Ordinal: 8, Name: "Златень", Genitive: "Златеня", Season: "Святолетье", Days: 30},
		{Ordinal: 9, Name: "Листокраснь", Genitive: "Листокрасня", Season: "Увяданье", Days: 30},
		{Ordinal: 10, Name: "Листопадь", Genitive: "Листопада", Season: "Увяданье", Days: 30},
		{Ordinal: 11, Name: "Ветренник", Genitive: "Ветренника", Season: "Зимостояние", Days: 30},
		{Ordinal: 12, Name: "Темень", Genitive: "Темени", Season: "Зимостояние", Days: 30},
	}
	weekdays := []calendar.WeekdayRule{{Ordinal: 1, Name: "Первосвет"}, {Ordinal: 2, Name: "Трудень"}, {Ordinal: 3, Name: "Среднедень"}, {Ordinal: 4, Name: "Сумречник"}, {Ordinal: 5, Name: "Покойник"}}
	special := []calendar.SpecialDayRule{
		{Ordinal: 1, Name: "День Отчёта", AfterMonth: 4, DayOfYear: 121, Season: "Пробуждение"},
		{Ordinal: 2, Name: "День Памяти", AfterMonth: 6, DayOfYear: 182, Season: "Святолетье"},
		{Ordinal: 3, Name: "День Даров", AfterMonth: 7, DayOfYear: 213, Season: "Святолетье"},
		{Ordinal: 4, Name: "День Тишины", AfterMonth: 9, DayOfYear: 274, Season: "Увяданье"},
		{Ordinal: 5, Name: "День Ожидания", AfterMonth: 12, DayOfYear: 365, Season: "Зимостояние"},
	}
	e, err := calendar.NewEngine(calendar.Rules{YearName: "год", DaysPerYear: 365, EffectiveFromDay: 0, AnchorYear: 1, AnchorMonth: 1, AnchorDay: 1, AnchorWeekday: 1, Months: months, Weekdays: weekdays, SpecialDays: special})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestCalendarResponseForCurrentNorthDate(t *testing.T) {
	got, err := calendarResponseForEngine(871712, northEngineForTest(t))
	if err != nil {
		t.Fatal(err)
	}
	if got.AbsoluteDay != "871712" || got.Date.Formatted != "3 Снеготая 2389 года" {
		t.Fatalf("unexpected current date response: %+v", got)
	}
	if got.Date.Month == nil || got.Date.Month.Name != "Снеготай" {
		t.Fatalf("month=%+v, want Снеготай", got.Date.Month)
	}
	if got.Date.Weekday == nil || got.Date.Weekday.Name != "Среднедень" {
		t.Fatalf("weekday=%+v, want Среднедень", got.Date.Weekday)
	}
	if got.Date.Season != "Пробуждение" || got.Date.SpecialDay != nil {
		t.Fatalf("unexpected season/special day: %+v", got.Date)
	}
}
func TestCalendarResponseForSpecialDay(t *testing.T) {
	got, err := calendarResponseForEngine(871740, northEngineForTest(t))
	if err != nil {
		t.Fatal(err)
	}
	if got.Date.SpecialDay == nil || got.Date.SpecialDay.Name != "День Отчёта" {
		t.Fatalf("special day=%+v, want День Отчёта", got.Date.SpecialDay)
	}
	if got.Date.Weekday != nil || got.Date.Month != nil {
		t.Fatalf("special day must not have month or weekday: %+v", got.Date)
	}
	if got.Date.Season != "Пробуждение" {
		t.Fatalf("season=%q, want Пробуждение", got.Date.Season)
	}
}
func TestCalendarResponseUsesStringForAbsoluteDay(t *testing.T) {
	got, err := calendarResponseForEngine(871712, northEngineForTest(t))
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(encoded, &payload); err != nil {
		t.Fatal(err)
	}
	if value, ok := payload["absolute_day"].(string); !ok || value != "871712" {
		t.Fatalf("absolute_day=%#v, want string 871712", payload["absolute_day"])
	}
}
func TestResolveCalendarInput(t *testing.T) {
	engine := northEngineForTest(t)
	for _, test := range []struct {
		name    string
		request calendarConvertRequest
		want    int64
		wantErr bool
	}{
		{name: "absolute day", request: calendarConvertRequest{AbsoluteDay: "871712"}, want: 871712},
		{name: "date", request: calendarConvertRequest{Date: &calendarDateInput{Year: 1, Month: 1, Day: 1}}, want: 0},
		{name: "special day", request: calendarConvertRequest{Date: &calendarDateInput{Year: 1, SpecialDay: 1}}, want: 120},
		{name: "both inputs", request: calendarConvertRequest{AbsoluteDay: "0", Date: &calendarDateInput{Year: 1, Month: 1, Day: 1}}, wantErr: true},
		{name: "missing input", request: calendarConvertRequest{}, wantErr: true},
		{name: "invalid absolute day", request: calendarConvertRequest{AbsoluteDay: "not-a-number"}, wantErr: true},
		{name: "invalid date", request: calendarConvertRequest{Date: &calendarDateInput{Year: 0, Month: 1, Day: 1}}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := resolveCalendarInput(test.request, engine)
			if (err != nil) != test.wantErr {
				t.Fatalf("error=%v wantErr=%v", err, test.wantErr)
			}
			if err == nil && got != test.want {
				t.Fatalf("got=%d want=%d", got, test.want)
			}
		})
	}
}
