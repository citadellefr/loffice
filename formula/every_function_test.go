package formula

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// oneResult are the arguments, all of them or those numbered from 1 after a
// colon, of which several values make one result, and why. An argument that
// repeats is there up to the second after those required.
var oneResult = []struct{ why, functions string }{
	{"aggregates: all their values make one result",
		"SUM COUNT COUNTA COUNTBLANK PRODUCT SUMSQ AVERAGE AVERAGEA MEDIAN MODE MODE.SNGL MIN " +
			"MINA MAX MAXA STDEV STDEVP STDEVA STDEVPA STDEV.S STDEV.P VAR VARP VARA VARPA VAR.S " +
			"VAR.P AVEDEV DEVSQ GEOMEAN HARMEAN KURT SKEW GCD LCM MULTINOMIAL AND OR XOR CONCAT " +
			"ARRAYTOTEXT:1 SUMPRODUCT TEXTJOIN:3,4,5 SUBTOTAL:2,3,4 AGGREGATE:3,4,5 NPV:2,3,4"},
	{"the data a value is looked for, ranked or calculated in",
		"LARGE:1 SMALL:1 TRIMMEAN:1 QUARTILE:1 QUARTILE.INC:1 QUARTILE.EXC:1 PERCENTILE:1 " +
			"PERCENTILE.INC:1 PERCENTILE.EXC:1 PERCENTRANK:1 PERCENTRANK.INC:1 RANK:2 RANK.EQ:2 " +
			"RANK.AVG:2 VLOOKUP:2 HLOOKUP:2 LOOKUP:2,3 MATCH:2 XMATCH:2 XLOOKUP:2,3 INDEX:1 COUNTIF:1 " +
			"COUNTIFS:1,3 SUMIF:1,3 SUMIFS:1,2,4 AVERAGEIF:1,3 AVERAGEIFS:1,2,4 MINIFS:1,2,4 " +
			"MAXIFS:1,2,4 CORREL PEARSON RSQ SLOPE INTERCEPT COVAR COVARIANCE.P COVARIANCE.S CHITEST " +
			"CHISQ.TEST SUMX2MY2 SUMX2PY2 SUMXMY2 TTEST:1,2 T.TEST:1,2 FORECAST:2,3 " +
			"FORECAST.LINEAR:2,3 IRR:1 MIRR:1 XIRR:1,2 XNPV:2,3 FVSCHEDULE:2 SERIESSUM:4"},
	{"the days off, one list for all the dates",
		"NETWORKDAYS:3 NETWORKDAYS.INTL:4 WORKDAY:3 WORKDAY.INTL:4"},
	{"the separators, which all apply to each text",
		"TEXTJOIN:1 TEXTBEFORE:2 TEXTAFTER:2 TEXTSPLIT:2,3"},
	{"a table goes in or comes out whole, and a cell of a result holds no array: an option has its first value",
		"MDETERM MINVERSE MMULT TRANSPOSE FREQUENCY MUNIT LINEST LOGEST TREND:2,4 GROWTH:2,4 " +
			"FILTER:2,3 SORT:2,3,4 SORTBY:2,3,4 UNIQUE:2,3 TAKE DROP EXPAND CHOOSEROWS CHOOSECOLS " +
			"VSTACK:2,3 HSTACK:2,3 TOCOL TOROW WRAPROWS WRAPCOLS"},
	{"dimensions and options of a table made: no source tells what Excel does of an array, the first value counts",
		"SEQUENCE RANDARRAY MAKEARRAY:1,2"},
	{"LAMBDA and the functions that call one, and the names of LET",
		"LAMBDA LET ISOMITTED MAP BYROW BYCOL REDUCE SCAN MAKEARRAY:3"},
	{"what is chosen is given as it is, here not chosen or a range left a range",
		"IF:2,3 IFERROR:2 IFNA:2 IFS:2,3,4 SWITCH:3,4,5 CHOOSE:2,3,4 XLOOKUP:4"},
	{"give a reference, or for an array of arguments a table of references, #VALUE! unless a function reads it",
		"OFFSET INDIRECT"},
	{"take a reference, not values, and tell of it as a whole or, ROW, COLUMN and ISFORMULA, of each cell",
		"AREAS ROW COLUMN ROWS COLUMNS CELL:2 FORMULATEXT ISFORMULA ISREF SHEET SHEETS " +
			"ANCHORARRAY SINGLE"},
	{"Excel tells of an array as a whole (TYPE is 64), and N and T read the first cell of a range",
		"TYPE N T"},
}

// spreads tells whether a function gives one result for each value of its
// argument i, an array or, unless it refuses them, a range.
func spreads(t *testing.T, b Book, name string, i int) bool {
	t.Helper()
	f := functions[name]
	shape := func(n int, arg string) (int, int) {
		args := slices.Repeat([]string{"2"}, n)
		args[i] = arg
		v, _, _ := measure(t, b, name+"("+strings.Join(args, ",")+")")
		if v.Type != TypeArray {
			return 1, 1
		}
		return v.Arr.Rows, v.Arr.Cols
	}
	least := max(f.min, i+1)
	for n := least; n <= least+1 && (f.max < 0 || n <= f.max); n++ {
		ok := true
		for _, a := range []struct {
			array, area string
			rows, cols  int
		}{{"{1;2;3}", "A1:A3", 3, 1}, {"{1,2,3}", "A1:C1", 1, 3}} {
			rows, cols := shape(n, a.array)
			ok = ok && rows == a.rows && cols == a.cols
			if class(name, i, n) != 't' {
				rows, cols = shape(n, a.area)
				ok = ok && rows == a.rows && cols == a.cols
			}
		}
		if ok {
			return true
		}
	}
	return false
}

// TestEveryFunctionOfRanges checks that every function gives one result for
// each value of each of its arguments, but those of oneResult.
func TestEveryFunctionOfRanges(t *testing.T) {
	listed := map[string]bool{} // "LARGE:1", or "SUM" for all its arguments
	for _, g := range oneResult {
		for _, f := range strings.Fields(g.functions) {
			name, args, _ := strings.Cut(f, ":")
			if functions[name] == nil {
				t.Errorf("%s is listed and is no function", name)
			}
			for _, i := range strings.Split(args, ",") {
				listed[strings.TrimSuffix(name+":"+i, ":")] = true
			}
		}
	}
	b := book(map[string]any{"A1": 1, "A2": 2, "A3": 3, "B1": 2, "C1": 3})
	for name, f := range functions {
		most := f.max
		if most < 0 || most > 12 {
			most = f.min + 2
		}
		var some bool
		for i := range most {
			arg := fmt.Sprintf("%s:%d", name, i+1)
			switch each := spreads(t, b, name, i); {
			case !each && !listed[name] && !listed[arg]:
				t.Errorf("%s gives one result for several values: declare the argument (byValue, classes) or list it in oneResult with the reason", arg)
			case each && listed[arg]:
				t.Errorf("%s is listed and gives one result for each value", arg)
			case !each:
				some = true
			}
		}
		if listed[name] && !some {
			t.Errorf("%s is listed and gives one result for each value", name)
		}
	}
}
