package formula

import "testing"

// TestExcelDatesAndAggregates holds values Excel saved in the workbooks of the
// corpus, mostly poi/FormulaEvalTestData_Copy.xlsx.
func TestExcelDatesAndAggregates(t *testing.T) {
	run := func(name string, cells map[string]any, at, f, want string) {
		t.Run(name, func(t *testing.T) {
			s, e := newSource()
			e.opt.Locale = English
			for cell, v := range cells {
				s.set(e, cell, v)
			}
			s.set(e, at, "="+f)
			if got := s.show(at); got != want {
				t.Errorf("%s =%s: %s, want %s", at, f, got, want)
			}
		})
	}
	// The 29th of February 1900 counts in the days of DATE.
	run("DATE 29 February 1900", nil, "B1", "DATE(1900,2,29)", "60")
	run("DATE days past February 1900", nil, "B1", "DATE(1900,1,22222)", "22222")
	run("DATE day before March 1900", nil, "B1", "DATE(1900,3,0)", "60")

	texts := map[string]any{"E15": `="1"`, "E16": `="1.1"`, "E17": `="2.99999"`}
	run("DEVSQ without numbers", texts, "H1", "DEVSQ(E15:E17)", "#NUM!")
	run("DEVSQ one number", map[string]any{"C9": `=1.1`}, "H1", "DEVSQ(D7:D9,C9)", "0")

	// J418:J421 read on row 420 is J420, the text "$1.00".
	run("DOLLAR of a currency text", map[string]any{"E15": `="1"`, "J420": "=DOLLAR(E15)", "J421": 1},
		"L420", "DOLLAR(J418:J421)", `"$1.00"`)

	run("LARGE of a written boolean", nil, "B1", "LARGE(TRUE,1)", "1")
	run("LARGE of a written text", nil, "B1", `LARGE("2.3",1)`, "2.3")
	run("SMALL of a written text", nil, "B1", `SMALL("2.3",1)`, "2.3")
	run("LARGE of a cell's boolean", map[string]any{"A1": "=TRUE"}, "B1", "LARGE(A1,1)", "#NUM!")

	run("SUMPRODUCT of single cells with a text", map[string]any{"G1330": "4", "I1330": 2},
		"J1328", "SUMPRODUCT(G1330:G1330,I1330:I1330)", "#VALUE!")
	run("SUMPRODUCT of ranges with a text", map[string]any{"A1": "4", "A2": 3, "B1": 2, "B2": 5},
		"C1", "SUMPRODUCT(A1:A2,B1:B2)", "15")

	// Of the values found most often, the first of the data is the mode,
	// not the first to be found twice: functions-excel-2010.xlsx, Sheet2!O17.
	mode := map[string]any{}
	for i, v := range []string{"15", "77", "0", "28", "27.999999999999996", "28", "77", "53", "34"} {
		mode["F"+string(rune('1'+i))] = "=" + v
	}
	run("AGGREGATE mode of a tie", mode, "O17", "AGGREGATE(13,4,F1:F9)", "77")
	run("MODE of a tie", mode, "O18", "MODE(F1:F9)", "77")

	// ROUND reads its number with 15 digits before it scales it:
	// functions-excel-2010.xlsx, Sheet2!L44 compares it with what Excel saved.
	run("ROUND of a long number", nil, "B1", "ROUND(939.01382419233744,12)=939.013824192337", "TRUE")
	run("ROUND half of a written decimal", nil, "B1", "ROUND(2.675,2)", "2.68")

	// TYPE takes a value, so a plain range is read on the formula's row.
	run("TYPE of a range", map[string]any{"A1": 1, "A2": 2}, "B2", "TYPE(A1:A2)", "1")
	run("TYPE of a range off its rows", map[string]any{"A1": 1, "A2": 2}, "B5", "TYPE(A1:A2)", "16")
	run("TYPE of an array", nil, "B1", "TYPE({1,2})", "64")
	t.Run("TYPE of a spill", func(t *testing.T) {
		s, e := newSource()
		s.dynamic(e, "G5", "SEQUENCE(2)")
		for cell, f := range map[string]string{"A5": "TYPE(_xlfn.ANCHORARRAY(G5))", "A6": "TYPE(G5#)"} {
			s.set(e, cell, "="+f)
			if got := s.show(cell); got != "64" {
				t.Errorf("%s =%s: %s, want 64", cell, f, got)
			}
		}
		// Excel shows no "@" there.
		s.set(e, "B5", "=FORMULATEXT(A5)")
		if got, want := s.show("B5"), Str("=TYPE(G5#)").show(); got != want {
			t.Errorf("text of A5: %s, want %s", got, want)
		}
	})
}

// TestExcelArgumentsOfCells covers ROMAN's form read in a cell, and a whole
// column given to a dynamic formula.
func TestExcelArgumentsOfCells(t *testing.T) {
	s, e := newSource()
	s.set(e, "A1", "=TRUE")
	s.set(e, "B1", "=ROMAN(499,A1)")
	s.set(e, "B2", "=ROMAN(499,TRUE)")
	if got := s.show("B1") + s.show("B2"); got != `"LDVLIV""CDXCIX"` {
		t.Errorf("ROMAN: %s", got)
	}
	s.set(e, "D1", 3)
	s.set(e, "D3", 14)
	s.dynamic(e, "E1", `CONCAT(ROMAN(D:D))`)
	if got := s.show("E1"); got != `"IIIXIV"` {
		t.Errorf("CONCAT(ROMAN(D:D)): %s", got)
	}
}
