// Package calendar implements the North calendar's deterministic date arithmetic.
package calendar

import (
	"errors"
	"fmt"
	"math"
)

const (
	DaysPerYear = int64(365)
	DaysPerMonth = 30
	EpochYear = int64(1)
)

type Date struct {
	Year       int64
	Month      int
	Day        int
	SpecialDay int
}

type Month struct { Ordinal int; Name, Season string }
type Weekday struct { Ordinal int; Name string }
type SpecialDay struct {
	Ordinal int
	Name string
	AfterMonth int
	Season string
	DayOfYearZero int
}
type EraMarker struct {
	Name string
	Year int64
	Month int
	Precision string
	Event string
}

var months = [...]Month{
	{1,"Студень","Зимостояние"},{2,"Морозник","Зимостояние"},{3,"Капельник","Зимостояние"},
	{4,"Снеготай","Пробуждение"},{5,"Зленень","Пробуждение"},{6,"Цветень","Пробуждение"},
	{7,"Светозарь","Святолетье"},{8,"Златень","Святолетье"},
	{9,"Листокраснь","Увяданье"},{10,"Листопадь","Увяданье"},
	{11,"Ветренник","Зимостояние"},{12,"Темень","Зимостояние"},
}
var weekdays = [...]Weekday{
	{1,"Первосвет"},{2,"Трудень"},{3,"Среднедень"},{4,"Сумречник"},{5,"Покойник"},
}
var specialDays = [...]SpecialDay{
	{1,"День Отчёта",4,"Пробуждение",120},
	{2,"День Памяти",6,"Святолетье",181},
	{3,"День Даров",7,"Святолетье",212},
	{4,"День Тишины",9,"Увяданье",273},
	{5,"День Ожидания",12,"Зимостояние",364},
}
var history = [...]EraMarker{
	{"Эра Варяг",4,1,"year","Начало раздробленности варяжских племён"},
	{"Правление Бога-Тирана",985,10,"month","Приход Бога-Тирана и объединение Северного королевства"},
	{"Глобальная война",1365,3,"month","Начало войны с Южным Государством"},
	{"Смерть Бога-Тирана",1983,1,"month","Окончание глобальной войны"},
	{"Ренессанс",1984,1,"month","Приход Снежной королевы"},
}
var monthStart = [...]int{0,30,60,90,121,151,182,213,243,274,304,334}
var monthGenitive = [...]string{"Студеня","Морозника","Капельника","Снеготая","Злененя","Цветеня","Светозаря","Златеня","Листокрасня","Листопада","Ветренника","Темени"}

func DateFromDay(absoluteDay int64) (Date,error) {
	if absoluteDay == math.MinInt64 { return Date{},errors.New("absolute day is outside the supported range") }
	year := absoluteDay / DaysPerYear
	if absoluteDay < 0 && absoluteDay%DaysPerYear != 0 { year-- }
	dayOfYear := absoluteDay - year*DaysPerYear
	if year >= 0 { year++ }
	for _, special := range specialDays {
		if dayOfYear == int64(special.DayOfYearZero) { return Date{Year:year,SpecialDay:special.Ordinal},nil }
	}
	for i:=len(months)-1;i>=0;i-- {
		start:=int64(monthStart[i])
		if dayOfYear>=start { return Date{Year:year,Month:i+1,Day:int(dayOfYear-start)+1},nil }
	}
	return Date{},errors.New("calendar date could not be resolved")
}

func DayFromDate(date Date) (int64,error) {
	if date.Year==0 { return 0,errors.New("year zero does not exist") }
	var start int64
	if date.Year>0 {
		if date.Year-1 > math.MaxInt64/DaysPerYear { return 0,errors.New("year is outside the supported range") }
		start=(date.Year-1)*DaysPerYear
	} else {
		if date.Year < math.MinInt64/DaysPerYear+1 { return 0,errors.New("year is outside the supported range") }
		start=date.Year*DaysPerYear
	}
	var offset int64
	if date.SpecialDay!=0 {
		if date.Month!=0 || date.Day!=0 || date.SpecialDay<1 || date.SpecialDay>len(specialDays) { return 0,errors.New("invalid special-day date") }
		offset=int64(specialDays[date.SpecialDay-1].DayOfYearZero)
	} else {
		if date.Month<1 || date.Month>len(months) || date.Day<1 || date.Day>DaysPerMonth { return 0,errors.New("month or day is outside the North calendar") }
		offset=int64(monthStart[date.Month-1]+date.Day-1)
	}
	if start > math.MaxInt64-offset { return 0,errors.New("date is outside the supported absolute-day range") }
	return start+offset,nil
}
func WeekdayFor(date Date) (*Weekday,error) {
	if _,err:=DayFromDate(date);err!=nil { return nil,err }
	if date.SpecialDay!=0 { return nil,nil }
	weekday:=weekdays[(date.Day-1)%len(weekdays)]
	return &weekday,nil
}
func MonthByOrdinal(n int)(Month,error) {
	if n<1||n>len(months){return Month{},fmt.Errorf("unknown month ordinal %d",n)}
	return months[n-1],nil
}
func SpecialDayByOrdinal(n int)(SpecialDay,error) {
	if n<1||n>len(specialDays){return SpecialDay{},fmt.Errorf("unknown special-day ordinal %d",n)}
	return specialDays[n-1],nil
}
func Months()[]Month{return append([]Month(nil),months[:]...)}
func Weekdays()[]Weekday{return append([]Weekday(nil),weekdays[:]...)}
func SpecialDays()[]SpecialDay{return append([]SpecialDay(nil),specialDays[:]...)}
func HistoricalMarkers()[]EraMarker{return append([]EraMarker(nil),history[:]...)}
func Format(date Date)(string,error) {
	if _,err:=DayFromDate(date);err!=nil{return "",err}
	if date.SpecialDay!=0{return fmt.Sprintf("%s %d года",specialDays[date.SpecialDay-1].Name,date.Year),nil}
	return fmt.Sprintf("%d %s %d года",date.Day,monthGenitive[date.Month-1],date.Year),nil
}
