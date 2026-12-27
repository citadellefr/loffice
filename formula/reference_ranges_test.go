package formula

import (
	"strings"
	"testing"
	"time"
)

// TestReferencesOfRanges checks OFFSET and INDIRECT of an array of arguments,
// a table of references, in the functions which read each of them and in those
// which refuse them, and the options given as an array.
func TestReferencesOfRanges(t *testing.T) {
	b := book(map[string]any{
		"A1": 1, "A2": 2, "A3": 3, "A4": 4, "A6": "six",
		"B1": "x", "B2": "y", "B3": "x", "B4": "x", "B6": "x",
		"C1": "A1:A2", "C2": "A3:A4", "C3": "no ref",
		"D1": 10, "D2": 20, "D3": 30, "D4": 40,
	})
	for _, tc := range []struct{ f, want string }{
		// each function that reads references, one by one
		{`SUBTOTAL(9,OFFSET(A1,{0;1;2},0))`, `{1;2;3}`},
		{`SUBTOTAL(9,OFFSET(A1,{0;1;2},0,2))`, `{3;5;7}`},
		{`SUBTOTAL(9,OFFSET(A1,0,0,{1;2;3;4}))`, `{1;3;6;10}`},
		{`SUBTOTAL(9,OFFSET(A1,{0;1},{0,3}))`, `{1,10;2,20}`},
		{`SUBTOTAL(9,INDIRECT({"A1:A2";"A3:A4"}))`, `{3;7}`},
		{`SUBTOTAL(9,INDIRECT(C1:C3))`, `{3;7;#REF!}`},
		{`SUBTOTAL(9,INDIRECT({"R1C1","R2C1"},FALSE))`, `{1,2}`},
		{`SUBTOTAL(9,INDIRECT("A"&ROW(A1:A3)))`, `{1;2;3}`},
		{`SUBTOTAL(9,OFFSET(A1,{0;1},0),OFFSET(D1,{0;1},0))`, `{11;22}`},
		{`SUBTOTAL(9,OFFSET(A1,{0;-1},0))`, `{1;#REF!}`},
		{`AGGREGATE(9,6,OFFSET(A1,{0;1;2},0,2))`, `{3;5;7}`},
		{`AGGREGATE(14,6,OFFSET(A1,{0;2},0,2),1)`, `{2;4}`},
		{`SUMIF(OFFSET(A1,{0;2},0,2),">1")`, `{2;7}`},
		{`SUMIF(OFFSET(B1,{0;2},0,2),"x",OFFSET(A1,{0;2},0,2))`, `{1;7}`},
		{`SUMIFS(OFFSET(A1,{0;2},0,2),OFFSET(B1,{0;2},0,2),"x")`, `{1;7}`},
		{`COUNTIF(OFFSET(B1,{0;2},0,2),"x")`, `{1;2}`},
		{`COUNTIF(OFFSET(B1,{0;2},0,2),{"x","y"})`, `{1,1;2,0}`},
		{`COUNTIF(INDIRECT({"B1:B2";"B1:B4"}),"x")`, `{1;3}`},
		{`COUNTIF(OFFSET(A1,{0;-1},0),1)`, `{1;#REF!}`},
		{`COUNTBLANK(OFFSET(A4,{0;1},0,2))`, `{1;1}`},
		{`N(OFFSET(A1,{0;2;5},0))`, `{1;3;0}`},
		{`N(INDIRECT({"A1","A4"}))`, `{1,4}`},
		{`T(OFFSET(A1,{0;5},0))`, `{"";"six"}`},
		{`SUM(N(OFFSET(A1,{0;2},0)))`, `4`},
		{`SUM(SUMIF(INDIRECT({"A1:A2","A3:A4"}),">1"))`, `9`},
		{`SUMPRODUCT(SUBTOTAL(3,OFFSET(A1,ROW(A1:A10)-ROW(A1),0))*(B1:B10="x"))`, `4`},
		// one reference stays one
		{`SUBTOTAL(9,OFFSET(A1,{1},0))`, `2`},
		{`SUM(OFFSET(A1,1,0,2))`, `5`},
		{`SUM(INDIRECT("A1:A3"))`, `6`},
		// the others refuse them
		{`SUM(OFFSET(A1,{0;1},0))`, `#VALUE!`},
		{`OFFSET(A1,{0;1},0)`, `#VALUE!`},
		{`INDIRECT({"A1";"A2"})`, `#VALUE!`},
		{`OFFSET(A1,{0;1},0)+1`, `#VALUE!`},
		{`COUNT(OFFSET(A1,{0;1},0))`, `#VALUE!`},
		{`ABS(OFFSET(A1,{0;1},0))`, `#VALUE!`},
		{`COUNTIF(A1:A4,OFFSET(A1,{0;1},0))`, `#VALUE!`},
		// codes and options
		{`SUBTOTAL({9;4;2;12},A1:A4)`, `{10;4;4;#VALUE!}`},
		{`SUBTOTAL({9,4},OFFSET(A1,{0;2},0,2))`, `{3,2;7,4}`},
		{`AGGREGATE({9,4},6,A1:A4)`, `{10,4}`},
		{`AGGREGATE(9,{6;9},A1:A4)`, `{10;#VALUE!}`},
		{`AGGREGATE(14,6,A1:A4,{1;2;9})`, `{4;3;#NUM!}`},
		{`AGGREGATE({14,15},6,A1:A4,{1;2})`, `{4,1;3,2}`},
		{`ERROR.TYPE(VSTACK(1/0,NA(),1))`, `{2;7;#N/A}`},
		{`CELL({"row","col"},B3)`, `{3,2}`},
		{`TRIMMEAN(A1:A4,{0;0.5})`, `{2.5;2.5}`},
		{`MATCH(3,A1:A4,{0;1})`, `{3;3}`},
		{`XMATCH(2.5,A1:A4,{0;-1;1})`, `{#N/A;2;3}`},
		{`XLOOKUP(2.5,A1:A4,D1:D4,,{0;-1;1})`, `{#N/A;20;30}`},
		{`VLOOKUP(2,A1:D4,{1,4},FALSE)`, `{2,20}`},
		{`HLOOKUP(1,A1:D4,{1;2},FALSE)`, `{1;2}`},
		{`TEXTJOIN("-",{TRUE;FALSE},{"a","","b"})`, `{"a-b";"a--b"}`},
		{`ISFORMULA(A1:A2)`, `{FALSE;FALSE}`},
	} {
		v, _, _ := measure(t, b, tc.f)
		if isRefs(v) { // the cell of a formula shows an error
			v = eval(t, b, English, tc.f)
		}
		got := v.show()
		if v.Type == TypeArray {
			v, _, _ = measure(t, b, "ARRAYTOTEXT("+tc.f+",1)")
			got = v.Str
		}
		if strings.Trim(got, `"`) != strings.Trim(tc.want, `"`) {
			t.Errorf("%s = %s, want %s", tc.f, got, tc.want)
		}
	}

	// No function takes a table of references for a value: an error, or for
	// those which read them a result for each.
	for name, f := range functions {
		switch name {
		case "ISREF", "TYPE", "ISERROR", "ISERR", "IFERROR", "IFNA", "ERROR.TYPE", "COUNTIF", "COUNTIFS":
			continue // tell of a reference or of the error itself, or do not take it
		}
		for i := range max(f.min, 1) {
			if f.max == 0 {
				continue
			}
			args := make([]string, max(f.min, 1))
			for k := range args {
				args[k] = "1"
			}
			args[i] = "OFFSET(A1,{0;1},0)"
			call := name + "(" + strings.Join(args, ",") + ")"
			if v, _, _ := measure(t, b, call); v.Type == TypeNumber {
				t.Errorf("%s = %s", call, v.show())
			}
		}
	}

	// only the rows seen count
	s, e := newSource()
	for i := range 10 {
		s.set(e, CellName(i+1, 1), i+1)
		s.set(e, CellName(i+1, 2), []string{"x", "y"}[i%2])
	}
	s.set(e, "D1", `=SUMPRODUCT(SUBTOTAL(103,OFFSET(A1,ROW(A1:A10)-ROW(A1),0))*(B1:B10="x"))`)
	s.set(e, "D2", `=SUMPRODUCT(SUBTOTAL(3,OFFSET(A1,ROW(A1:A10)-ROW(A1),0))*(B1:B10="x"))`)
	s.set(e, "D3", `=SUMPRODUCT(SUBTOTAL(109,INDIRECT("A"&ROW(A1:A10)))*(B1:B10="x"))`)
	seen := func(d1, d2, d3 float64) {
		t.Helper()
		for i, want := range []float64{d1, d2, d3} {
			if got := s.Value(Pos{0, i + 1, 4}); got.Num != want || got.Type != TypeNumber {
				t.Errorf("D%d = %s, want %v", i+1, got.show(), want)
			}
		}
	}
	recalc := func(rows ...int) {
		for _, row := range rows {
			for _, r := range e.Recalc([]Pos{{0, row, 1}}) {
				s.cells[[3]int{r.Sheet, r.Row, r.Col}] = r.Value
			}
		}
	}
	seen(5, 5, 25)
	s.hidden[5] = false // by hand: the codes from 101 leave it out
	s.hidden[6] = false // a y
	s.hidden[7] = true  // by a filter: all of them do
	recalc(5, 6, 7)
	seen(3, 4, 13)

	// a cell read through a reference of the table
	clear(s.hidden)
	recalc(5, 6, 7)
	s.set(e, "A3", 103)
	seen(5, 5, 125)
	delete(s.cells, [3]int{0, 3, 1})
	recalc(3)
	seen(4, 4, 22)

	// a whole column of references, and references of a whole column each, whose
	// empty rows are not read
	for i, f := range []string{
		"SUM(SUBTOTAL(3,OFFSET(A1,ROW(A:A)-1,0)))", `SUM(COUNTIF(INDIRECT("A"&ROW(A:A)),1))`,
		"SUM(SUBTOTAL(9,OFFSET(A1,ROW(A1:A1000)-1,0,1048576-1000)))",
		// what a code reads is free for the next one
		"SUM(SUBTOTAL({1,2,3,4,5,9,9,9,9,9,9,9},A1:A1048576))",
		// so are the keys, read once for all the options
		"SUM(MATCH(A1:A70000,A1:A70000,A1:A70000*0),0)", "SUM(XMATCH(1,A1:A70000,A1:A70000*0))",
		"SUM(VLOOKUP(1,A1:B70000,2,A1:A70000*0))",
	} {
		v, d, size := measure(t, b, f)
		if want := map[int]float64{2: 30, 3: 86.5}[i]; want != 0 && v.Num != want {
			t.Errorf("%s = %s, want %v", f, v.show(), want)
		}
		t.Logf("%s = %s, %v, %d MB", f, v.show(), d, size>>20)
		if d > 5*time.Second || size > 500<<20 {
			t.Errorf("%s took %v and %d MB", f, d, size>>20)
		}
	}
}
