package formula

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// financeBook has flows in C and their dates in D.
func financeBook() *mapBook {
	return book(map[string]any{
		"C1": -1000, "C2": 200, "C3": 300, "C4": 400, "C5": 500,
		"D1": 45292, "D2": 45400, "D3": 45600, "D4": 45800, "D5": 46000,
	})
}

// TestFinanceOfRanges checks that the functions of finance give one result
// for each value of an array, and of a range unless they come from the
// Analysis ToolPak, which refuse one.
func TestFinanceOfRanges(t *testing.T) {
	// The values each argument takes in turn, the first being its own.
	const (
		rates   = "0.05;0.01;0.1"
		periods = "12;6;24"
		amounts = "1000;500;2000"
		pays    = "-100;-200;-300"
		flags   = "0;1;0"
		settles = "45350;45500;45700"
		ends    = "46753;46800;47000"
		freqs   = "2;1;4"
		bases   = "0;1;3"
		discs   = "0.05;0.02;0.1"
		prices  = "97;95;99"
		backs   = "100;105;110"
		guesses = "0.1;0.05;0.2"
	)
	coupon := []string{settles, ends, freqs, bases}
	tvm := []string{rates, periods, pays, amounts, flags}
	interest := []string{rates, "2;1;3", periods, amounts, "0;100;200", flags}
	cumulated := []string{rates, periods, amounts, "1;2;3", "6;7;8", flags}
	bond := []string{settles, "47119;47200;47300"}
	bill := []string{"45292;45300;45310", "45400;45420;45500"}
	for _, tc := range []struct {
		name string
		args []string // the values of an argument, or "=" then one taken whole
		atp  bool     // whether a range is refused
	}{
		{"PMT", []string{rates, periods, amounts, "0;100;200", flags}, false},
		{"PV", []string{rates, periods, pays, "0;100;200", flags}, false},
		{"FV", tvm, false},
		{"NPER", []string{rates, "-200;-300;-400", amounts, "0;100;200", flags}, false},
		{"RATE", []string{periods, "-100;-110;-120", amounts, "0;10;20", flags, guesses}, false},
		{"IPMT", interest, false},
		{"PPMT", interest, false},
		{"SLN", []string{"10000;20000;30000", "1000;2000;3000", "5;6;7"}, false},
		{"SYD", []string{"10000;20000;30000", "1000;2000;3000", "5;6;7", "1;2;3"}, false},
		{"DB", []string{"10000;20000;30000", "1000;2000;3000", "5;6;7", "2;1;3", "6;12;3"}, false},
		{"DDB", []string{"10000;20000;30000", "1000;2000;3000", "5;6;7", "2;1;3", "2;1.5;3"}, false},
		{"VDB", []string{"10000;20000;30000", "1000;2000;3000", "5;6;7", "1;0;2", "3;4;5", "2;1.5;3", flags}, false},
		{"EFFECT", []string{"0.1;0.05;0.2", "4;2;12"}, true},
		{"NOMINAL", []string{"0.1;0.05;0.2", "4;2;12"}, true},
		{"RRI", []string{periods, amounts, "2000;3000;4000"}, false},
		{"DOLLARDE", []string{"1.02;1.1;2.3", "16;8;32"}, true},
		{"DOLLARFR", []string{"1.125;1.5;2.25", "16;8;32"}, true},
		{"CUMIPMT", cumulated, false},
		{"CUMPRINC", cumulated, true},
		{"ACCRINT", []string{"45292;45300;45310", "45474;45480;45490", "45400;45500;45600", rates, amounts, freqs, bases, "1;0;1"}, true},
		{"ACCRINTM", []string{"45292;45300;45310", "45400;45500;45600", rates, amounts, bases}, true},
		{"COUPDAYBS", coupon, true},
		{"COUPDAYS", coupon, true},
		{"COUPDAYSNC", coupon, true},
		{"COUPNCD", coupon, true},
		{"COUPNUM", coupon, true},
		{"COUPPCD", coupon, true},
		{"DISC", append(slices.Clone(bill), prices, backs, bases), true},
		{"INTRATE", append(slices.Clone(bill), amounts, "2100;2200;2300", bases), true},
		{"RECEIVED", append(slices.Clone(bill), amounts, discs, bases), true},
		{"PRICEDISC", append(slices.Clone(bill), discs, backs, bases), true},
		{"YIELDDISC", append(slices.Clone(bill), prices, backs, bases), true},
		{"DURATION", append(slices.Clone(bond), rates, discs, freqs, bases), true},
		{"MDURATION", append(slices.Clone(bond), rates, discs, freqs, bases), true},
		{"PRICE", append(slices.Clone(bond), rates, discs, backs, freqs, bases), true},
		{"YIELD", append(slices.Clone(bond), rates, prices, backs, freqs, bases), true},
		{"TBILLEQ", append(slices.Clone(bill), discs), true},
		{"TBILLPRICE", append(slices.Clone(bill), discs), true},
		{"TBILLYIELD", append(slices.Clone(bill), prices), true},
		{"NPV", []string{rates, "=C1:C5"}, false},
		{"IRR", []string{"=C1:C5", guesses}, false},
		{"MIRR", []string{"=C1:C5", rates, discs}, false},
		{"XNPV", []string{rates, "=C1:C5", "=D1:D5"}, true},
		{"XIRR", []string{"=C1:C5", "=D1:D5", guesses}, false},
		{"FVSCHEDULE", []string{amounts, "={0.1;0.2}"}, true},
		{"SERIESSUM", []string{"2;3;4", "0;1;2", "1;2;3", "={1;2;3}"}, true},
	} {
		b := financeBook()
		values := make([][]string, len(tc.args))
		args := make([]string, len(tc.args))
		for i, a := range tc.args {
			if whole, ok := strings.CutPrefix(a, "="); ok {
				args[i] = whole
				continue
			}
			values[i] = strings.Split(a, ";")
			args[i] = values[i][0]
		}
		for i := range tc.args {
			if values[i] == nil {
				continue
			}
			call := func(a string) Value {
				with := slices.Clone(args)
				with[i] = a
				v, _, _ := measure(t, b, tc.name+"("+strings.Join(with, ",")+")")
				return v
			}
			var each []Value
			for r, x := range values[i] {
				n, err := strconv.ParseFloat(x, 64)
				if err != nil {
					t.Fatal(err)
				}
				b.cells[[3]int{0, r + 1, 11}] = Num(n)
				v := call(x)
				if v.Type != TypeNumber {
					t.Fatalf("%s, argument %d = %s: %s", tc.name, i+1, x, v.show())
				}
				each = append(each, v)
			}
			for _, a := range []string{"{" + tc.args[i] + "}", "+K1:K3", "K1:K3"} {
				v := call(a)
				if a == "K1:K3" && tc.atp {
					if v.show() != ErrValue.show() {
						t.Errorf("%s, argument %d = %s: %s, want #VALUE!", tc.name, i+1, a, v.show())
					}
					continue
				}
				if v.Type != TypeArray || v.Arr.Rows != 3 || v.Arr.Cols != 1 {
					t.Errorf("%s, argument %d = %s: %s, want 3 results", tc.name, i+1, a, v.show())
					continue
				}
				for r, want := range each {
					if got := v.Arr.At(r, 0); got.Type != TypeNumber || got.Num != want.Num {
						t.Errorf("%s, argument %d = %s, row %d: %s, want %s", tc.name, i+1, a, r+1, got.show(), want.show())
					}
				}
			}
		}
	}

	b := financeBook()
	for r, x := range []float64{1000, 2000, 3000, 4000, 5000} {
		b.cells[[3]int{0, r + 1, 1}] = Num(x)
	}
	single := func(f string) string { return strings.Trim(eval(t, b, English, f).show(), `"`) }
	list := func(f ...string) string {
		for i := range f {
			f[i] = strings.Trim(dateText(t, b, f[i]), "{}")
		}
		return strings.Join(f, ";")
	}
	for _, tc := range []struct{ f, want string }{
		// Two arrays crossed.
		{"PMT({0.01,0.02},{12;24},1000)", "{" + list("PMT(0.01,12,1000)") + "," + list("PMT(0.02,12,1000)") + ";" +
			list("PMT(0.01,24,1000)") + "," + list("PMT(0.02,24,1000)") + "}"},
		// Series are taken whole by every result.
		{"NPV({0.1,0.2},C1:C4)", "{" + list("NPV(0.1,C1:C4)") + "," + list("NPV(0.2,C1:C4)") + "}"},
		{"NPV({0.1;0.2},C1,C2:C3,400)", "{" + list("NPV(0.1,C1:C4)", "NPV(0.2,C1:C4)") + "}"},
		// An error stays in the cell of its value.
		{"EFFECT({0.1;-1;0.2},4)", "{" + list("EFFECT(0.1,4)") + ";#NUM!;" + list("EFFECT(0.2,4)") + "}"},
		{"PMT(0.05,{12;0;24},1000)", "{" + list("PMT(0.05,12,1000)") + ";#NUM!;" + list("PMT(0.05,24,1000)") + "}"},
		{"SLN(1000,100,{5;\"x\"})", "{180;#VALUE!}"},
		{"COUPNUM(45350,46753,{2;3;1})", "{" + list("COUPNUM(45350,46753,2)") + ";#NUM!;" + list("COUPNUM(45350,46753,1)") + "}"},
		{"XNPV({0.1;-2},C1:C5,D1:D5)", "{" + list("XNPV(0.1,C1:C5,D1:D5)") + ";#NUM!}"},
		{"XIRR(C1:C5,D1:D5,{0.1;-1})", "{" + list("XIRR(C1:C5,D1:D5)") + ";#NUM!}"},
		{"SERIESSUM({2;1E+200},2,1,{1;2})", "{20;#NUM!}"},
		{"MIRR(C1:C5,{0.1;\"x\"},0.1)", "{" + list("MIRR(C1:C5,0.1,0.1)") + ";#VALUE!}"},
		// An error of a series is in every result.
		{"NPV({0.1;0.2},C1,1/0)", "{#DIV/0!;#DIV/0!}"},
		{"IRR({1;2},{0.1;0.2})", "{#NUM!;#NUM!}"},
	} {
		if got := dateText(t, b, tc.f); got != tc.want {
			t.Errorf("%s = %s, want %s", tc.f, got, tc.want)
		}
	}
	// The interest of a year.
	if got, want := single("SUM(IPMT(0.01,ROW(A1:A12),12,1000))"), single("CUMIPMT(0.01,12,1000,1,12,0)"); got != want {
		t.Errorf("interest of a year = %s, want %s", got, want)
	}

	// An ordinary formula takes from a range the value on its own row, but
	// from the Analysis ToolPak's functions.
	s, e := newSource()
	for r, x := range []int{1000, 2000, 3000, 4000, 5000} {
		s.set(e, "A"+strconv.Itoa(r+1), x)
	}
	for _, x := range []struct{ cell, f, same string }{
		{"H3", "PMT(A1:A5/100000,12,1000)", "PMT(0.03,12,1000)"},
		{"I3", "PMT(0.05,12,A1:A5)", "PMT(0.05,12,3000)"},
		{"J3", "SLN(A1:A5,100,5)", "580"},
		{"K3", "NPV(A1:A5/10000,A1:A2)", "NPV(0.3,1000,2000)"},
		{"L3", "PMT(A:A,12,1000)", "PMT(3000,12,1000)"},
	} {
		s.set(e, x.cell, "="+x.f)
		s.set(e, "Z3", "="+x.same)
		if got, want := s.show(x.cell), s.show("Z3"); got != want {
			t.Errorf("%s =%s: %s, want %s", x.cell, x.f, got, want)
		}
	}
	s.set(e, "M3", "=EFFECT(A1:A5,4)")
	if got := s.show("M3"); got != "#VALUE!" {
		t.Errorf("=EFFECT(A1:A5,4): %s, want #VALUE!", got)
	}

	// Whole columns take the time and memory of the cells the sheet holds.
	long := longBook(1000)
	for _, f := range []string{
		"PMT(A:A,12,1000)", "SLN(C:C,100,5)", "EFFECT(+C:C,4)", "NPV(A:A,C1:C5)",
		"IRR(C1:C5,A:A)", "XNPV(+C:C,C1:C5,C1:C5)", "FVSCHEDULE(+A:A,C1:C5)", "SERIESSUM(+A:A,1,1,C1:C5)",
	} {
		v, d, n := measure(t, long, f)
		if v.Type != TypeArray || len(v.Arr.Cells) > 1001 {
			t.Fatalf("%s: type %v %s", f, v.Type, v.show())
		}
		if d > 5*time.Second || n > 16<<20 {
			t.Errorf("%s took %v and %d bytes", f, d, n)
		}
	}
}
