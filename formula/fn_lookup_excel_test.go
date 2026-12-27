package formula

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The cases rebuild, on a small book, behaviours told from the values Excel
// saved in the corpus (poi/FormulaEvalTestData_Copy.xlsx,
// libreoffice/forum-mso-en4-134670.xlsx). Not every formula nor every value
// expected is in these files: some are written from Excel's rules.
func TestCorpusLookupAndPairs(t *testing.T) {
	b := book(map[string]any{
		// A header row with a blank at its end, then the row searched
		// into: B1:H1, B6:H6.
		"B1": "INTEGRAL", "C1": "DOUBLE", "D1": "BLANK", "E1": "STRING", "F1": "REF", "G1": "AREA (rows)",
		"B6": 9999999999.0, "C6": 2.99999, "E6": " beginsWithSpace", "F6": 0.0, "G6": "blanksIncl",
		"C9": 1.1, "E9": "sp ace s",
		// Pairs of numbers.
		"A11": 0.0, "A12": 1.0, "A13": 2.0,
		"B11": 1.001, "C11": 2.999, "D11": 3.5,
		"B12": true, "C12": -1.1,
		"A14": "0.000001", "A15": "1",
		"B14": 1.1, "B15": 2.0,
		"C14": 1.0, "C15": "#REF!",
		// MODE and FREQUENCY.
		"E11": 2.0, "F11": "1.1",
	})
	for _, c := range []struct{ name, f, want string }{
		{"HLOOKUP in an unsorted row", `HLOOKUP("STRING",B1:H9,6,TRUE)`, `" beginsWithSpace"`},
		{"LOOKUP past cells of another type", `LOOKUP("DOUBLE",C1:G1,C9:G9)`, "1.1"},
		{"MATCH stops on an equal key", `MATCH(2,{1,2,9,0,3},1)`, "2"},
		{"MATCH takes the last of equal keys", `MATCH(2,{1,2,2,2,2,2,3},1)`, "6"},
		{"SUMX2MY2 of a column and a row", `ROUND(SUMX2MY2(A11:A13,B11:D11),6)`, "-17.246002"},
		{"SUMX2PY2 of a column and a row", `ROUND(SUMX2PY2(A11:A13,B11:D11),6)`, "27.246002"},
		{"SUMX2PY2 of an area and a column", `SUMX2PY2({1,2;3,4},{1;1;1;1})`, "34"},
		{"SUMXMY2 with no pair of numbers", `SUMXMY2(A14:A15,B14:B15)`, "#DIV/0!"},
		{"SUMX2MY2 of booleans and blanks", `SUMX2MY2(B12:D12,B12:B14)`, "#DIV/0!"},
		{"SUMXMY2 with an error cell", `SUMXMY2(C14:C15,B14:B15)`, "#REF!"},
		{"MODE of a blank cell", `MODE(E11,2,D7)`, "#VALUE!"},
		{"MODE of a text given", `MODE(2,"1",2)`, "#VALUE!"},
		{"MODE of a text cell", `MODE(F11,2,2)`, "#VALUE!"},
		{"MODE of an error cell", `MODE(1,C15,"1")`, "#REF!"},
		{"MODE of a range skips what is no number", `MODE(E11:F11,2)`, "2"},
		{"FREQUENCY of a lone text", `SUM(FREQUENCY("",{1,2}))`, "#VALUE!"},
		{"FREQUENCY of a lone boolean", `SUM(SIGN(FREQUENCY(IFERROR(IF(E11=1,3),""),{1,2,3})))`, "#VALUE!"},
		{"FREQUENCY of a lone number", `SUM(SIGN(FREQUENCY(IFERROR(IF(E11=2,3),""),{1,2,3})))`, "1"},
		{"FREQUENCY of a text cell", `SUM(FREQUENCY(F11,{1,2}))`, "0"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := eval(t, b, English, c.f).show(); got != c.want {
				t.Errorf("%s = %q, want %q", c.f, got, c.want)
			}
		})
	}
}

// On sorted keys the approximate search finds what a walk through them
// would.
func TestApproximateOnSortedKeys(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	cells := map[string]any{}
	for trial := range 300 {
		n := 1 + r.IntN(40)
		key, up, down := 0, make([]string, n), make([]string, n)
		keys := make([]int, n)
		for i := range keys {
			key += r.IntN(3) / 2 * (1 + r.IntN(3)) // long runs of equal keys
			keys[i] = key
			cells["A"+strconv.Itoa(i+1)] = float64(key)
			cells["B"+strconv.Itoa(i+1)] = float64(i + 1)
		}
		for i := n; i < 45; i++ {
			delete(cells, "A"+strconv.Itoa(i+1))
			delete(cells, "B"+strconv.Itoa(i+1))
		}
		for i := range keys {
			up[i], down[i] = strconv.Itoa(keys[i]), strconv.Itoa(keys[n-1-i])
		}
		b := book(cells)
		for x := -1; x <= key+1; x++ {
			last, smallest := "#N/A", "#N/A"
			for i := range keys {
				if keys[i] <= x {
					last = strconv.Itoa(i + 1)
				}
				if keys[n-1-i] >= x {
					smallest = strconv.Itoa(i + 1)
				}
			}
			value := last
			if last != "#N/A" {
				i, _ := strconv.Atoi(last)
				value = strconv.Itoa(keys[i-1])
			}
			// The column ends in blank cells, the array does not.
			row := strings.Join(up, ",")
			for f, want := range map[string]string{
				"MATCH(" + strconv.Itoa(x) + ",A1:A45,1)":                             last,
				"MATCH(" + strconv.Itoa(x) + ",{" + row + "},1)":                      last,
				"MATCH(" + strconv.Itoa(x) + ",{" + strings.Join(down, ",") + "},-1)": smallest,
				"VLOOKUP(" + strconv.Itoa(x) + ",A1:B45,2,TRUE)":                      last,
				"HLOOKUP(" + strconv.Itoa(x) + ",{" + row + "},1,TRUE)":               value,
				"LOOKUP(" + strconv.Itoa(x) + ",A1:A45,B1:B45)":                       last,
			} {
				if got := eval(t, b, English, f).show(); got != want {
					t.Fatalf("trial %d, keys %v: %s = %s, want %s", trial, keys, f, got, want)
				}
			}
		}
	}
}

// The binary searches of XMATCH and XLOOKUP (search_mode 2 and -2) follow
// match_mode.
func TestBinarySearchModes(t *testing.T) {
	// A ascends and C descends, with runs of equal keys and blanks at
	// their end.
	cells := map[string]any{}
	for i, v := range []int{10, 20, 20, 30, 30, 30, 50} {
		cells["A"+strconv.Itoa(i+1)] = v
		cells["B"+strconv.Itoa(i+1)] = "a" + strconv.Itoa(i+1)
	}
	for i, v := range []int{50, 30, 30, 30, 20, 20, 10} {
		cells["C"+strconv.Itoa(i+1)] = v
		cells["D"+strconv.Itoa(i+1)] = "c" + strconv.Itoa(i+1)
	}
	b := book(cells)
	for _, c := range []struct {
		keys, values, search string
		x, mode, want        int // want is the position found, 0 for none
	}{
		{"A", "B", "2", 20, 0, 3}, {"A", "B", "2", 30, -1, 6}, {"A", "B", "2", 30, 1, 6},
		{"A", "B", "2", 25, 0, 0}, {"A", "B", "2", 25, -1, 3}, {"A", "B", "2", 25, 1, 4},
		{"A", "B", "2", 5, 0, 0}, {"A", "B", "2", 5, -1, 0}, {"A", "B", "2", 5, 1, 1},
		{"A", "B", "2", 60, 0, 0}, {"A", "B", "2", 60, -1, 7}, {"A", "B", "2", 60, 1, 0},
		{"C", "D", "-2", 20, 0, 6}, {"C", "D", "-2", 30, -1, 4}, {"C", "D", "-2", 30, 1, 4},
		{"C", "D", "-2", 25, 0, 0}, {"C", "D", "-2", 25, -1, 5}, {"C", "D", "-2", 25, 1, 4},
		{"C", "D", "-2", 5, 0, 0}, {"C", "D", "-2", 5, -1, 0}, {"C", "D", "-2", 5, 1, 7},
		{"C", "D", "-2", 60, 0, 0}, {"C", "D", "-2", 60, -1, 1}, {"C", "D", "-2", 60, 1, 0},
	} {
		keys, values := c.keys+"1:"+c.keys+"10", c.values+"1:"+c.values+"10"
		args := strconv.Itoa(c.x) + "," + keys
		match, lookup := "#N/A", `"none"`
		if c.want > 0 {
			match = strconv.Itoa(c.want)
			prefix := "a"
			if c.values == "D" {
				prefix = "c"
			}
			lookup = strconv.Quote(prefix + match)
		}
		mode := strconv.Itoa(c.mode)
		for f, want := range map[string]string{
			"XMATCH(" + args + "," + mode + "," + c.search + ")":                        match,
			"XLOOKUP(" + args + "," + values + `,"none",` + mode + "," + c.search + ")": lookup,
		} {
			if got := eval(t, b, English, f).show(); got != want {
				t.Errorf("%s = %s, want %s", f, got, want)
			}
		}
	}

	// Keys of another kind are not stepped over: texts are above numbers, as
	// Excel saved for xlookup.xlsx of the corpus (Sheet2!F2).
	mixed := book(map[string]any{
		"C1": 9700.0, "C2": "xyz", "C3": "xyz", "C4": 160726.0, "C5": 204100.0, "C6": 510300.0,
		"B1": 0.1, "B2": 0.22, "B3": 0.24, "B4": 0.32, "B5": 0.35, "B6": 0.37,
	})
	for formula, want := range map[string]string{
		"XLOOKUP(46523,C1:C6,B1:B6,0,1,2)":  "0.22",
		"XLOOKUP(46523,C1:C6,B1:B6,0,-1,2)": "0.1",
		"XLOOKUP(46523,C1:C6,B1:B6,0,0,2)":  "0",
		"XLOOKUP(46523,C1:C6,B1:B6,0,1,1)":  "0.32",
		"XMATCH(46523,C1:C6,1,2)":           "2",
		"XMATCH(\"xyz\",C1:C6,0,2)":         "3",
		"MATCH(46523,C1:C6,1)":              "1",
		"XMATCH(46523,{510300;9700},1,-2)":  "1",
	} {
		if got := eval(t, mixed, English, formula).show(); got != want {
			t.Errorf("=%s is %s, want %s", formula, got, want)
		}
	}
	// Sorted keys of every length, as a linear search reads them.
	r := rand.New(rand.NewPCG(3, 4))
	for range 3000 {
		n, order := 1+r.IntN(12), 1-2*r.IntN(2)
		sorted := make([]int, n)
		for i := range sorted {
			sorted[i] = r.IntN(8)
		}
		slices.Sort(sorted)
		if order < 0 {
			slices.Reverse(sorted)
		}
		keys := make([]Value, n+r.IntN(4))
		for i, v := range sorted {
			keys[i] = Num(float64(v))
		}
		x := r.IntN(10) - 1
		for _, mode := range []int{0, -1, 1} {
			equal, smaller, larger := -1, -1, -1
			for i, v := range sorted {
				switch {
				case v == x:
					equal = i
				case v < x && (smaller < 0 || v >= sorted[smaller] && (order > 0 || v > sorted[smaller])):
					smaller = i
				case v > x && (larger < 0 || v <= sorted[larger] && (order < 0 || v < sorted[larger])):
					larger = i
				}
			}
			want := equal
			if want < 0 && mode == -1 {
				want = smaller
			}
			if want < 0 && mode == 1 {
				want = larger
			}
			if got := xfind(keys, Num(float64(x)), mode, 2*order); got != want {
				t.Fatalf("xfind(%v, %d, %d, %d) = %d, want %d", sorted, x, mode, 2*order, got, want)
			}
		}
	}
}

func TestReferenceGaps(t *testing.T) {
	b := book(map[string]any{"A1": 1, "A3": 3, "Data!A1": 5})
	for _, c := range []struct{ f, want string }{
		{`ADDRESS(2,3,3,TRUE,"[Book1]Sheet1")`, `"[Book1]Sheet1!$C2"`},
		{`ADDRESS(1,1,1,TRUE,"[1]Data")`, `"[1]Data!$A$1"`},
		{`ADDRESS(1,1,1,TRUE,"[Book1]Sheet 1")`, `"'[Book1]Sheet 1'!$A$1"`},
		{`ADDRESS(1,1,1,TRUE,"[My Book]Sheet1")`, `"'[My Book]Sheet1'!$A$1"`},
		{`ADDRESS(1,1,1,TRUE,"Sheet 1")`, `"'Sheet 1'!$A$1"`},
		// no workbook has an empty name
		{`ADDRESS(1,1,1,TRUE,"[]Sheet1")`, `"'[]Sheet1'!$A$1"`},

		{`ROWS(ROW(A:A))`, "1048576"},
		{`ROWS(ROW(A1:A1048576))`, "1048576"},
		{`COLUMNS(COLUMN(1:1))`, "16384"},
		{`ROWS(ROW(B2:C4))`, "3"},
		{`COLUMNS(COLUMN(B2:C4))`, "2"},
		{`ROWS(ROW(Data!A:A))`, "1048576"},
		{`ROWS(ROW())`, "1"},

		// a lone apostrophe stays in the name of the sheet
		{`INDIRECT("'Data!A1")`, "#REF!"},
		{`INDIRECT("'Datax!A1")`, "#REF!"},
		{`INDIRECT("'Datax!R1C1",FALSE)`, "#REF!"},
		{`INDIRECT("'Data'!A1")`, "5"},

		{`TEXTBEFORE("abc","-",1,0,1)`, `"abc"`},
		{`TEXTAFTER("abc","-",1,0,1)`, `""`},
		{`TEXTBEFORE("abc","-",-1,0,1)`, `""`},
		{`TEXTAFTER("abc","-",-1,0,1)`, `"abc"`},
		{`TEXTBEFORE("a-b","-",2,0,TRUE)`, `"a-b"`},
		{`TEXTAFTER("a-b","-",2,0,1)`, `""`},
		{`TEXTBEFORE("a-b","-",-2,0,1)`, `""`},
		{`TEXTAFTER("a-b","-",-2,0,1)`, `"a-b"`},
		{`TEXTAFTER("a-b","-",1,0,1)`, `"b"`},
		{`TEXTBEFORE("a-b","-",3,0,1)`, "#N/A"},
		{`TEXTAFTER("a-b","-",-3,0,1)`, "#N/A"},
		{`TEXTBEFORE("abc","-",1,0,0)`, "#N/A"},
		{`TEXTBEFORE("abc","-",2,0,1,"x")`, `"x"`},
	} {
		if got := eval(t, b, English, c.f).show(); got != c.want {
			t.Errorf("%s = %s, want %s", c.f, got, c.want)
		}
	}

	// the same once the engine has prepared the formula of a cell
	s, e := newSource()
	s.set(e, "A2", 1)
	p := Pos{0, 1, 2}
	e.SetDynamic(p, `ROWS(ROW(A:A))&"/"&COLUMNS(COLUMN(2:2))`, nil)
	if got := results(e.Recalc([]Pos{p})); got != `[B1="1048576/16384"]` {
		t.Errorf("in a cell: %s", got)
	}
}
