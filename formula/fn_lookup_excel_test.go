package formula

import (
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"
)

// The values expected are those Excel saved in the corpus
// (poi/FormulaEvalTestData_Copy.xlsx, libreoffice/forum-mso-en4-134670.xlsx).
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
