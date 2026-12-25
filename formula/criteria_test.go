package formula

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

// criteriaBook has names in A1:A6, numbers in B1:B6 and amounts in C1:C6.
func criteriaBook() *mapBook {
	return book(map[string]any{
		"A1": "a", "B1": 1, "C1": 10, "E1": "a", "F1": 1, "G1": 2,
		"A2": "b", "B2": 1, "C2": 20, "E2": "b", "F2": 2,
		"A3": "a", "B3": 2, "C3": 30, "E3": "z",
		"A4": "c", "B4": 2, "C4": 40,
		"A5": "a", "B5": 1, "C5": 50,
		"A6": "B", "B6": 2, "C6": 60,
	})
}

func criteriaCases(t *testing.T, cases []struct{ f, want string }) {
	t.Helper()
	b := criteriaBook()
	for _, tc := range cases {
		if got := strings.Trim(eval(t, b, English, tc.f).show(), `"`); got != tc.want {
			t.Errorf("%s = %s, want %s", tc.f, got, tc.want)
		}
	}
}

// TestCriteriaOfRanges checks that the functions of criteria give one result
// for each criterion of a range or an array.
func TestCriteriaOfRanges(t *testing.T) {
	criteriaCases(t, []struct{ f, want string }{
		{"ARRAYTOTEXT(COUNTIF(A1:A6,E1:E3),1)", "{3;2;0}"},
		{"ARRAYTOTEXT(COUNTIF(A1:A6,{\"a\",\"b\"}),1)", "{3,2}"},
		{"ARRAYTOTEXT(COUNTIFS(A1:A6,E1:E3,C1:C6,\">10\"),1)", "{2;2;0}"},
		{"ARRAYTOTEXT(COUNTIFS(A1:A6,{\"a\",\"b\"}),1)", "{3,2}"},
		{"ARRAYTOTEXT(SUMIF(A1:A6,E1:E3,C1:C6),1)", "{90;80;0}"},
		{"ARRAYTOTEXT(SUMIF(A1:A6,{\"a\",\"b\"},C1:C6),1)", "{90,80}"},
		{"ARRAYTOTEXT(SUMIF(C1:C6,\">\"&C4:C5),1)", "{110;60}"},
		{"ARRAYTOTEXT(SUMIFS(C1:C6,A1:A6,E1:E3),1)", "{90;80;0}"},
		{"ARRAYTOTEXT(SUMIFS(C1:C6,A1:A6,{\"a\",\"b\"}),1)", "{90,80}"},
		{"ARRAYTOTEXT(AVERAGEIF(A1:A6,E1:E3,C1:C6),1)", "{30;40;#DIV/0!}"},
		{"ARRAYTOTEXT(AVERAGEIF(A1:A6,{\"a\",\"b\"},C1:C6),1)", "{30,40}"},
		{"ARRAYTOTEXT(AVERAGEIFS(C1:C6,A1:A6,E1:E3),1)", "{30;40;#DIV/0!}"},
		{"ARRAYTOTEXT(AVERAGEIFS(C1:C6,A1:A6,{\"a\",\"b\"}),1)", "{30,40}"},
		{"ARRAYTOTEXT(MAXIFS(C1:C6,A1:A6,E1:E3),1)", "{50;60;0}"},
		{"ARRAYTOTEXT(MAXIFS(C1:C6,A1:A6,{\"a\",\"b\"}),1)", "{50,60}"},
		{"ARRAYTOTEXT(MINIFS(C1:C6,A1:A6,E1:E3),1)", "{10;20;0}"},
		{"ARRAYTOTEXT(MINIFS(C1:C6,A1:A6,{\"a\",\"b\"}),1)", "{10,20}"},

		// An error is a criterion as another, and an empty cell is 0.
		{"ARRAYTOTEXT(COUNTIF(A1:A6,{\"a\";#N/A}),1)", "{3;0}"},
		{"ARRAYTOTEXT(COUNTIF(B1:B7,F1:F3),1)", "{3;3;0}"},
		{"ARRAYTOTEXT(COUNTIF(A1:A8,{\"\",\"<>\",\"?\",\"<>a\"}),1)", "{2,6,6,5}"},
		// What is not a range is refused as for a single criterion.
		{"ARRAYTOTEXT(COUNTIF({1,2},{1;2}),1)", "{#VALUE!;#VALUE!}"},

		{"SUM(COUNTIF(A1:A5,{\"a\",\"b\"}))", "4"},
		{"SUMPRODUCT(1/COUNTIF(A1:A5,A1:A5))", "3"},
	})
}

// TestCriteriaCombined checks that several criteria combine element by
// element, a row or a column repeated along the others.
func TestCriteriaCombined(t *testing.T) {
	criteriaCases(t, []struct{ f, want string }{
		{"ARRAYTOTEXT(SUMIFS(C1:C6,A1:A6,{\"a\",\"b\"},B1:B6,{1;2}),1)", "{60,20;30,60}"},
		{"ARRAYTOTEXT(SUMIFS(C1:C6,A1:A6,E1:E2,B1:B6,F1:G1),1)", "{60,30;20,60}"},
		{"ARRAYTOTEXT(SUMIFS(C1:C6,A1:A6,E1:E2,B1:B6,F1:F2),1)", "{60;60}"},
		{"ARRAYTOTEXT(SUMIFS(C1:C6,A1:A6,{\"a\";\"b\";\"c\"},B1:B6,{1;2}),1)", "{60;60;#N/A}"},
		{"ARRAYTOTEXT(COUNTIFS(A1:A6,{\"a\",\"b\",\"c\"},B1:B6,{1,2}),1)", "{2,1,#N/A}"},
		{"ARRAYTOTEXT(COUNTIFS(A1:A6,{\"a\",\"b\"},B1:B6,{1;2;1}),1)", "{2,1;1,1;2,1}"},
	})
}

// TestCriteriaCrossed checks that an ordinary formula takes from a range of
// criteria the one on its own row.
func TestCriteriaCrossed(t *testing.T) {
	s, e := newSource()
	for cell, v := range map[string]any{
		"A1": 7, "A2": 8, "A3": 9, "A4": 9, "A5": 9, "B1": 1, "B2": 20, "B3": 300, "B4": 4000, "B5": 50000,
	} {
		s.set(e, cell, v)
	}
	for _, x := range []struct{ cell, f, want string }{
		{"H1", "SUMIF(A:A,A:A,B:B)", "1"},
		{"H2", "SUMIF(A:A,A:A,B:B)", "20"},
		{"H3", "SUMIF(A:A,A:A,B:B)", "54300"},
		{"I2", "COUNTIF(A1:A5,A1:A5)", "1"},
		{"I3", "COUNTIF(A1:A5,A1:A5)", "3"},
		{"J3", "SUMPRODUCT(1/COUNTIF(A1:A5,A1:A5))", "3"},
	} {
		s.set(e, x.cell, "="+x.f)
		if got := s.show(x.cell); got != x.want {
			t.Errorf("%s =%s: %s, want %s", x.cell, x.f, got, x.want)
		}
	}
	s.dynamic(e, "K1", "COUNTIF(A1:A5,A1:A5)")
	for i, want := range []string{"1", "1", "3", "3", "3"} {
		if got := s.show("K" + string(rune('1'+i))); got != want {
			t.Errorf("K%d: %s, want %s", i+1, got, want)
		}
	}
}

// longBook has rows of numbers in A, texts in B, the row in C.
func longBook(rows int) *mapBook {
	b := book(nil)
	for r := range rows {
		b.cells[[3]int{0, r + 1, 1}] = Num(float64(r / 2))
		b.cells[[3]int{0, r + 1, 2}] = Str("Nom " + string(rune('a'+r%26)) + string(rune('a'+r/26%26)))
		b.cells[[3]int{0, r + 1, 3}] = Num(float64(r + 1))
	}
	return b
}

// TestManyCriteria checks many criteria at once, looked up rather than
// compared with every cell, against each of them alone.
func TestManyCriteria(t *testing.T) {
	b := longBook(120)
	b.cells[[3]int{0, 7, 1}] = Boolean(true)
	b.cells[[3]int{0, 8, 1}] = ErrDiv0
	b.cells[[3]int{0, 9, 1}] = Str("")
	delete(b.cells, [3]int{0, 10, 1})
	b.cells[[3]int{0, 11, 1}] = Str("0")
	for _, f := range []string{
		"COUNTIF(A1:A120,@)", "COUNTIF(A1:A200,\"=\"&@)", "COUNTIF(B1:B120,UPPER(@))", "COUNTIF(A1:A200,\"<>\"&@)",
		"SUMIF(A1:A120,\">\"&@,C1:C120)", "SUMIFS(C1:C120,A1:A120,@,C1:C120,\"<90\")",
		"COUNTIF(B1:B120,@&\"*\")", "MAXIFS(C1:C120,B1:B120,@,A1:A120,\"<30\")",
	} {
		for _, col := range []string{"A", "B", "C"} {
			many := strings.ReplaceAll(f, "@", col+"1:"+col+"120")
			var each []string
			for r := range 120 {
				each = append(each, eval(t, b, English, strings.ReplaceAll(f, "@", col+strconv.Itoa(r+1))).show())
			}
			want := `"` + strings.Join(each, ", ") + `"`
			if got := eval(t, b, English, "ARRAYTOTEXT("+many+")").show(); got != want {
				t.Errorf("%s:\n%s, want\n%s", many, got, want)
			}
		}
	}
}

// TestCriteriaOfWholeColumns checks that criteria of whole columns take the
// time and memory of the cells the sheet holds.
func TestCriteriaOfWholeColumns(t *testing.T) {
	b := longBook(1000)
	for _, f := range []string{"SUM(COUNTIF(A:A,A:A))", "SUM(COUNTIFS(A:A,A:A,C:C,\">0\"))"} {
		v, d, n := measure(t, b, f)
		if got := v.show(); got != "2000" {
			t.Errorf("%s = %s, want 2000", f, got)
		}
		if d > 5*time.Second || n > 16<<20 {
			t.Errorf("%s took %v and %d bytes", f, d, n)
		}
	}
	if v, _, _ := measure(t, b, "COUNTIF(A:A,A:A)"); v.Type != TypeArray || v.Arr.Rows != 1000 || len(v.Arr.Cells) != 1000 {
		t.Errorf("COUNTIF(A:A,A:A) = %s", v.show())
	}
	if testing.Short() {
		return
	}
	long := longBook(20000)
	for _, f := range []string{
		"SUM(COUNTIF(A1:A20000,A1:A20000))", "SUM(COUNTIF(B1:B20000,B1:B20000))",
		"SUM(COUNTIF(A1:A20000,\">\"&C1:C20000))", "SUM(COUNTIFS(A1:A20000,A1:A20000,B1:B20000,B1:B20000))", "SUM(COUNTIF(B1:B20000,A1:A20000&\"*\"))",
	} {
		v, d, n := measure(t, long, f)
		if d > 20*time.Second {
			t.Errorf("%s took %v", f, d)
		}
		t.Logf("%s = %s: %v, %d MB", f, v.show(), d, n>>20)
	}
}
