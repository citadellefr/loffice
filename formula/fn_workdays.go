package formula

import (
	"math"
	"slices"
	"sort"
	"strings"
)

func init() {
	add(map[string]*function{
		"NETWORKDAYS":      workFunction(false, (*Context).serialOf, networkDays),
		"NETWORKDAYS.INTL": workFunction(true, (*Context).serialOf, networkDays),
		"WORKDAY":          workFunction(false, (*Context).number, workDay),
		"WORKDAY.INTL":     workFunction(true, (*Context).number, workDay),
	})
}

// lastDay is the serial number of the 31st of December 9999.
const lastDay = 2958465

// workFunction is WORKDAY, NETWORKDAYS or their .INTL variant, which takes a
// weekend third. They give a result for each value of their arguments but
// the holidays, the last one, read once for all. second reads the second
// argument and f is given it with the first.
func workFunction(intl bool, second func(*Context, Value) (float64, *Value), f func(w workWeek, a, b float64) Value) *function {
	at := 2 // where the holidays are
	if intl {
		at = 3
	}
	return &function{min: 2, max: at + 1, prepare: func(c *Context, v []Value) func(v []Value) Value {
		var holidays [7][]int
		var bad *Value
		if len(v) > at {
			holidays, bad = c.holidays(v[at])
		}
		return func(v []Value) Value {
			a, err := c.serialOf(v[0])
			if err != nil {
				return *err
			}
			b, err := second(c, v[1])
			if err != nil {
				return *err
			}
			weekend := Value{}
			if intl && len(v) > 2 {
				weekend = v[2]
			}
			off, err := c.weekend(weekend)
			if err != nil {
				return *err
			}
			if bad != nil {
				return *bad
			}
			return f(workWeek{c, off, &holidays}, math.Floor(a), b)
		}
	}}
}

// networkDays is the number of working days from a to b, negative when b
// comes first.
func networkDays(w workWeek, a, b float64) Value {
	b = math.Floor(b)
	sign := 1
	if a > b {
		a, b, sign = b, a, -1
	}
	return Num(float64(sign * w.count(int(a), int(b))))
}

// workDay is the k-th working day after a, or before it when k is negative.
func workDay(w workWeek, a, k float64) Value {
	k = math.Trunc(k)
	d := int(a)
	switch {
	case k == 0:
		return Num(a)
	case math.Abs(k) > lastDay:
		return ErrNum
	case k > 0:
		i := sort.Search(lastDay-d, func(i int) bool { return w.count(d+1, d+1+i) >= int(k) })
		if i == lastDay-d {
			return ErrNum
		}
		return Num(float64(d + 1 + i))
	}
	i := sort.Search(d, func(i int) bool { return w.count(d-1-i, d-1) >= int(-k) })
	if i == d {
		return ErrNum
	}
	return Num(float64(d - 1 - i))
}

// workWeek tells the days worked: the days of the week off, from Sunday, and
// the holidays, apart by day of the week and in order.
type workWeek struct {
	c        *Context
	off      [7]bool
	holidays *[7][]int
}

// count is the number of working days from a to b, both included, in a time
// that does not grow with their distance.
func (w workWeek) count(a, b int) int {
	// The 29th of February 1900 that never was breaks the run of the weeks.
	if a < 60 && b >= 60 {
		return w.count(a, 59) + w.count(60, b)
	}
	weeks, n := (b-a+1)/7, 0
	for day, off := range w.off {
		if off {
			continue
		}
		from, _ := slices.BinarySearch(w.holidays[day], a)
		to, _ := slices.BinarySearch(w.holidays[day], b+1)
		n += weeks - (to - from)
	}
	for d := a + weeks*7; d <= b; d++ {
		if !w.off[w.c.weekday(float64(d))] {
			n++
		}
	}
	return n
}

// holidays is the dates a value holds, apart by day of the week, in order and
// once each.
func (c *Context) holidays(v Value) ([7][]int, *Value) {
	var out [7][]int
	var err *Value
	c.eachOf(v, func(v Value, _ bool) bool {
		switch v.Type {
		case TypeError:
			found := v
			err = &found
			return false
		case TypeNumber:
			if d := math.Floor(v.Num); d >= 0 && d <= lastDay {
				day := c.weekday(d)
				out[day] = append(out[day], int(d))
			}
		}
		return true
	})
	for day := range out {
		slices.Sort(out[day])
		out[day] = slices.Compact(out[day])
	}
	return out, err
}

// weekend is the days of the week a weekend argument makes days off: a
// number naming two days or one, or seven digits from Monday, 1 for a day
// off. A blank is Saturday and Sunday.
func (c *Context) weekend(v Value) ([7]bool, *Value) {
	var off [7]bool
	if v.Type == TypeText && len(v.Str) == 7 && onlyDigits(v.Str, "01") {
		for i, r := range v.Str {
			off[(i+1)%7] = r == '1'
		}
		if v.Str == "1111111" {
			return off, &ErrValue
		}
		return off, nil
	}
	code := 1.0
	if v.Type != TypeBlank {
		var err *Value
		if code, err = c.number(v); err != nil {
			return off, err
		}
	}
	switch code = math.Trunc(code); {
	case code >= 1 && code <= 7:
		off[(int(code)+5)%7], off[(int(code)+6)%7] = true, true
	case code >= 11 && code <= 17:
		off[int(code)-11] = true
	default:
		return off, &ErrNum
	}
	return off, nil
}

// onlyDigits tells whether s is made of the digits given.
func onlyDigits(s, digits string) bool {
	for _, r := range s {
		if !strings.ContainsRune(digits, r) {
			return false
		}
	}
	return true
}
