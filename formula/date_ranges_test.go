package formula

import (
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// dateBook has starting dates in A, ending dates in B, texts of dates in C
// and of times in E, small numbers in G, four holidays in D.
func dateBook() *mapBook {
	return book(map[string]any{
		"A1": 45292, "A2": 45351, "A3": 45473,
		"B1": 45500, "B2": 45600, "B3": 45700,
		"C1": "2024-01-15", "C2": "2024-03-02", "C3": "7/15/2024",
		"E1": "08:30", "E2": "12:00", "E3": "23:15",
		"G1": 1, "G2": 2, "G3": 3,
		"D1": 45300, "D2": 45301, "D3": 45307, "D4": 45308,
		"H1": 45292, "H2": 45293, "H3": 45294,
		"I1": 45350, "I2": 45351, "I3": 45352,
	})
}

func dateText(t *testing.T, b Book, f string) string {
	t.Helper()
	return strings.Trim(eval(t, b, English, "ARRAYTOTEXT("+f+",1)").show(), `"`)
}

// TestDatesOfRanges checks that the functions of dates give one result for
// each value of an array, and of a range unless they come from the Analysis
// ToolPak, which refuse one.
func TestDatesOfRanges(t *testing.T) {
	b := dateBook()
	const starts, numbers = "{45292;45351;45473}", "{1;2;3}"
	for _, tc := range []struct {
		f     string // @ is the argument taken value by value
		col   string // the column holding its values
		array string // the same values written in the formula
		atp   bool   // whether a range is refused
	}{
		{"DATE(2024,@,1)", "G", numbers, false},
		{"DATE(@,1,1)", "G", numbers, false},
		{"DATE(2024,1,@)", "G", numbers, false},
		{"TIME(@,30,0)", "G", numbers, false},
		{"DATEDIF(@,B1,\"d\")", "A", starts, false},
		{"DATEVALUE(@)", "C", `{"2024-01-15";"2024-03-02";"7/15/2024"}`, false},
		{"TIMEVALUE(@)", "E", `{"08:30";"12:00";"23:15"}`, false},
		{"DAYS(B1,@)", "A", starts, false},
		{"DAYS360(@,B1)", "A", starts, false},
		{"ISOWEEKNUM(@)", "A", starts, false},
		{"WEEKDAY(@)", "A", starts, false},
		{"WEEKDAY(45292,@)", "G", numbers, false},
		{"EDATE(@,1)", "A", starts, true},
		{"EDATE(45292,@)", "G", numbers, true},
		{"EOMONTH(@,1)", "A", starts, true},
		{"WEEKNUM(@)", "A", starts, true},
		{"YEARFRAC(@,B1)", "A", starts, true},
		{"YEARFRAC(45292,45700,@)", "G", numbers, true},
		{"WORKDAY(@,10)", "A", starts, true},
		{"WORKDAY(45292,@,D1:D4)", "G", numbers, true},
		{"WORKDAY.INTL(@,10)", "A", starts, true},
		{"WORKDAY.INTL(45292,10,@)", "G", numbers, true},
		{"NETWORKDAYS(@,B1)", "A", starts, true},
		{"NETWORKDAYS(45292,@)", "A", starts, true},
		{"NETWORKDAYS.INTL(@,B1)", "A", starts, true},
		{"NETWORKDAYS.INTL(45292,45400,@)", "G", numbers, true},
	} {
		var each []string
		for r := 1; r <= 3; r++ {
			each = append(each, strings.Trim(dateText(t, b, strings.ReplaceAll(tc.f, "@", tc.col+strconv.Itoa(r))), "{}"))
		}
		if strings.Contains(strings.Join(each, ""), "#") {
			t.Errorf("%s on single cells: %v", tc.f, each)
		}
		want := "{" + strings.Join(each, ";") + "}"
		rng := tc.col + "1:" + tc.col + "3"
		for _, arg := range []string{tc.array, "+" + rng, rng} {
			f, want := strings.ReplaceAll(tc.f, "@", arg), want
			if arg == rng && tc.atp {
				want = "#VALUE!"
			}
			if got := strings.Trim(dateText(t, b, f), "{}"); got != strings.Trim(want, "{}") {
				t.Errorf("%s = %s, want %s", f, got, want)
			}
		}
	}
	for _, tc := range []struct{ f, want string }{
		{"WEEKDAY(A1:A3)", "{2;5;1}"},
		{"DATE(2024,{1,2,3},1)", "{45292,45323,45352}"},
		{"DATE(2024,{1,2,3},{1;15})", "{45292,45323,45352;45306,45337,45366}"},
		{"EDATE(+A1:A3,1)", "{45323;45380;45503}"},
		{"DATEDIF(A1,B1,{\"d\";\"m\";\"y\"})", "{208;6;0}"},
		{"DATEDIF(A1:A3,B1:B2,\"d\")", "{208;249;#N/A}"},
		// An argument for all of them that is not a range of several cells.
		{"EOMONTH(A1:A1,{0;1})", "{45322;45351}"},

		// An error stays in the cell of its value.
		{"DATE({2024;10000;2025},1,1)", "{45292;#NUM!;45658}"},
		{"DATE(2024,{1;\"x\";3},1)", "{45292;#VALUE!;45352}"},
		{"WEEKDAY({45292;-1;45294})", "{2;#NUM!;4}"},
		{"DATEVALUE({\"2024-01-15\";\"never\"})", "{45306;#VALUE!}"},
		{"EDATE({45292;-1;45294},1)", "{45323;#NUM!;45325}"},
		{"NETWORKDAYS({45292;-1},45300)", "{7;#NUM!}"},
		{"WORKDAY({45292;2958465;45294},1)", "{45293;#NUM!;45295}"},
		{"NETWORKDAYS.INTL(45292,45300,{1;9})", "{7;#NUM!}"},

		// A blank cell is a kind of 0, not one left out.
		{"WEEKDAY(45292,)", "{2}"},
		{"WEEKDAY(45292,Z1)", "{#NUM!}"},
		{"WEEKNUM({45292;45400},Z1)", "{#NUM!;#NUM!}"},

		// The holidays are taken whole by every result.
		{"NETWORKDAYS(+H1:H3,+I1:I3)", "{43;43;43}"},
		{"NETWORKDAYS(+H1:H3,+I1:I3,D1:D4)", "{39;39;39}"},
		{"NETWORKDAYS(+H1:H3,+I1:I3,+D1:D4)", "{39;39;39}"},
		{"NETWORKDAYS(+H1:H3,+I1:I3,{45300;45301;45307;45308})", "{39;39;39}"},
		{"NETWORKDAYS.INTL(+H1:H3,+I1:I3,1,D1:D4)", "{39;39;39}"},
		{"WORKDAY(+H1:H3,10,D1:D4)", "{45310;45313;45314}"},
		{"WORKDAY.INTL(+H1:H3,10,1,D1:D4)", "{45310;45313;45314}"},
		{"WORKDAY(+H1:H3,-1,{45289;45288})", "{45287;45292;45293}"},
	} {
		if got := dateText(t, b, tc.f); got != tc.want {
			t.Errorf("%s = %s, want %s", tc.f, got, tc.want)
		}
	}
}

// TestDatesOfWeekends checks WEEKDAY counted over a range.
func TestDatesOfWeekends(t *testing.T) {
	b := book(map[string]any{
		"A1": 45297, "A2": 45298, "A3": 45299, "A4": 45304, "A5": 45301, "A6": 45302, "A7": 45303,
	})
	f := "SUMPRODUCT(--(WEEKDAY(A1:A7,2)>5))"
	if got := eval(t, b, English, f).show(); got != "3" {
		t.Errorf("%s = %s, want 3", f, got)
	}
}

// TestDatesCrossed checks that an ordinary formula takes from a range of
// dates the one on its own row, but from the Analysis ToolPak's functions.
func TestDatesCrossed(t *testing.T) {
	s, e := newSource()
	for r := 1; r <= 5; r++ {
		s.set(e, "A"+strconv.Itoa(r), 45291+r)
		s.set(e, "B"+strconv.Itoa(r), 2000+r)
	}
	for _, x := range []struct{ cell, f, want string }{
		{"H3", "WEEKDAY(A1:A5)", "4"},
		{"I3", "DATE(B:B,1,1)", "37622"},
		{"J3", "EDATE(A1:A5,1)", "#VALUE!"},
		{"K3", "NETWORKDAYS(A1:A5,45300)", "#VALUE!"},
		{"L3", "NETWORKDAYS(A3,45300,A1:A5)", "2"},
		{"M3", "EDATE(A3,1)", "45325"},
	} {
		s.set(e, x.cell, "="+x.f)
		if got := s.show(x.cell); got != x.want {
			t.Errorf("%s =%s: %s, want %s", x.cell, x.f, got, x.want)
		}
	}
}

// TestWorkingDays checks the working days counted by weeks against a count
// day by day, around the 29th of February 1900 that never was and in the
// 1904 calendar.
func TestWorkingDays(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for _, date1904 := range []bool{false, true} {
		c := &Context{Date1904: date1904}
		for range 3000 {
			var off [7]bool
			for i := range off {
				off[i] = r.IntN(3) == 0
			}
			off[r.IntN(7)] = false
			var list []Value
			held := map[int]bool{}
			for range r.IntN(30) {
				d := r.IntN(200)
				held[d], list = true, append(list, Num(float64(d)+0.5))
			}
			holidays, bad := c.holidays(Value{Type: TypeArray, Arr: &Table{Rows: len(list), Cols: 1, Cells: list}})
			if len(list) > 0 && bad != nil {
				t.Fatal(bad.show())
			}
			w := workWeek{c, off, &holidays}
			works := func(d int) bool { return !off[c.weekday(float64(d))] && !held[d] }
			a, b := r.IntN(150), r.IntN(150)
			if a > b {
				a, b = b, a
			}
			n := 0
			for d := a; d <= b; d++ {
				if works(d) {
					n++
				}
			}
			if got := w.count(a, b); got != n {
				t.Fatalf("1904 %v, off %v, holidays %v: count(%d, %d) = %d, want %d", date1904, off, held, a, b, got, n)
			}
			k := r.IntN(161) - 80
			d, step := a, 1
			if k < 0 {
				step = -1
			}
			for left := max(k, -k); left > 0 && d >= 0; {
				if d += step; d >= 0 && works(d) {
					left--
				}
			}
			want := Num(float64(d))
			if d < 0 {
				want = ErrNum
			}
			if got := workDay(w, float64(a), float64(k)); got.show() != want.show() {
				t.Fatalf("1904 %v, off %v, holidays %v: workDay(%d, %d) = %s, want %s", date1904, off, held, a, k, got.show(), want.show())
			}
		}
	}
	for _, k := range []float64{math.MaxFloat64, -math.MaxFloat64, 3e6, -3e6} {
		var holidays [7][]int
		if got := workDay(workWeek{&Context{}, [7]bool{}, &holidays}, 45292, k); got.show() != ErrNum.show() {
			t.Errorf("workDay(45292, %g) = %s", k, got.show())
		}
	}
}

// TestDatesOfWholeColumns checks that dates of whole columns take the time
// and memory of the cells the sheet holds, however far apart the days are.
func TestDatesOfWholeColumns(t *testing.T) {
	b := longBook(1000)
	for _, f := range []string{
		"DATE(A:A,1,1)", "WEEKDAY(A:A)", "EDATE(+A:A,1)", "NETWORKDAYS(+A:A,2958465)",
		"NETWORKDAYS.INTL(+A:A,2958465,1,C:C)", "WORKDAY(+A:A,2000000,C:C)",
	} {
		v, d, n := measure(t, b, f)
		if v.Type != TypeArray || len(v.Arr.Cells) > 1001 || slices.ContainsFunc(v.Arr.Cells, func(v Value) bool { return v.Type == TypeError }) {
			t.Fatalf("%s: type %v %s, %+v", f, v.Type, v.show(), v.Arr)
		}
		if d > 5*time.Second || n > 16<<20 {
			t.Errorf("%s took %v and %d bytes", f, d, n)
		}
	}
}
