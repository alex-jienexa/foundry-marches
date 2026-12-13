package calendar

import (
	"errors"
	"fmt"
	"math"
)

const (
	DaysPerYear  = int64(365)
	DaysPerMonth = 30
	EpochYear    = int64(1)
)

type Date struct {
	Year       int64
	Month      int
	Day        int
	SpecialDay int
}

type Month struct {
	Ordinal  int
	Name     string
	Genitive string
	Season   string
}

type Weekday struct {
	Ordinal int
	Name    string
}

type SpecialDay struct {
	Ordinal       int
	Name          string
	AfterMonth    int
	Season        string
	DayOfYearZero int
}

type EraMarker struct {
	Name      string
	Year      int64
	Month     int
	Precision string
	Event     string
}

var months = [...]Month{
	{1, "Студень", "Студеня", "Зимостояние"},
	{2, "Морозник", "Морозника", "Зимостояние"},
	{3, "Капельник", "Капельника", "Зимостояние"},
	{4, "Снеготай", "Снеготая", "Пробуждение"},
	{5, "Зленень", "Злененя", "Пробуждение"},
	{6, "Цветень", "Цветеня", "Пробуждение"},
	{7, "Светозарь", "Светозаря", "Святолетье"},
	{8, "Златень", "Златеня", "Святолетье"},
	{9, "Листокраснь", "Листокрасня", "Увяданье"},
	{10, "Листопадь", "Листопада", "Увяданье"},
	{11, "Ветренник", "Ветренника", "Зимостояние"},
	{12, "Темень", "Темени", "Зимостояние"},
}

var weekdays = [...]Weekday{
	{1, "Первосвет"},
	{2, "Трудень"},
	{3, "Среднедень"},
	{4, "Сумречник"},
	{5, "Покойник"},
}

var specialDays = [...]SpecialDay{
	{1, "День Отчёта", 4, "Пробуждение", 120},
	{2, "День Памяти", 6, "Святолетье", 181},
	{3, "День Даров", 7, "Святолетье", 212},
	{4, "День Тишины", 9, "Увяданье", 273},
	{5, "День Ожидания", 12, "Зимостояние", 364},
}

var history = [...]EraMarker{
	{"Исчезновение хвори", -89, 0, "year", "Хворь покинула Северный мир"},
	{"Рассвет", 1, 0, "year", "Начало общевселенского летоисчисления"},
	{"Эра Варяг", 4, 0, "year", "Начало раздробленности варяжских племён"},
	{"Приход Бога-Тирана", 985, 10, "month", "Объединение регионов в Северное королевство"},
	{"Начало глобальной войны", 1365, 3, "month", "Начало войны с Южным Государством"},
	{"Смерть Бога-Тирана", 1983, 1, "month", "Окончание глобальной войны"},
	{"Начало Ренессанса", 1984, 1, "month", "Приход Снежной королевы"},
}

var monthStart = [...]int{0, 30, 60, 90, 121, 151, 182, 213, 243, 274, 304, 334}

// DateFromDay converts an absolute day number to a North calendar date.
// Absolute day 0 is 1 Студень 1 года. There is no year zero.
func DateFromDay(absoluteDay int64) (Date, error) {
	if absoluteDay == math.MinInt64 {
		return Date{}, errors.New("absolute day is outside the supported range")
	}

	year := absoluteDay / DaysPerYear
	if absoluteDay < 0 && absoluteDay%DaysPerYear != 0 {
		year--
	}
	dayOfYear := absoluteDay - year*DaysPerYear
	if year >= 0 {
		year++
	}

	for _, special := range specialDays {
		if dayOfYear == int64(special.DayOfYearZero) {
			return Date{Year: year, SpecialDay: special.Ordinal}, nil
		}
	}
	for i := len(months) - 1; i >= 0; i-- {
		start := int64(monthStart[i])
		if dayOfYear >= start {
			return Date{Year: year, Month: i + 1, Day: int(dayOfYear-start) + 1}, nil
		}
	}
	return Date{}, errors.New("calendar date could not be resolved")
}

// DayFromDate converts a North calendar date to its absolute day number.
func DayFromDate(date Date) (int64, error) {
	if date.Year == 0 {
		return 0, errors.New("year zero does not exist")
	}

	var start int64
	if date.Year > 0 {
		if date.Year-1 > math.MaxInt64/DaysPerYear {
			return 0, errors.New("year is outside the supported range")
		}
		start = (date.Year - 1) * DaysPerYear
	} else {
		if date.Year < math.MinInt64/DaysPerYear+1 {
			return 0, errors.New("year is outside the supported range")
		}
		start = date.Year * DaysPerYear
	}

	var offset int64
	if date.SpecialDay != 0 {
		if date.Month != 0 || date.Day != 0 || date.SpecialDay < 1 || date.SpecialDay > len(specialDays) {
			return 0, errors.New("invalid special-day date")
		}
		offset = int64(specialDays[date.SpecialDay-1].DayOfYearZero)
	} else {
		if date.Month < 1 || date.Month > len(months) || date.Day < 1 || date.Day > DaysPerMonth {
			return 0, errors.New("month or day is outside the North calendar")
		}
		offset = int64(monthStart[date.Month-1] + date.Day - 1)
	}

	if start > math.MaxInt64-offset {
		return 0, errors.New("date is outside the supported absolute-day range")
	}
	return start + offset, nil
}

// WeekdayFor returns nil for special days. Every regular month begins on Первосвет.
func WeekdayFor(date Date) (*Weekday, error) {
	if _, err := DayFromDate(date); err != nil {
		return nil, err
	}
	if date.SpecialDay != 0 {
		return nil, nil
	}
	weekday := weekdays[(date.Day-1)%len(weekdays)]
	return &weekday, nil
}

func MonthByOrdinal(ordinal int) (Month, error) {
	if ordinal < 1 || ordinal > len(months) {
		return Month{}, fmt.Errorf("unknown month ordinal %d", ordinal)
	}
	return months[ordinal-1], nil
}

func SpecialDayByOrdinal(ordinal int) (SpecialDay, error) {
	if ordinal < 1 || ordinal > len(specialDays) {
		return SpecialDay{}, fmt.Errorf("unknown special-day ordinal %d", ordinal)
	}
	return specialDays[ordinal-1], nil
}

func Months() []Month                { return append([]Month(nil), months[:]...) }
func Weekdays() []Weekday            { return append([]Weekday(nil), weekdays[:]...) }
func SpecialDays() []SpecialDay      { return append([]SpecialDay(nil), specialDays[:]...) }
func HistoricalMarkers() []EraMarker { return append([]EraMarker(nil), history[:]...) }

func Format(date Date) (string, error) {
	if _, err := DayFromDate(date); err != nil {
		return "", err
	}
	if date.SpecialDay != 0 {
		return fmt.Sprintf("%s %d года", specialDays[date.SpecialDay-1].Name, date.Year), nil
	}
	return fmt.Sprintf("%d %s %d года", date.Day, months[date.Month-1].Genitive, date.Year), nil
}
