package formula

import (
	"math/rand/v2"
	"testing"
	"time"
)

// The longest security: quarterly, from 1900 to 9999.
var longSecurities = []struct {
	f    string
	want float64
}{
	{"ACCRINT(1,2,2958465,0.1,1000,4)", 810000},
	{"COUPNUM(1,2958465,4)", 32400},
	{"PRICE(1,2958465,0.1,0.1,100,4)", 99.99966222},
	{"YIELD(1,2958465,0.1,90,100,4)", 0.1111106486},
	{"DURATION(1,2958465,0.1,0.1,4)", 10.24722222},
}

// A single result is computed, however long the security, and MAP over it
// stops the formula, or gives every value, within a minute.
func TestCouponsCounted(t *testing.T) {
	if testing.Short() {
		t.Skip("takes half a minute: run without -short")
	}
	b := book(nil)
	for _, f := range []string{
		"COUPDAYBS(1,2958465,4)", "COUPDAYS(1,2958465,4)", "COUPDAYSNC(1,2958465,4)",
		"COUPNCD(1,2958465,4)", "COUPPCD(1,2958465,4)", "MDURATION(1,2958465,0.1,0.1,4)",
	} {
		if v, _, _ := measure(t, b, f); v.Type != TypeNumber {
			t.Errorf("%s = %s, want a number", f, v.show())
		}
	}
	for _, tc := range longSecurities {
		want := Num(tc.want).show()
		if v, _, _ := measure(t, b, tc.f); v.show() != want {
			t.Errorf("%s = %s, want %s", tc.f, v.show(), want)
		}
		// A second result of the same formula is counted, and allowed.
		two := tc.f + "-" + tc.f
		if v, _, _ := measure(t, b, two); v.show() != "0" {
			t.Errorf("%s = %s, want 0", two, v.show())
		}
		f := "MAP(SEQUENCE(100000),LAMBDA(r," + tc.f + "))"
		v, d, _ := measure(t, b, f)
		if v.Type == TypeArray {
			for _, x := range v.Arr.Cells {
				if x.show() != want {
					t.Errorf("%s holds %s, want %s", f, x.show(), want)
					break
				}
			}
			t.Logf("%6.2fs %s = 100000 values", d.Seconds(), f)
		} else {
			t.Logf("%6.2fs %s = %s", d.Seconds(), f, v.show())
			if v.show() != "#NUM!" {
				t.Errorf("%s = %s, want #NUM!", f, v.show())
			}
		}
		if d > slowest {
			t.Errorf("%s took %v", f, d)
		}
	}
}

// The coupons found from the months between two days are those a search
// period by period finds.
func TestCouponsFound(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for _, date1904 := range []bool{false, true} {
		c := &Context{Book: book(nil), Date1904: date1904}
		serial := func(y, m, d int) float64 {
			return max(0, Serial(time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC), date1904))
		}
		// Ends of month and of February, leap or not, the first days of the
		// calendar, and days taken at random.
		days := []float64{0, 1, 2, 28, 29, 30, 31, 32, 58, 59, 60, 61, 62, 90, 91, 92}
		for _, y := range []int{1900, 1901, 1904, 1999, 2000, 2023, 2024, 2025, 2100} {
			for m := 1; m <= 12; m++ {
				for _, d := range []int{28, 29, 30, 31} {
					if d <= daysIn(y, m) {
						days = append(days, serial(y, m, d))
					}
				}
			}
			days = append(days, serial(y, 3, 1), serial(y, 2, 27))
		}
		pairs := 0
		for pairs < 12000 {
			day := days[rng.IntN(len(days))]
			// The other day is near, some years at most, so that the search
			// stays short.
			other := days[rng.IntN(len(days))]
			if pairs%2 == 0 {
				other = max(0, day+float64(rng.IntN(4001)-2000))
			}
			if day-other > 40000 || other-day > 40000 {
				continue
			}
			pairs++
			for _, frequency := range []float64{1, 2, 4} {
				b, _ := c.schedule(frequency, 0)
				// The period of the first coupon that holds a start.
				first, start := day, other
				k := 0.0
				for b.shifted(first, k) > start {
					k--
				}
				for b.shifted(first, k+1) <= start {
					k++
				}
				if got := b.periodsTo(first, start); got != k {
					t.Fatalf("1904 %v: periodsTo(%v, %v) by %v = %v, want %v", date1904, first, start, frequency, got, k)
				}
				// The coupons around a settlement.
				settle, maturity := min(day, other), max(day, other)
				if settle == maturity {
					continue
				}
				k = 1
				for b.shifted(maturity, -k) > settle {
					k++
				}
				got, err := c.bondOf(settle, maturity, frequency, 0)
				if err != nil {
					t.Fatalf("bondOf(%v, %v): %v", settle, maturity, *err)
				}
				previous, next := b.shifted(maturity, -k), b.shifted(maturity, -k+1)
				if got.coupons != k || got.previous != previous || got.next != next {
					t.Fatalf("1904 %v: bondOf(%v, %v) by %v = %v coupons %v %v, want %v %v %v",
						date1904, settle, maturity, frequency, got.coupons, got.previous, got.next, k, previous, next)
				}
			}
		}
	}
}
