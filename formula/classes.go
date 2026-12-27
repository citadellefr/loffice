package formula

import (
	"slices"
	"strconv"
	"strings"
)

// A formula neither dynamic nor an array one, an ordinary formula, takes a
// single value where it expects one: a range given there is crossed with
// the row or the column of the formula's cell. Where that happens depends
// only on how the formula is written, so ordinary rewrites it once and the
// functions know nothing of it.
//
// classes tells what a function takes as each of its arguments:
//
//	v  a single value: a range is crossed, unless within an a
//	r  a range or an array, as it is
//	a  a range or an array, and nothing beneath it is crossed
//	V  as v, but crossed even within an a
//	R  as r, but what is beneath is crossed even within an a
//	t  a single value or an array, but a range of several cells, never
//	   crossed, is #VALUE!: so do functions of the Analysis ToolPak
//
// The last letter stands for the arguments after it, or the letters in
// parentheses for each pair. A function which is not there takes single
// values.
//
// The functions of byValue give one result for each value of their v, V and
// t arguments.
//
// They are the token classes the file format keeps, V, R and A, as "Microsoft
// Excel File Format" of OpenOffice.org gives them (chapters "Token Classes"
// and "Built-In Function Index") and, for the functions that came later,
// the table of LibreOffice (sc/source/filter/excel/xlformula.cxx).
var classes = map[string]string{
	"SUM": "r", "COUNT": "r", "COUNTA": "r", "COUNTBLANK": "r", "PRODUCT": "r", "SUMSQ": "r",
	"AVERAGE": "r", "AVERAGEA": "r", "MEDIAN": "r", "MODE.SNGL": "r",
	"MIN": "r", "MINA": "r", "MAX": "r", "MAXA": "r",
	"STDEV": "r", "STDEVP": "r", "STDEVA": "r", "STDEVPA": "r", "STDEV.S": "r", "STDEV.P": "r",
	"VAR": "r", "VARP": "r", "VARA": "r", "VARPA": "r", "VAR.S": "r", "VAR.P": "r",
	"AVEDEV": "r", "DEVSQ": "r", "GEOMEAN": "r", "HARMEAN": "r", "KURT": "r", "SKEW": "r",
	"GCD": "r", "LCM": "r", "MULTINOMIAL": "r",
	"AND": "r", "OR": "r", "XOR": "r",
	"LARGE": "rv", "SMALL": "rv", "TRIMMEAN": "rv",
	"QUARTILE": "rv", "QUARTILE.INC": "rv", "QUARTILE.EXC": "rv",
	"PERCENTILE": "rv", "PERCENTILE.INC": "rv", "PERCENTILE.EXC": "rv",
	"PERCENTRANK": "rv", "PERCENTRANK.INC": "rv",
	"RANK": "vrv", "RANK.EQ": "vrv", "RANK.AVG": "vrv",

	"SUMPRODUCT": "a", "MODE": "a", "SUMX2MY2": "a", "SUMX2PY2": "a", "SUMXMY2": "a",
	"CORREL": "a", "PEARSON": "a", "RSQ": "a", "SLOPE": "a", "INTERCEPT": "a",
	"COVAR": "a", "COVARIANCE.P": "a", "COVARIANCE.S": "a", "CHITEST": "a", "CHISQ.TEST": "a",
	"MDETERM": "a", "MINVERSE": "a", "MMULT": "a", "TRANSPOSE": "a", "FREQUENCY": "a",
	"TTEST": "aav", "T.TEST": "aav", "FORECAST": "va", "FORECAST.LINEAR": "va",
	"LINEST": "aav", "LOGEST": "aav", "TREND": "aaav", "GROWTH": "aaav",

	// IF and what chooses as it does go back to crossing: SUMPRODUCT(IF(
	// A1:A3>1,B1:B3)) is known to need an array formula. A branch is given as
	// it is, so SUM(IF(A1:A3>1,B1:B3)) sums the whole of B1:B3.
	"IF": "VR", "IFERROR": "VR", "IFNA": "VR", "CHOOSE": "VR",
	"IFS": "(vr)", "SWITCH": "v(vr)",
	"VLOOKUP": "VrV", "HLOOKUP": "VrV",
	// LOOKUP(2,1/(A1:A3=1),B1:B3) is known to work as an ordinary formula.
	"LOOKUP": "va", "INDEX": "aV",
	"MATCH": "vrv", "XMATCH": "vrv", "XLOOKUP": "vrrrv",
	"OFFSET": "rv",

	"SUMIF": "rvr", "AVERAGEIF": "rvr", "COUNTIF": "rv", "COUNTIFS": "(rv)",
	"SUMIFS": "r(rv)", "AVERAGEIFS": "r(rv)", "MINIFS": "r(rv)", "MAXIFS": "r(rv)",
	// So is AGGREGATE(15,6,A1:A3/(B1:B3=1),1).
	"SUBTOTAL": "vr", "AGGREGATE": "vva",

	"NPV": "vr", "XNPV": "tr", "IRR": "av", "MIRR": "av", "XIRR": "rrv",
	"FVSCHEDULE": "tr", "SERIESSUM": "tttr",
	// The other functions of the Analysis ToolPak refuse a range too, but PMT,
	// which is older, and CUMIPMT and XIRR, which were found to take one:
	// https://exceljet.net/articles/why-some-excel-functions-wont-spill
	"EFFECT": "t", "NOMINAL": "t", "DOLLARDE": "t", "DOLLARFR": "t", "CUMPRINC": "t",
	"ACCRINT": "t", "ACCRINTM": "t", "DISC": "t", "INTRATE": "t", "RECEIVED": "t",
	"COUPDAYBS": "t", "COUPDAYS": "t", "COUPDAYSNC": "t", "COUPNCD": "t", "COUPNUM": "t", "COUPPCD": "t",
	"DURATION": "t", "MDURATION": "t", "PRICE": "t", "PRICEDISC": "t", "YIELD": "t", "YIELDDISC": "t",
	"TBILLEQ": "t", "TBILLPRICE": "t", "TBILLYIELD": "t",
	"NETWORKDAYS": "ttr", "NETWORKDAYS.INTL": "tttr", "WORKDAY": "ttr", "WORKDAY.INTL": "tttr",
	"EDATE": "t", "EOMONTH": "t", "WEEKNUM": "t", "YEARFRAC": "t",
	"BIN2DEC": "t", "BIN2HEX": "t", "BIN2OCT": "t", "DEC2BIN": "t", "DEC2HEX": "t", "DEC2OCT": "t",
	"HEX2BIN": "t", "HEX2DEC": "t", "HEX2OCT": "t", "OCT2BIN": "t", "OCT2DEC": "t", "OCT2HEX": "t",
	"CONVERT": "t", "ERF": "t", "RANDBETWEEN": "t",

	"ROW": "r", "COLUMN": "r", "ROWS": "r", "COLUMNS": "r", "AREAS": "r", "SHEET": "r", "SHEETS": "r",
	"FORMULATEXT": "r", "ISFORMULA": "r", "ISREF": "r", "CELL": "vr", "N": "r", "T": "r",
	"ISEVEN": "t", "ISODD": "t", "SINGLE": "r", "ANCHORARRAY": "r",
	"CONCAT": "r", "TEXTJOIN": "rvr", "ARRAYTOTEXT": "rv", "TEXTBEFORE": "vrv", "TEXTAFTER": "vrv",

	"LET": "r", "LAMBDA": "r", "ISOMITTED": "r",
	"MAP": "a", "BYROW": "a", "BYCOL": "a", "REDUCE": "ra", "SCAN": "ra", "MAKEARRAY": "vva",
	"FILTER": "a", "SORT": "arrv", "SORTBY": "a", "UNIQUE": "av",
	"TAKE": "av", "DROP": "av", "EXPAND": "av", "CHOOSEROWS": "ar", "CHOOSECOLS": "ar",
	"VSTACK": "a", "HSTACK": "a", "TOCOL": "av", "TOROW": "av", "WRAPROWS": "av", "WRAPCOLS": "av",
	"TEXTSPLIT": "vrrv",
}

// class is what a function takes as an argument, i of n.
func class(name string, i, n int) byte {
	if functions[name] == nil {
		return 'r' // a LAMBDA function, given its arguments as they are
	}
	if name == "SWITCH" && i == n-1 && n%2 == 0 {
		return 'r' // the default, after the pairs
	}
	first, pair, pairs := strings.Cut(classes[name], "(")
	switch {
	case i < len(first):
		return first[i]
	case pairs:
		return pair[(i-len(first))%2]
	case first == "":
		return 'v'
	}
	return first[len(first)-1]
}

// kind is how much an expression gives.
type kind int

const (
	one   kind = iota // a single value
	array             // an array
	area              // a range, or what may be one
)

// gives tells which functions give more than a value when none of their
// arguments does. Excel keeps an at sign on those which may give a range,
// INDEX and OFFSET, when a formula was saved ordinary:
// https://support.microsoft.com/office/ce3be07b-0101-4450-a24e-c1c999be2b34
var gives = map[string]kind{
	"INDEX": area, "OFFSET": area, "INDIRECT": area,
	"MMULT": array, "MINVERSE": array, "MUNIT": array, "TRANSPOSE": array, "FREQUENCY": array,
	"LINEST": array, "LOGEST": array, "TREND": array, "GROWTH": array, "TEXTSPLIT": array,
	"MAP": array, "BYROW": array, "BYCOL": array, "REDUCE": array, "SCAN": array, "MAKEARRAY": array,
	"FILTER": array, "SORT": array, "SORTBY": array, "UNIQUE": array, "SEQUENCE": array, "RANDARRAY": array,
	"TAKE": array, "DROP": array, "EXPAND": array, "CHOOSEROWS": array, "CHOOSECOLS": array,
	"VSTACK": array, "HSTACK": array, "TOCOL": array, "TOROW": array, "WRAPROWS": array, "WRAPCOLS": array,
}

// choosing are the functions which give one of their arguments as it is.
var choosing = map[string]bool{"IF": true, "IFS": true, "SWITCH": true, "CHOOSE": true,
	"IFERROR": true, "IFNA": true, "XLOOKUP": true}

// crossExpr is a range crossed with the row or the column of the formula's
// cell; anything else is left as it is.
type crossExpr struct{ x Expr }

func (crossExpr) expr() {}

// ordinary rewrites a bound formula as an ordinary one is read.
func ordinary(x Expr) Expr {
	r := reading{}
	x, _ = r.walk(x, false)
	return x
}

// Crosses tells whether the formula of a cell, read as an ordinary formula,
// may give another value than as a dynamic one: a range is crossed in it, or
// it gives more than a value.
func (e *Engine) Crosses(p Pos) bool {
	cf := e.formulas[p]
	if cf == nil {
		return false
	}
	x, err := Parse(cf.text)
	if err != nil {
		return false
	}
	r := reading{e: e, p: p, names: map[string]kind{}}
	_, k := r.walk(e.bind(x, p.Sheet), false)
	return k != one || r.crosses
}

// implicitAt are the bytes of the text of an ordinary formula before which
// Excel shows "@": the ranges and spills it crosses with its cell, and the
// spill or the UNIQUE that is its whole result. A dynamic or array formula
// shows none but those written, as SINGLE.
func (e *Engine) implicitAt(cf *cellFormula) []int {
	if cf.dynamic || cf.array != nil {
		return nil
	}
	x, err := parse(cf.text, true)
	if err != nil {
		return nil
	}
	r := reading{e: e, p: cf.pos, names: map[string]kind{}}
	y, k := r.walk(e.bind(x, cf.pos.Sheet), false)
	if a, ok := y.(atExpr); ok && k != one {
		r.at = append(r.at, a.pos)
	}
	slices.Sort(r.at)
	return r.at
}

// reading rewrites a formula as an ordinary one.
type reading struct {
	// e and p look up the names and the tables of the formula of a cell, to
	// tell crosses exactly. Without them, any may be a range.
	e *Engine
	p Pos
	// names are the kinds of the names met, those of LET without a sheet.
	names map[string]kind
	// crosses is set once a range is crossed.
	crosses bool
	// at are the positions of the atExpr crossed.
	at []int
}

// walk rewrites an expression and tells its kind. forced is set within an
// argument of class a, where nothing is crossed.
func (r *reading) walk(x Expr, forced bool) (Expr, kind) {
	switch x := x.(type) {
	case atExpr:
		c, spill := x.x.(callExpr)
		y, k := r.walk(x.x, forced)
		x.x = y
		if spill && c.name == "ANCHORARRAY" {
			k = area // of one cell too: Excel shows "@" before any spill
		}
		return x, k
	case boundExpr:
		if len(x.refs) > 1 || len(x.refs) == 1 && !single(x.refs[0].Area) {
			return x, area
		}
	case arrayExpr:
		if len(x.cells) > 1 {
			return x, array
		}
	case nameExpr:
		return x, r.name(x)
	case structExpr:
		return x, r.table(x.s)
	case spillExpr:
		x.x, _ = r.walk(x.x, forced)
		return x, area
	case unaryExpr:
		if x.op == '@' {
			x.x, _ = r.walk(x.x, forced)
			return x, one
		}
		var k kind
		x.x, k = r.value(x.x, forced)
		return x, k
	case percentExpr:
		var k kind
		x.x, k = r.value(x.x, forced)
		return x, k
	case binaryExpr:
		if x.op == ":" || x.op == " " || x.op == "," {
			x.x, _ = r.walk(x.x, forced)
			x.y, _ = r.walk(x.y, forced)
			return x, area
		}
		var a, b kind
		x.x, a = r.value(x.x, forced)
		x.y, b = r.value(x.y, forced)
		return x, max(a, b)
	case callExpr:
		return r.call(x, forced)
	case invokeExpr:
		var k, given kind
		x.fn, k = r.walk(x.fn, forced)
		args := make([]Expr, len(x.args))
		for i, a := range x.args {
			args[i], given = r.walk(a, forced)
			k = max(k, given)
		}
		x.args = args
		return x, k
	}
	return x, one
}

// value rewrites an expression a single value is taken of.
func (r *reading) value(x Expr, forced bool) (Expr, kind) {
	x, k := r.walk(x, forced)
	if k != area {
		return x, k
	}
	if forced {
		return x, array
	}
	r.crosses = true
	if a, ok := x.(atExpr); ok {
		r.at = append(r.at, a.pos)
	}
	return crossExpr{x}, one
}

func (r *reading) call(x callExpr, forced bool) (Expr, kind) {
	k := gives[x.name]
	defined := functions[x.name] == nil
	switch {
	case defined:
		k = r.name(nameExpr{name: x.name})
	case x.name == "LAMBDA" && r.names != nil:
		// The kind of its result, given single values: those it is called
		// with count where it is.
		for _, a := range x.args[:max(len(x.args)-1, 0)] {
			if n, ok := a.(nameExpr); ok {
				key := strings.ToUpper(n.name)
				was, known := r.names[key]
				r.names[key] = one
				defer func() {
					if delete(r.names, key); known {
						r.names[key] = was
					}
				}()
			}
		}
	}
	if defined {
		// What an unknown function takes is unknown: no "@" is shown there.
		defer func(n int) { r.at = r.at[:n] }(len(r.at))
	}
	args := make([]Expr, len(x.args))
	for i, a := range x.args {
		var given kind
		c := class(x.name, i, len(x.args))
		if n, ok := x.args[0].(numberExpr); ok && x.name == "AGGREGATE" && i == 3 && len(x.args) == 4 && n >= firstRanked {
			c = 'v' // k, a single value for these functions
		}
		// TYPE takes a value, but reads a spill whole.
		if x.name == "TYPE" && spilled(a) {
			c = 'r'
		}
		switch c {
		case 'v', 'V':
			args[i], given = r.value(a, forced && c == 'v')
			k = max(k, given)
		default:
			args[i], given = r.walk(a, c == 'a' || forced && c != 'R')
			switch {
			case x.name == "LET" || x.name == "LAMBDA":
				k = given // its last argument
				if n, ok := x.args[max(i-1, 0)].(nameExpr); ok && x.name == "LET" && i%2 != 0 && r.names != nil {
					r.names[strings.ToUpper(n.name)] = given
				}
			case (c == 't' || x.name == "N" || x.name == "T") && given == array:
				k = array
			case defined, choosing[x.name] && (x.name != "XLOOKUP" || i > 1):
				k = max(k, given)
			}
		}
		if (x.name == "ROW" || x.name == "COLUMN") && given == area {
			// They give an array of numbers for a range, though only its first
			// to an ordinary formula: SUM(ROW(A1:A3)) is 1.
			k = array
		}
	}
	x.args = args
	if k == array && !forced && (x.name == "ROW" || x.name == "COLUMN") {
		r.crosses = true
		return unaryExpr{'@', x}, one
	}
	return x, k
}

// spilled tells whether x is a spill, x# or ANCHORARRAY(x).
func spilled(x Expr) bool {
	if at, ok := x.(atExpr); ok {
		x = at.x
	}
	f, _ := x.(callExpr)
	_, hash := x.(spillExpr)
	return hash || f.name == "ANCHORARRAY"
}

// name is the kind of a defined name, of one LET gives or of a table.
func (r *reading) name(x nameExpr) kind {
	if x.book != "" {
		return one
	}
	if r.e == nil {
		return area
	}
	if s, ok := ParseStructured(x.name); ok && x.sheet == "" {
		return r.table(s)
	}
	key, sheet := strings.ToUpper(x.name), r.p.Sheet
	if k, ok := r.names[key]; ok && x.sheet == "" {
		return k
	}
	if x.sheet != "" {
		ss, ok := r.e.src.Sheets(x.sheet, "")
		if !ok {
			return one
		}
		sheet = ss[0]
	}
	key += "!" + strconv.Itoa(sheet)
	if k, ok := r.names[key]; ok {
		return k
	}
	r.names[key] = one // for a name defined by itself, which adds nothing
	text, ok := r.e.src.Name(x.name, sheet)
	if !ok {
		return r.table(Structured{Table: x.name})
	}
	y, err := Parse(text)
	if err != nil {
		return one
	}
	// A name is calculated as an array formula is.
	n := reading{e: r.e, p: Pos{sheet, r.p.Row, r.p.Col}, names: r.names}
	_, k := n.walk(r.e.bind(y, sheet), true)
	r.names[key] = k
	return k
}

// table is the kind of a structured reference.
func (r *reading) table(s Structured) kind {
	if r.e == nil {
		return area
	}
	if tb, ok := r.e.src.(Tables); ok {
		if a, err := resolve(tb, s, r.p); err == nil && single(a.Area) {
			return one
		}
	}
	return area
}
