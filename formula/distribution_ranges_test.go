package formula

import (
	"strconv"
	"strings"
	"testing"
)

// TestDistributionsOfRanges checks that every argument of the statistical
// laws and of their inverses, and the tails and type of T.TEST, give one
// result for each value of a range or of an array.
func TestDistributionsOfRanges(t *testing.T) {
	const (
		prob  = "0.1 0.5 0.9"
		x     = "0.5 1 2"
		count = "1 2 3"
		size  = "5 6 7"
		df    = "3 4 5"
		scale = "1 2 3"
		cum   = "TRUE FALSE TRUE"
		share = "0.2 0.4 0.6"
		low   = "0 0.1 0.2"
		high  = "3 4 5"
		sides = "1 2 1"
		kinds = "1 2 3"
	)
	series := []string{"F1:F5", "G1:G5"}
	for _, tc := range []struct {
		name  string
		fixed []string // the series, taken whole
		args  []string // three values for each argument
	}{
		{"BETADIST", nil, []string{x, scale, df, low, high}},
		{"BETA.DIST", nil, []string{x, scale, df, cum, low, high}},
		{"BINOMDIST", nil, []string{count, size, share, cum}},
		{"BINOM.DIST", nil, []string{count, size, share, cum}},
		{"CHIDIST", nil, []string{x, df}},
		{"CHISQ.DIST", nil, []string{x, df, cum}},
		{"CHISQ.DIST.RT", nil, []string{x, df}},
		{"CONFIDENCE", nil, []string{share, scale, size}},
		{"CONFIDENCE.NORM", nil, []string{share, scale, size}},
		{"CONFIDENCE.T", nil, []string{share, scale, size}},
		{"EXPONDIST", nil, []string{x, scale, cum}},
		{"EXPON.DIST", nil, []string{x, scale, cum}},
		{"FDIST", nil, []string{x, df, size}},
		{"F.DIST", nil, []string{x, df, size, cum}},
		{"F.DIST.RT", nil, []string{x, df, size}},
		{"GAMMADIST", nil, []string{x, df, scale, cum}},
		{"GAMMA.DIST", nil, []string{x, df, scale, cum}},
		{"LOGNORMDIST", nil, []string{x, low, scale}},
		{"LOGNORM.DIST", nil, []string{x, low, scale, cum}},
		{"NORMDIST", nil, []string{x, low, scale, cum}},
		{"NORM.DIST", nil, []string{x, low, scale, cum}},
		{"NORMINV", nil, []string{prob, low, scale}},
		{"NORM.INV", nil, []string{prob, low, scale}},
		{"NORMSDIST", nil, []string{x}},
		{"NORM.S.DIST", nil, []string{x, cum}},
		{"NORMSINV", nil, []string{prob}},
		{"NORM.S.INV", nil, []string{prob}},
		{"POISSON", nil, []string{count, scale, cum}},
		{"POISSON.DIST", nil, []string{count, scale, cum}},
		{"TDIST", nil, []string{x, df, sides}},
		{"T.DIST", nil, []string{x, df, cum}},
		{"T.DIST.2T", nil, []string{x, df}},
		{"T.DIST.RT", nil, []string{x, df}},
		{"TINV", nil, []string{prob, df}},
		{"T.INV", nil, []string{prob, df}},
		{"T.INV.2T", nil, []string{prob, df}},
		{"T.TEST", series, []string{sides, kinds}},
		{"TTEST", series, []string{sides, kinds}},
	} {
		for i := range tc.args {
			// The column C holds the values of the argument taken.
			vals := strings.Fields(tc.args[i])
			cells := map[string]any{}
			for r, v := range []int{3, 5, 4, 8, 9} {
				cells["F"+strconv.Itoa(r+1)] = v
				cells["G"+strconv.Itoa(r+1)] = []int{6, 19, 3, 2, 14}[r]
			}
			for r, v := range vals {
				var cell any = v == "TRUE"
				if n, err := strconv.ParseFloat(v, 64); err == nil {
					cell = n
				}
				cells["C"+strconv.Itoa(r+1)] = cell
			}
			b := book(cells)
			call := func(arg string) string {
				args := append([]string{}, tc.fixed...)
				for j, a := range tc.args {
					if j == i {
						args = append(args, arg)
					} else {
						args = append(args, strings.Fields(a)[0])
					}
				}
				return tc.name + "(" + strings.Join(args, ",") + ")"
			}
			var each []string
			for _, v := range vals {
				each = append(each, strings.Trim(dateText(t, b, call(v)), "{}"))
			}
			if strings.Contains(strings.Join(each, ""), "#") {
				t.Errorf("%s on single values: %v", call("@"), each)
			}
			want := "{" + strings.Join(each, ";") + "}"
			for _, arg := range []string{"C1:C3", "+C1:C3", "{" + strings.Join(vals, ";") + "}"} {
				if got := dateText(t, b, call(arg)); got != want {
					t.Errorf("%s = %s, want %s", call(arg), got, want)
				}
			}
		}
	}

	b := book(map[string]any{
		"A1": 1, "A2": 2, "A3": 3,
		"F1": 3, "F2": 5, "F3": 4, "F4": 8, "F5": 9,
		"G1": 6, "G2": 19, "G3": 3, "G4": 2, "G5": 14,
	})
	one := func(f string) string { return strings.Trim(dateText(t, b, f), "{}") }

	whole := func(f string) Value {
		x, err := Parse(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		return (&Context{Book: b, Row: 20, Col: 10, Locale: English}).Eval(x)
	}

	// A row and a column make a table.
	f := "NORM.DIST({0,1,2},0,{1;2},TRUE)"
	var rows []string
	for _, sd := range []string{"1", "2"} {
		var row []string
		for _, x := range []string{"0", "1", "2"} {
			row = append(row, one("NORM.DIST("+x+",0,"+sd+",TRUE)"))
		}
		rows = append(rows, strings.Join(row, ","))
	}
	if got, want := one(f), strings.Join(rows, ";"); got != want {
		t.Errorf("%s = %s, want %s", f, got, want)
	}
	if v := whole(f); v.Type != TypeArray || v.Arr.Rows != 2 || v.Arr.Cols != 3 {
		t.Errorf("%s is not 2 rows of 3: %v", f, v)
	}

	// An invalid value or an error is that of its own cell.
	for _, tc := range []struct{ f, at, bad, want string }{
		{"NORM.DIST(1,0,@,TRUE)", "{1;0;2}", "0", "#NUM!"},
		{"NORM.S.INV(@)", "{0.2;1.5;0.4}", "1.5", "#NUM!"},
		{"BINOM.DIST(@,5,0.5,TRUE)", "{1;6;2}", "6", "#NUM!"},
		{"BETADIST(@,2,3)", "{0.5;2;0.6}", "2", "#NUM!"},
		{"T.INV(0.5,@)", "{3;0;4}", "0", "#NUM!"},
		{"T.TEST(F1:F5,G1:G5,@,2)", "{1;3;2}", "3", "#NUM!"},
		{"T.TEST(F1:F5,G1:G5,2,@)", "{1;4;2}", "4", "#NUM!"},
		{"POISSON(@,2,TRUE)", "{1;\"x\";2}", "\"x\"", "#VALUE!"},
	} {
		vals := strings.Split(strings.Trim(tc.at, "{}"), ";")
		for i, v := range vals {
			if v == tc.bad {
				vals[i] = tc.want
			} else {
				vals[i] = one(strings.ReplaceAll(tc.f, "@", v))
			}
		}
		f := strings.ReplaceAll(tc.f, "@", tc.at)
		if got, want := one(f), strings.Join(vals, ";"); got != want {
			t.Errorf("%s = %s, want %s", f, got, want)
		}
	}

	// The bounds of BETADIST: those left out are 0 and 1, a blank cell is 0.
	for _, tc := range []struct{ f, want string }{
		{"BETADIST(0.5,2,3,,)", "0.6875"},
		{"BETADIST(0.5,2,3,Z1,Z1)", "#NUM!"},
		{"BETADIST({0.5;0.5},2,3,Z1,Z1)", "#NUM!;#NUM!"},
		{"BETADIST(0.5,2,3,Z1,{1;0})", "0.6875;#NUM!"},
		{"BETA.DIST(0.5,2,3,TRUE,Z1,Z1)", "#NUM!"},
		{"BETA.DIST({0.5;0.5},2,3,TRUE)", "0.6875;0.6875"},
	} {
		if got := one(tc.f); got != tc.want {
			t.Errorf("%s = %s, want %s", tc.f, got, tc.want)
		}
	}

	// The series of a test, of TREND and of GROWTH are taken whole.
	for _, tc := range []struct{ f, like string }{
		{"T.TEST(F1:F5,G1:G5,{2,2},1)", "T.TEST({3,5,4,8,9},{6,19,3,2,14},2,1)"},
		{"TREND(F1:F3,A1:A3,{4;5},TRUE)", "TREND({3;5;4},{1;2;3},{4;5})"},
		{"GROWTH(F1:F3,A1:A3,{4;5},TRUE)", "GROWTH({3;5;4},{1;2;3},{4;5})"},
	} {
		want := one(tc.like)
		if strings.HasPrefix(tc.f, "T.TEST") {
			want += "," + want
		}
		if got := one(tc.f); got != want {
			t.Errorf("%s = %s, want %s", tc.f, got, want)
		}
	}
	if got := one("T.TEST(F1:F5,G1:G4,{1,2},1)"); got != "#N/A,#N/A" {
		t.Errorf("paired series of unlike lengths: %s", got)
	}

	// A whole column stops at what it holds.
	v := whole("NORM.S.DIST(A:A,TRUE)")
	if v.Type != TypeArray || v.Arr.held() > 10 {
		t.Errorf("NORM.S.DIST(A:A,TRUE) holds too much: %v", v.Type)
	}

	// An ordinary formula takes the cell of its own row.
	s, e := ordinarySource()
	s.set(e, "H3", "=NORM.S.DIST(A1:A5,TRUE)")
	s.set(e, "I3", "=NORM.S.DIST(3,TRUE)")
	s.set(e, "I4", "=NORM.S.DIST(4,TRUE)")
	if got, want := s.show("H3"), s.show("I3"); got != want || got == s.show("I4") {
		t.Errorf("H3 = %s, want that of row 3, %s", got, want)
	}
}
