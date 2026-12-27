package formula

import (
	"testing"
	"time"
)

// flowBook is three columns of 100000 rows: A, flows paid every period; B,
// dates 30 days apart; C, flows paid on those dates.
func flowBook() *mapBook {
	b := book(nil)
	for r := 1; r <= 100000; r++ {
		flow, dated := 100.0, 100.0
		if r == 1 {
			flow, dated = -900, -12500
		}
		b.cells[[3]int{0, r, 1}] = Num(flow)
		b.cells[[3]int{0, r, 2}] = Num(float64(45000 + 30*(r-1)))
		b.cells[[3]int{0, r, 3}] = Num(dated)
	}
	return b
}

// numbersOnly tells whether v holds n numbers and nothing else.
func numbersOnly(v Value, n int) bool {
	if n == 1 {
		return v.Type == TypeNumber
	}
	if v.Type != TypeArray || len(v.Arr.Cells) != n {
		return false
	}
	for _, x := range v.Arr.Cells {
		if x.Type != TypeNumber {
			return false
		}
	}
	return true
}

// slowest is the longest a formula of these tests may take on any machine,
// some nine times what the longest takes on a fast one: the budget, checked by
// what each formula gives, is what stops them.
const slowest = time.Minute

// A result for each value, computed from a long series each time, stops the
// formula rather than the engine.
func TestLongSeriesOfRanges(t *testing.T) {
	if testing.Short() {
		t.Skip("takes a minute: run without -short")
	}
	b := flowBook()
	for _, f := range []string{
		"NPV(SEQUENCE(100000)/1000000,A1:A100000)",
		"IRR(A1:A100000,0.1+SEQUENCE(100000)/10000000)",
		"XNPV(SEQUENCE(100000)/1000000,A1:A100000,B1:B100000)",
		"XIRR(C1:C100000,B1:B100000,0.1+SEQUENCE(100000)/10000000)",
		"CUMIPMT(0.001,100000,1000,SEQUENCE(100000)^0,100000,0)",
		"CUMPRINC(0.001,100000,1000,SEQUENCE(100000)^0,100000,0)",
		"MIRR(A1:A100000,SEQUENCE(100000)/1000000,0.1)",
		"SERIESSUM(SEQUENCE(100000)/1000000,0,1,A1:A100000)",
		"FVSCHEDULE(SEQUENCE(100000),A1:A100000)",
		"TRIMMEAN(A1:A100000,SEQUENCE(100000)/200000)",
		// Each call of a LAMBDA computes a result of its own, over a series
		// read again.
		"LET(s,A1:A10000+0,MAP(SEQUENCE(100000),LAMBDA(r,NPV(r/1000000,s))))",
	} {
		v, d, _ := measure(t, b, f)
		t.Logf("%6.2fs %s = %s", d.Seconds(), f, v.show())
		if v.show() != "#NUM!" {
			t.Errorf("%s = %s, want #NUM!", f, v.show())
		}
		if d > slowest {
			t.Errorf("%s took %v", f, d)
		}
	}
	// One result over a long series, and many over a short one, are still
	// computed.
	for _, tc := range []struct {
		f string
		n int
	}{
		{"NPV(0.001,A1:A100000)", 1},
		{"IRR(A1:A100000)", 1},
		{"XNPV(0.1,A1:A100000,B1:B100000)", 1},
		{"XIRR(C1:C100000,B1:B100000)", 1},
		{"CUMIPMT(0.001,100000,1000,1,100000,0)", 1},
		{"CUMPRINC(0.001,100000,1000,1,100000,0)", 1},
		{"MIRR(A1:A100000,0.001,0.001)", 1},
		{"SERIESSUM(0.5,0,1,A1:A100000)", 1},
		{"FVSCHEDULE(1,A1:A100)", 1},
		{"TRIMMEAN(A1:A100000,0.1)", 1},
		{"NPV(SEQUENCE(1000)/100000,A1:A1000)", 1000},
		{"IRR(A1:A1000,0.1+SEQUENCE(1000)/100000)", 1000},
		{"XNPV(SEQUENCE(1000)/100000,A1:A1000,B1:B1000)", 1000},
		{"XIRR(C1:C1000,B1:B1000,0.1+SEQUENCE(1000)/100000)", 1000},
		{"CUMIPMT(0.001,1000,1000,SEQUENCE(1000)^0,1000,0)", 1000},
		{"CUMPRINC(0.001,1000,1000,SEQUENCE(1000)^0,1000,0)", 1000},
		{"MIRR(A1:A1000,SEQUENCE(1000)/100000,0.1)", 1000},
		{"SERIESSUM(SEQUENCE(1000)/100000,0,1,A1:A1000)", 1000},
		{"FVSCHEDULE(SEQUENCE(1000),A2:A100/100000)", 1000},
		{"TRIMMEAN(A1:A1000,SEQUENCE(1000)/2000)", 1000},
	} {
		v, d, _ := measure(t, b, tc.f)
		t.Logf("%6.2fs %s", d.Seconds(), tc.f)
		if !numbersOnly(v, tc.n) {
			t.Errorf("%s = %s, want %d numbers", tc.f, v.show(), tc.n)
		}
		if d > slowest {
			t.Errorf("%s took %v", tc.f, d)
		}
	}
}

// A loop over a number the formula gives stops it too, or stops once its
// result no longer changes.
func TestLongLoopsOfNumbers(t *testing.T) {
	b := flowBook()
	for _, tc := range []struct{ f, want string }{
		{"CUMIPMT(0.001,1000000000000,1000,1,1000000000000,0)", "#NUM!"},
		{"CUMPRINC(0.001,1000000000000,1000,1,1000000000000,0)", "#NUM!"},
		{"DB(1000,1,1000000000000,1000000000000)", "#NUM!"},
		{"DDB(1000,1,1000000000000,1000000000000)", "#NUM!"},
		{"VDB(1000,1,1000000000000,0,1000000000000)", "#NUM!"},
		{"DDB(1000,0,1E+300,1E+300)", "#NUM!"},
		{"FACT(10000000000)", "#NUM!"},
		{"FACTDOUBLE(10000000000)", "#NUM!"},
		{"COMBIN(20000000000,10000000000)", "#NUM!"},
		{"COMBINA(20000000000,10000000000)", "#NUM!"},
		{"PERMUT(20000000000,10000000000)", "#NUM!"},
		{"FACT(5)", "120"},
		{"FACTDOUBLE(7)", "105"},
		{"COMBIN(10,3)", "120"},
		{"PERMUT(10,3)", "720"},
		{"DDB(1000,100,10,1)", "200"},
		// What is given when nothing is found is calculated once.
		{"SUM(XLOOKUP(SEQUENCE(1000)+200000,A1:A10,A1:A10,SUM(A1:A100000)))", "9999000000"},
	} {
		v, d, _ := measure(t, b, tc.f)
		if got := v.show(); got != tc.want {
			t.Errorf("%s = %s, want %s", tc.f, got, tc.want)
		}
		if d > slowest {
			t.Errorf("%s took %v", tc.f, d)
		}
	}
}
