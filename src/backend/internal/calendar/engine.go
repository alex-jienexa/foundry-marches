package calendar

import (
	"errors"
	"fmt"
	"math/big"
	"sort"
)

type MonthRule struct {
	Ordinal     int
	Name        string
	Genitive    string
	Season      string
	Days        int
	Intercalary bool
}

type WeekdayRule struct {
	Ordinal int
	Name    string
}
type SpecialDayRule struct {
	Ordinal    int
	Name       string
	AfterMonth int
	DayOfYear  int
	Season     string
}
type LeapRule struct {
	EveryNYears  int
	OffsetYears  int
	MonthOrdinal int
	ExtraDays    int
}

// Rules is an immutable snapshot of one calendar_versions row and its child rules.
type Rules struct {
	YearName         string
	HasYearZero      bool
	DaysPerYear      int
	EffectiveFromDay int64
	AnchorYear       int64
	AnchorMonth      int
	AnchorDay        int
	AnchorWeekday    int
	Months           []MonthRule
	Weekdays         []WeekdayRule
	SpecialDays      []SpecialDayRule
	LeapRules        []LeapRule
}

type Engine struct {
	rules              Rules
	anchorIndex        *big.Int
	anchorYearStart    *big.Int
	baseRegularDays    int64
	anchorRegularTicks *big.Int
}

func NewEngine(r Rules) (*Engine, error) {
	if r.DaysPerYear <= 0 || len(r.Months) == 0 || len(r.Weekdays) == 0 {
		return nil, errors.New("calendar requires positive days_per_year, months and weekdays")
	}
	if r.AnchorYear == 0 && !r.HasYearZero {
		return nil, errors.New("calendar anchor year zero is not allowed")
	}
	if r.AnchorWeekday < 1 || r.AnchorWeekday > len(r.Weekdays) {
		return nil, errors.New("anchor weekday is outside the calendar week")
	}
	for i, m := range r.Months {
		if m.Ordinal != i+1 || m.Days <= 0 || m.Name == "" {
			return nil, fmt.Errorf("invalid month at ordinal %d", i+1)
		}
	}
	for i, w := range r.Weekdays {
		if w.Ordinal != i+1 || w.Name == "" {
			return nil, fmt.Errorf("invalid weekday at ordinal %d", i+1)
		}
	}
	baseDays, regularDays := 0, int64(0)
	specialPositions := make(map[int]int)
	for _, m := range r.Months {
		if !m.Intercalary {
			regularDays += int64(m.Days)
		}
	}
	for i, s := range r.SpecialDays {
		if s.Ordinal != i+1 || s.Name == "" || s.AfterMonth < 1 || s.AfterMonth > len(r.Months) {
			return nil, fmt.Errorf("invalid special day at ordinal %d", i+1)
		}
	}
	for _, m := range r.Months {
		baseDays += m.Days
		for _, s := range r.SpecialDays {
			if s.AfterMonth == m.Ordinal {
				baseDays++
				specialPositions[s.Ordinal] = baseDays
			}
		}
	}
	for _, s := range r.SpecialDays {
		if s.DayOfYear != specialPositions[s.Ordinal] {
			return nil, fmt.Errorf("special day %d has day_of_year %d, expected %d", s.Ordinal, s.DayOfYear, specialPositions[s.Ordinal])
		}
	}
	if baseDays != r.DaysPerYear {
		return nil, fmt.Errorf("days_per_year is %d, but common-year rules contain %d days", r.DaysPerYear, baseDays)
	}
	for _, lr := range r.LeapRules {
		if lr.EveryNYears <= 0 || lr.ExtraDays <= 0 || lr.MonthOrdinal < 1 || lr.MonthOrdinal > len(r.Months) {
			return nil, errors.New("invalid leap rule")
		}
	}
	e := &Engine{rules: r, anchorIndex: yearIndex(r.AnchorYear, r.HasYearZero), baseRegularDays: regularDays}
	anchorOffset, _, err := e.offsetForDate(Date{Year: r.AnchorYear, Month: r.AnchorMonth, Day: r.AnchorDay})
	if err != nil {
		return nil, fmt.Errorf("invalid calendar anchor date: %w", err)
	}
	if r.Months[r.AnchorMonth-1].Intercalary {
		return nil, errors.New("anchor date cannot be in an intercalary month")
	}
	e.anchorYearStart = new(big.Int).Sub(big.NewInt(r.EffectiveFromDay), big.NewInt(anchorOffset))
	e.anchorRegularTicks = e.regularTicksForDate(Date{Year: r.AnchorYear, Month: r.AnchorMonth, Day: r.AnchorDay})
	return e, nil
}

func yearIndex(year int64, hasZero bool) *big.Int {
	v := big.NewInt(year)
	if !hasZero && year > 0 {
		v.Sub(v, big.NewInt(1))
	}
	return v
}
func yearLabel(index *big.Int, hasZero bool) (int64, error) {
	v := new(big.Int).Set(index)
	if !hasZero && v.Sign() >= 0 {
		v.Add(v, big.NewInt(1))
	}
	if !v.IsInt64() {
		return 0, errors.New("year is outside int64 range")
	}
	return v.Int64(), nil
}
func floorDiv(a, b *big.Int) *big.Int {
	q := new(big.Int)
	rem := new(big.Int)
	q.QuoRem(a, b, rem)
	if rem.Sign() != 0 && a.Sign() < 0 {
		q.Sub(q, big.NewInt(1))
	}
	return q
}
func countCongruent(start, end, offset *big.Int, every int) *big.Int {
	if start.Cmp(end) >= 0 {
		return new(big.Int)
	}
	n := big.NewInt(int64(every))
	off := big.NewInt(int64(offset.Int64()))
	upper := new(big.Int).Sub(end, big.NewInt(1))
	upper.Sub(upper, off)
	lower := new(big.Int).Sub(start, big.NewInt(1))
	lower.Sub(lower, off)
	return new(big.Int).Sub(floorDiv(upper, n), floorDiv(lower, n))
}
func (e *Engine) leapCount(a, b *big.Int, rule LeapRule) *big.Int {
	if a.Cmp(b) == 0 {
		return new(big.Int)
	}
	sign := int64(1)
	lo := new(big.Int).Set(a)
	hi := new(big.Int).Set(b)
	if lo.Cmp(hi) > 0 {
		lo, hi = hi, lo
		sign = -1
	}
	total := new(big.Int)
	offset := big.NewInt(int64(rule.OffsetYears))
	add := func(s, t *big.Int, shift int64) {
		if s.Cmp(t) >= 0 {
			return
		}
		ls := new(big.Int).Add(s, big.NewInt(shift))
		le := new(big.Int).Add(t, big.NewInt(shift))
		total.Add(total, countCongruent(ls, le, offset, rule.EveryNYears))
	}
	if e.rules.HasYearZero {
		add(lo, hi, 0)
	} else {
		zero := new(big.Int)
		if lo.Sign() < 0 {
			end := new(big.Int).Set(hi)
			if end.Sign() > 0 {
				end = zero
			}
			add(lo, end, 0)
		}
		if hi.Sign() > 0 {
			start := new(big.Int).Set(lo)
			if start.Sign() < 0 {
				start = zero
			}
			add(start, hi, 1)
		}
	}
	if sign < 0 {
		total.Neg(total)
	}
	return total
}
func (e *Engine) leapYear(year int64, rule LeapRule) bool {
	d := new(big.Int).Sub(big.NewInt(year), big.NewInt(int64(rule.OffsetYears)))
	rem := new(big.Int).Mod(d, big.NewInt(int64(rule.EveryNYears)))
	return rem.Sign() == 0
}
func (e *Engine) yearStart(index *big.Int) *big.Int {
	delta := new(big.Int).Sub(index, e.anchorIndex)
	out := new(big.Int).Mul(delta, big.NewInt(int64(e.rules.DaysPerYear)))
	out.Add(out, e.anchorYearStart)
	for _, lr := range e.rules.LeapRules {
		count := e.leapCount(e.anchorIndex, index, lr)
		out.Add(out, new(big.Int).Mul(count, big.NewInt(int64(lr.ExtraDays))))
	}
	return out
}
func (e *Engine) yearLength(index *big.Int) (int64, error) {
	year, err := yearLabel(index, e.rules.HasYearZero)
	if err != nil {
		return 0, err
	}
	length := int64(e.rules.DaysPerYear)
	for _, lr := range e.rules.LeapRules {
		if e.leapYear(year, lr) {
			length += int64(lr.ExtraDays)
		}
	}
	return length, nil
}
func (e *Engine) extraDays(month int, year int64) int {
	total := 0
	for _, lr := range e.rules.LeapRules {
		if lr.MonthOrdinal == month && e.leapYear(int64(year), lr) {
			total += lr.ExtraDays
		}
	}
	return total
}
func (e *Engine) offsetForDate(d Date) (int64, bool, error) {
	if d.Year == 0 && !e.rules.HasYearZero {
		return 0, false, errors.New("year zero does not exist")
	}
	if d.SpecialDay != 0 {
		if d.Month != 0 || d.Day != 0 || d.SpecialDay < 1 || d.SpecialDay > len(e.rules.SpecialDays) {
			return 0, false, errors.New("invalid special-day date")
		}
	} else if d.Month < 1 || d.Month > len(e.rules.Months) || d.Day < 1 {
		return 0, false, errors.New("invalid month or day")
	}
	offset := int64(0)
	found := false
	intercalary := false
	for _, m := range e.rules.Months {
		length := m.Days + e.extraDays(m.Ordinal, d.Year)
		if d.SpecialDay == 0 && m.Ordinal == d.Month {
			if d.Day > length {
				return 0, false, errors.New("day exceeds month length")
			}
			return offset + int64(d.Day-1), m.Intercalary, nil
		}
		offset += int64(length)
		for _, s := range e.rules.SpecialDays {
			if s.AfterMonth == m.Ordinal {
				if d.SpecialDay == s.Ordinal {
					found = true
					return offset, false, nil
				}
				offset++
			}
		}
	}
	if found {
		return offset, false, nil
	}
	return 0, intercalary, errors.New("date is not part of this calendar")
}
func (e *Engine) DayFromDate(d Date) (int64, error) {
	offset, _, err := e.offsetForDate(d)
	if err != nil {
		return 0, err
	}
	index := yearIndex(d.Year, e.rules.HasYearZero)
	absolute := new(big.Int).Add(e.yearStart(index), big.NewInt(offset))
	if !absolute.IsInt64() {
		return 0, errors.New("absolute day is outside int64 range")
	}
	return absolute.Int64(), nil
}
func (e *Engine) DateFromDay(day int64) (Date, error) {
	target := big.NewInt(day)
	lo := new(big.Int).SetInt64(-1 << 63)
	hi := new(big.Int).SetInt64(1<<63 - 1)
	for lo.Cmp(hi) < 0 {
		sum := new(big.Int).Add(lo, hi)
		sum.Add(sum, big.NewInt(1))
		mid := floorDiv(sum, big.NewInt(2))
		if e.yearStart(mid).Cmp(target) <= 0 {
			lo = mid
		} else {
			hi.Sub(mid, big.NewInt(1))
		}
	}
	index := lo
	start := e.yearStart(index)
	offsetBig := new(big.Int).Sub(target, start)
	if !offsetBig.IsInt64() {
		return Date{}, errors.New("day offset is outside int64 range")
	}
	offset := offsetBig.Int64()
	length, err := e.yearLength(index)
	if err != nil {
		return Date{}, err
	}
	if offset < 0 || offset >= length {
		return Date{}, errors.New("absolute day is outside the supported calendar range")
	}
	year, err := yearLabel(index, e.rules.HasYearZero)
	if err != nil {
		return Date{}, err
	}
	for _, m := range e.rules.Months {
		monthLength := int64(m.Days + e.extraDays(m.Ordinal, year))
		if offset < monthLength {
			return Date{Year: year, Month: m.Ordinal, Day: int(offset) + 1}, nil
		}
		offset -= monthLength
		for _, s := range e.rules.SpecialDays {
			if s.AfterMonth == m.Ordinal {
				if offset == 0 {
					return Date{Year: year, SpecialDay: s.Ordinal}, nil
				}
				offset--
			}
		}
	}
	return Date{}, errors.New("calendar date could not be resolved")
}
func (e *Engine) regularTicksForDate(d Date) *big.Int {
	index := yearIndex(d.Year, e.rules.HasYearZero)
	ticks := new(big.Int).Mul(index, big.NewInt(e.baseRegularDays))
	for _, lr := range e.rules.LeapRules {
		if !e.rules.Months[lr.MonthOrdinal-1].Intercalary {
			count := e.leapCount(new(big.Int), index, lr)
			ticks.Add(ticks, new(big.Int).Mul(count, big.NewInt(int64(lr.ExtraDays))))
		}
	}
	offset := int64(0)
	for _, m := range e.rules.Months {
		if m.Ordinal == d.Month {
			if !m.Intercalary {
				offset += int64(d.Day - 1)
			}
			break
		}
		if !m.Intercalary {
			offset += int64(m.Days + e.extraDays(m.Ordinal, d.Year))
		}
	}
	return ticks.Add(ticks, big.NewInt(offset))
}
func (e *Engine) WeekdayFor(d Date) (*WeekdayRule, error) {
	if _, err := e.DayFromDate(d); err != nil {
		return nil, err
	}
	if d.SpecialDay != 0 || e.rules.Months[d.Month-1].Intercalary {
		return nil, nil
	}
	ticks := e.regularTicksForDate(d)
	ticks.Sub(ticks, e.anchorRegularTicks)
	ticks.Add(ticks, big.NewInt(int64(e.rules.AnchorWeekday-1)))
	mod := new(big.Int).Mod(ticks, big.NewInt(int64(len(e.rules.Weekdays))))
	ordinal := int(mod.Int64()) + 1
	w := e.rules.Weekdays[ordinal-1]
	return &w, nil
}
func (e *Engine) Format(d Date) (string, error) {
	if _, err := e.DayFromDate(d); err != nil {
		return "", err
	}
	yearName := e.rules.YearName
	if yearName == "" {
		yearName = "года"
	}
	suffix := yearName
	if suffix == "год" {
		suffix = "года"
	}
	if d.SpecialDay != 0 {
		return fmt.Sprintf("%s %d %s", e.rules.SpecialDays[d.SpecialDay-1].Name, d.Year, suffix), nil
	}
	m := e.rules.Months[d.Month-1]
	genitive := m.Genitive
	if genitive == "" {
		genitive = m.Name
	}
	return fmt.Sprintf("%d %s %d %s", d.Day, genitive, d.Year, suffix), nil
}
func (e *Engine) Rules() Rules {
	r := e.rules
	r.Months = append([]MonthRule(nil), r.Months...)
	r.Weekdays = append([]WeekdayRule(nil), r.Weekdays...)
	r.SpecialDays = append([]SpecialDayRule(nil), r.SpecialDays...)
	r.LeapRules = append([]LeapRule(nil), r.LeapRules...)
	return r
}

// Keep deterministic ordering when callers construct rules from unordered sources.
func SortRules(r *Rules) {
	sort.Slice(r.Months, func(i, j int) bool { return r.Months[i].Ordinal < r.Months[j].Ordinal })
	sort.Slice(r.Weekdays, func(i, j int) bool { return r.Weekdays[i].Ordinal < r.Weekdays[j].Ordinal })
	sort.Slice(r.SpecialDays, func(i, j int) bool { return r.SpecialDays[i].Ordinal < r.SpecialDays[j].Ordinal })
}
