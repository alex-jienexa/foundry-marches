package calendar

import "testing"

func TestYearOneLayoutAndSpecialDays(t *testing.T) {
	cases := []struct {
		day  int64
		want Date
	}{
		{0, Date{Year: 1, Month: 1, Day: 1}},
		{29, Date{Year: 1, Month: 1, Day: 30}},
		{30, Date{Year: 1, Month: 2, Day: 1}},
		{90, Date{Year: 1, Month: 4, Day: 1}},
		{119, Date{Year: 1, Month: 4, Day: 30}},
		{120, Date{Year: 1, SpecialDay: 1}},
		{121, Date{Year: 1, Month: 5, Day: 1}},
		{181, Date{Year: 1, SpecialDay: 2}},
		{212, Date{Year: 1, SpecialDay: 3}},
		{273, Date{Year: 1, SpecialDay: 4}},
		{334, Date{Year: 1, Month: 12, Day: 1}},
		{363, Date{Year: 1, Month: 12, Day: 30}},
		{364, Date{Year: 1, SpecialDay: 5}},
		{365, Date{Year: 2, Month: 1, Day: 1}},
	}
	for _, tc := range cases {
		got, err := DateFromDay(tc.day)
		if err != nil || got != tc.want {
			t.Fatalf("DateFromDay(%d) = %+v, %v; want %+v", tc.day, got, err, tc.want)
		}
		back, err := DayFromDate(got)
		if err != nil || back != tc.day {
			t.Fatalf("round trip %d -> %d, %v", tc.day, back, err)
		}
	}
}

func TestNoYearZeroAndNegativeYears(t *testing.T) {
	cases := []struct{ day, year int64 }{
		{-1, -1}, {-365, -1}, {-366, -2}, {-89 * DaysPerYear, -89}, {0, 1},
	}
	for _, tc := range cases {
		got, err := DateFromDay(tc.day)
		if err != nil || got.Year != tc.year {
			t.Fatalf("day %d year = %d, err = %v; want %d", tc.day, got.Year, err, tc.year)
		}
		back, err := DayFromDate(got)
		if err != nil || back != tc.day {
			t.Fatalf("round trip %d -> %d, %v", tc.day, back, err)
		}
	}
	if _, err := DayFromDate(Date{Year: 0, Month: 1, Day: 1}); err == nil {
		t.Fatal("year zero must be rejected")
	}
}

func TestEveryMonthStartsOnFirstWeekday(t *testing.T) {
	for month := 1; month <= 12; month++ {
		weekday, err := WeekdayFor(Date{Year: 2389, Month: month, Day: 1})
		if err != nil || weekday == nil || weekday.Name != "Первосвет" {
			t.Fatalf("month %d weekday = %+v, err = %v", month, weekday, err)
		}
	}
	weekday, err := WeekdayFor(Date{Year: 2389, SpecialDay: 1})
	if err != nil || weekday != nil {
		t.Fatalf("special day has weekday %+v, err = %v", weekday, err)
	}
}

func TestCurrentDateAndRussianGenitive(t *testing.T) {
	date := Date{Year: 2389, Month: 4, Day: 3}
	day, err := DayFromDate(date)
	if err != nil {
		t.Fatal(err)
	}
	got, err := DateFromDay(day)
	if err != nil || got != date {
		t.Fatalf("round trip = %+v, err = %v", got, err)
	}
	formatted, err := Format(date)
	if err != nil || formatted != "3 Снеготая 2389 года" {
		t.Fatalf("Format = %q, err = %v", formatted, err)
	}
}

func TestFormatSpecialDay(t *testing.T) {
	got, err := Format(Date{Year: 2389, SpecialDay: 1})
	if err != nil || got != "День Отчёта 2389 года" {
		t.Fatalf("Format = %q, err = %v", got, err)
	}
}

func TestDateRangeOverflowIsRejected(t *testing.T) {
	if _, err := DayFromDate(Date{Year: int64(^uint64(0) >> 1), Month: 12, Day: 30}); err == nil {
		t.Fatal("out-of-range year must be rejected")
	}
}

func TestNegativeDateRangeUnderflowIsRejected(t *testing.T) {
	year := int64(-9223372036854775808 / 365)
	if _, err := DayFromDate(Date{Year: year, Month: 1, Day: 1}); err == nil {
		t.Fatal("underflowing negative year must be rejected")
	}
}
