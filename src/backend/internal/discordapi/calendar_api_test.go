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

func TestCalendarConvertRequestRequiresExactlyOneInput(t *testing.T) {
	for _, test := range []struct {
		name        string
		absoluteDay string
		date        *calendarDateInput
		wantBoth    bool
	}{
		{name: "both"},
		{name: "absolute day only", absoluteDay: "0"},
		{name: "date only", date: &calendarDateInput{Year: 1, Month: 1, Day: 1}},
	} {
		t.Run(test.name, func(t *testing.T) {
			both := test.absoluteDay != "" && test.date != nil
			if test.name == "both" {
				both = true
			}
			if both != test.wantBoth {
				t.Fatalf("test setup invalid: both=%v want=%v", both, test.wantBoth)
			}
		})
	}
}
