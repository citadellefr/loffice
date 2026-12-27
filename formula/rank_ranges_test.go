package formula

import (
	"strings"
	"testing"
	"time"
)

// rankBook has the numbers 1 to 9 shuffled in A1:A9, tens and hundreds
// beside them, the line y = 2x+1 in D1:E9, ranks in F1:F3, fractions in
// F4:F5, ties in H1:H5 and nothing in G.
func rankBook() *mapBook {
	cells := map[string]any{
		"F1": 1, "F2": 2, "F3": 3, "F4": 0.25, "F5": 0.75,
		"H1": 5, "H2": 3, "H3": 5, "H4": 1, "H5": 5,
	}
	for i, a := range []int{5, 3, 9, 1, 7, 2, 8, 6, 4} {
		n := string(rune('1' + i))
		cells["A"+n], cells["B"+n], cells["C"+n] = a, 10*(i+1), 100*(i+1)
		cells["D"+n], cells["E"+n] = i+1, 2*(i+1)+1
	}
	return book(cells)
}

// TestRanksOfRanges checks that INDEX, ADDRESS and the functions of ranks and
// percentiles give one result for each value of a range or an array.
func TestRanksOfRanges(t *testing.T) {
	b := rankBook()
	for _, tc := range []struct{ f, want string }{
		{"ARRAYTOTEXT(LARGE(A1:A9,{1,2,3}),1)", "{9,8,7}"},
		{"ARRAYTOTEXT(LARGE(A1:A9,F1:F3),1)", "{9;8;7}"},
		{"ARRAYTOTEXT(SMALL(A1:A9,{1,2,3}),1)", "{1,2,3}"},
		{"ARRAYTOTEXT(SMALL(A1:A9,F1:F3),1)", "{1;2;3}"},
		{"ARRAYTOTEXT(LARGE({1,2,3},{1;2}),1)", "{3;2}"},
		{"SUM(LARGE(A1:A9,{1,2,3}))", "24"},
		{"SUMPRODUCT(SMALL(A1:A9,ROW(A1:A3)))", "6"},
		{"ARRAYTOTEXT(LARGE(A1:A9,{0,1,1.5,10}),1)", "{#NUM!,9,8,#NUM!}"},
		{"ARRAYTOTEXT(SMALL(A1:A9,{1,\"x\"}),1)", "{1,#VALUE!}"},
		{"LARGE(A1:A9,2)", "8"},

		{"ARRAYTOTEXT(RANK(F1:F3,A1:A9),1)", "{9;8;7}"},
		{"ARRAYTOTEXT(RANK({9,1,100},A1:A9),1)", "{1,9,#N/A}"},
		{"ARRAYTOTEXT(RANK({5,3,1},H1:H5),1)", "{1,4,5}"},
		{"ARRAYTOTEXT(RANK({5,3,1},H1:H5,1),1)", "{3,2,1}"},
		{"ARRAYTOTEXT(RANK.EQ(F1:F3,A1:A9,{0;1}),1)", "{9;2;#N/A}"},
		{"ARRAYTOTEXT(RANK.EQ({9,1},A1:A9,1),1)", "{9,1}"},
		{"ARRAYTOTEXT(RANK.AVG({5,3,1},H1:H5),1)", "{2,4,5}"},
		{"ARRAYTOTEXT(RANK.AVG({5,3,1},H1:H5,1),1)", "{4,2,1}"},
		{"ARRAYTOTEXT(RANK({1,2},{1,2}),1)", "{#VALUE!,#VALUE!}"},

		{"ARRAYTOTEXT(PERCENTILE(A1:A9,{0,0.5,1,2}),1)", "{1,5,9,#NUM!}"},
		{"ARRAYTOTEXT(PERCENTILE.INC(A1:A9,F4:F5),1)", "{3;7}"},
		{"ARRAYTOTEXT(PERCENTILE.EXC(A1:A9,{0.1,0.5,0.95}),1)", "{1,5,#NUM!}"},
		{"ARRAYTOTEXT(PERCENTILE.EXC(A1:A9,F4:F5),1)", "{2.5;7.5}"},
		{"ARRAYTOTEXT(QUARTILE(A1:A9,{0,4,5}),1)", "{1,9,#NUM!}"},
		{"ARRAYTOTEXT(QUARTILE(A1:A9,F1:F3),1)", "{3;5;7}"},
		{"ARRAYTOTEXT(QUARTILE.INC(A1:A9,{1,2,3}),1)", "{3,5,7}"},
		{"ARRAYTOTEXT(QUARTILE.EXC(A1:A9,{1,2,3}),1)", "{2.5,5,7.5}"},
		{"ARRAYTOTEXT(PERCENTRANK(A1:A9,{1,5,9,10}),1)", "{0,0.5,1,#N/A}"},
		{"ARRAYTOTEXT(PERCENTRANK.INC(A1:A9,F1:F3),1)", "{0;0.125;0.25}"},
		{"ARRAYTOTEXT(PERCENTRANK(A1:A9,2,{1,3}),1)", "{0.1,0.125}"},
		// An empty cell given as the digits is 0, not the default.
		{"PERCENTRANK(A1:A9,2,G1)", "#NUM!"},
		{"ARRAYTOTEXT(PERCENTRANK(A1:A9,{2,3},G1),1)", "{#NUM!,#NUM!}"},

		{"ARRAYTOTEXT(FORECAST(F1:F3,E1:E9,D1:D9),1)", "{3;5;7}"},
		{"ARRAYTOTEXT(FORECAST.LINEAR({10,20},E1:E9,D1:D9),1)", "{21,41}"},
		{"ARRAYTOTEXT(FORECAST({1,\"x\"},E1:E9,D1:D9),1)", "{3,#VALUE!}"},
		{"ARRAYTOTEXT(FORECAST({1,2},E1:E9,D1:D8),1)", "{#N/A,#N/A}"},

		{"ARRAYTOTEXT(STANDARDIZE({1,2},0,1),1)", "{1,2}"},
		{"ARRAYTOTEXT(STANDARDIZE(F1:F3,2,{1;2;0}),1)", "{-1;0;#NUM!}"},

		{"ARRAYTOTEXT(ADDRESS({1,2},1),1)", `{"$A$1","$A$2"}`},
		{"ARRAYTOTEXT(ADDRESS(F1:F2,{1,2}),1)", `{"$A$1","$B$1";"$A$2","$B$2"}`},
		{"ARRAYTOTEXT(ADDRESS(1,1,{1,4,5}),1)", `{"$A$1","A1",#VALUE!}`},
		{"ARRAYTOTEXT(ADDRESS(F1:F2,1,4,TRUE,\"s\"),1)", `{"s!A1";"s!A2"}`},
		{"ADDRESS(1,1,G1)", "#VALUE!"},
		{"ARRAYTOTEXT(ADDRESS({1,2},1,G1),1)", "{#VALUE!,#VALUE!}"},

		{"ARRAYTOTEXT(INDEX(A1:C9,{1;3},{1,2}),1)", "{5,10;9,30}"},
		{"ROWS(INDEX(A1:C9,{1;3},{1,2}))", "2"},
		{"COLUMNS(INDEX(A1:C9,{1;3},{1,2}))", "2"},
		{"SUM(INDEX(A1:C9,{1;3},{1,2}))", "54"},
		{"ARRAYTOTEXT(INDEX(A1:C9,{1,2,3},1),1)", "{5,3,9}"},
		{"ARRAYTOTEXT(INDEX(A1:C9,F1:F3,2),1)", "{10;20;30}"},
		{"ARRAYTOTEXT(INDEX(A1:C1,{1,3}),1)", "{5,100}"},
		{"ARRAYTOTEXT(INDEX({5,6,7},{3,1}),1)", "{7,5}"},
		{"ARRAYTOTEXT(INDEX({1,2;3,4},{2,1},1),1)", "{3,1}"},
		{"ARRAYTOTEXT(INDEX(A1:A9,{1,10,-1}),1)", "{5,#REF!,#VALUE!}"},
		{"ARRAYTOTEXT(INDEX({1,2;3,4},{1,3},1),1)", "{1,#REF!}"},
		// A whole row for each of several values gives its first value.
		{"ARRAYTOTEXT(INDEX(A1:C9,{1,2},0),1)", "{5,3}"},

		// The ranks of a range: its row or column numbers, all of them.
		{"ARRAYTOTEXT(ROW(A2:B4),1)", "{2;3;4}"},
		{"ARRAYTOTEXT(COLUMN(B2:D4),1)", "{2,3,4}"},
		{"ARRAYTOTEXT(ROW(A2:C2),1)", "{2}"},
		{"ROWS(ROW(1:100))", "100"},
		{"COLUMNS(COLUMN(A:J))", "10"},
		// Whole columns and rows stop at the cells the sheet holds.
		{"SUMPRODUCT(ROW(A:A)^0)", "9"},
		{"SUMPRODUCT(COLUMN(1:1)^0)", "8"},
		// ROWS and COLUMNS count the reference itself.
		{"ROWS(ROW(A:A))", "1048576"},
		{"COLUMNS(COLUMN(1:1))", "16384"},
		{"SUMPRODUCT((A:A>8)*ROW(A:A))", "3"},

		// A row and a column alone make a reference, 0 or none a whole line.
		{"SUM(A1:INDEX(A:A,5))", "25"},
		{"ROW(INDEX(A:A,7))", "7"},
		{"ARRAYTOTEXT(INDEX(A1:C9,2,0),1)", "{3,20,200}"},
		{"ARRAYTOTEXT(INDEX(A1:C9,2,),1)", "{3,20,200}"},
		{"SUM(INDEX(A1:C9,0,2))", "450"},
		{"SUM(INDEX(A1:C9,,2))", "450"},
	} {
		if got := strings.Trim(eval(t, b, English, tc.f).show(), `"`); got != tc.want {
			t.Errorf("%s = %s, want %s", tc.f, got, tc.want)
		}
	}

	t.Run("ordinary", func(t *testing.T) {
		s, e := newSource()
		for i, a := range []int{5, 4, 2, 1, 3} {
			n := string(rune('1' + i))
			s.set(e, "A"+n, a)
			s.set(e, "B"+n, 10*(i+1))
		}
		for _, x := range []struct{ cell, f, want string }{
			{"H3", "INDEX(B1:B5,A1:A5)", "20"},
			{"I3", "RANK(A1:A5,A1:A5)", "4"},
			{"J3", "LARGE(B1:B5,A1:A5)", "40"},
		} {
			s.set(e, x.cell, "="+x.f)
			if got := s.show(x.cell); got != x.want {
				t.Errorf("%s =%s: %s, want %s", x.cell, x.f, got, x.want)
			}
		}
	})

	t.Run("long", func(t *testing.T) {
		const rows = 20000
		b := book(nil)
		for r := range rows {
			b.cells[[3]int{0, r + 1, 1}] = Num(float64((r*7919)%rows + 1))
		}
		sum := "200010000" // 1 + 2 + … + 20000
		for _, f := range []string{
			"SUM(LARGE(A1:A20000,ROW(A1:A20000)))",
			"SUM(SMALL(A1:A20000,ROW(A1:A20000)))",
			"SUM(RANK(A1:A20000,A1:A20000))",
			"SUM(PERCENTILE(A1:A20000,(ROW(A1:A20000)-1)/19999))",
			"SUM(ROUND(1+19999*PERCENTRANK(A1:A20000,A1:A20000,9),0))",
		} {
			start := time.Now()
			got := eval(t, b, English, f).show()
			d := time.Since(start)
			t.Logf("%s: %v", f, d)
			if got != sum {
				t.Errorf("%s = %s, want %s", f, got, sum)
			}
			if d > 5*time.Second {
				t.Errorf("%s took %v", f, d)
			}
		}
	})
}
