package discordapi

import (
	"encoding/json"
	"testing"
)

func TestCalendarResponseForCurrentNorthDate(t *testing.T) {
	got, err := calendarResponseForDay(871712)
	if err != nil {
		t.Fatal(err)
	}
	if got.AbsoluteDay != "871712" || got.Date.Formatted != "3 Снеготая 2389 года" {
		t.Fatalf("unexpected current date response: %+v", got)
	}
	if got.Date.Month == nil || got.Date.Month.Name != "Снеготай" {
		t.Fatalf("month = %+v, want Снеготай", got.Date.Month)
	}
	if got.Date.Weekday == nil || got.Date.Weekday.Name != "Среднедень" {
		t.Fatalf("weekday = %+v, want Среднедень", got.Date.Weekday)
	}
	if got.Date.Season != "Пробуждение" || got.Date.SpecialDay != nil {
		t.Fatalf("unexpected season/special day: %+v", got.Date)
	}
}

func TestCalendarResponseForSpecialDay(t *testing.T) {
	got, err := calendarResponseForDay(871740)
	if err != nil {
		t.Fatal(err)
	}
	if got.Date.SpecialDay == nil || got.Date.SpecialDay.Name != "День Отчёта" {
		t.Fatalf("special day = %+v, want День Отчёта", got.Date.SpecialDay)
	}
	if got.Date.Weekday != nil || got.Date.Month != nil {
		t.Fatalf("intercalary day must not have month or weekday: %+v", got.Date)
	}
	if got.Date.Season != "Пробуждение" {
		t.Fatalf("season = %q, want Пробуждение", got.Date.Season)
	}
}

func TestCalendarResponseUsesStringForAbsoluteDay(t *testing.T) {
	got, err := calendarResponseForDay(871712)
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
		t.Fatalf("absolute_day JSON value = %#v, want string 871712", payload["absolute_day"])
	}
}

func TestResolveCalendarInput(t *testing.T) {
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
			got, err := resolveCalendarInput(test.request)
			if (err != nil) != test.wantErr {
				t.Fatalf("resolveCalendarInput() error = %v, wantErr %v", err, test.wantErr)
			}
			if err == nil && got != test.want {
				t.Fatalf("resolveCalendarInput() = %d, want %d", got, test.want)
			}
		})
	}
}
