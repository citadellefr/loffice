package formula

import (
	"regexp"
	"strings"
	"testing"
)

// ordinarySource is A1:A5 = 1..5, B1:B5 = 10..50.
func ordinarySource() (*sheetSource, *Engine) {
	s, e := newSource()
	for i, r := range []string{"1", "2", "3", "4", "5"} {
		s.set(e, "A"+r, i+1)
		s.set(e, "B"+r, 10*(i+1))
	}
	s.names["XS"] = "Feuil1!$A$1:$A$5"
	s.names["PRODUCTS"] = "SUM(Feuil1!$A$1:$A$5*Feuil1!$B$1:$B$5)"
	s.names["SCALE"] = "LAMBDA(x,x*Feuil1!$A$2)"
	s.names["FACT"] = "LAMBDA(n,IF(n<=1,1,n*FACT(n-1)))"
	s.names["TIMES"] = "LAMBDA(x,x*Feuil1!$A$1:$A$5)"
	return s, e
}

// TestOrdinaryFormulas reads formulas as an old workbook keeps them: a range
// given for a single value is crossed with the cell's own row or column.
func TestOrdinaryFormulas(t *testing.T) {
	for _, x := range []struct{ cell, f, want string }{
		{"H3", "A1:A5+100", "103"},
		{"H3", "A:A+100", "103"},
		{"H3", "A1:A5", "3"},
		{"H3", "-A1:A5%", "-0.03"},
		{"H3", "ABS(A1:A5)", "3"},
		{"H3", "LEFT(B1:B5,1)", `"3"`},
		{"H3", "IF(A1:A5>2,A1:A5,0)", "3"},
		{"H3", "IFERROR(A1:A5,0)", "3"},
		{"H3", "MATCH(A1:A5,A1:A5,0)", "3"},
		{"H3", "VLOOKUP(A:A,A:B,2,0)", "30"},
		{"H3", "CHOOSE(A1:A5,1,2,3,4,5)", "3"},
		{"H3", "IFS(A1:A5>2,A1:A5,TRUE,0)", "3"},
		{"H3", "SUM(ABS(A1:A5))", "3"},
		{"H3", "SUM(-A1:A5,A1:A5)", "12"},
		{"H3", "COUNTIF(B1:B5,\">\"&B1:B5)", "2"},
		{"H3", "XS+100", "103"},
		{"H3", "SUM(XS)", "15"},
		{"H3", "PRODUCTS", "550"}, // a name is calculated as an array formula
		{"H3", "LET(x,A1:A5,x+SUM(x))", "18"},
		{"H3", "ISEVEN(+A1:A5)", "FALSE"},
		{"B9", "A1:C1+1", "11"}, // its column

		// The range meets neither the row nor the column of the cell.
		{"H9", "A1:A5+100", "#VALUE!"},
		{"H9", "VLOOKUP(A1:A5,A1:B5,2,0)", "#VALUE!"},
		{"H3", "A1:B5+1", "#VALUE!"},

		// What takes an array or a reference is given all of it.
		{"H3", "SUM(A1:A5)", "15"},
		{"H9", "SUMPRODUCT(A1:A5*B1:B5)", "550"},
		{"H9", "SUMPRODUCT((MOD(A1:A5,2)=1)*ABS(B1:B5))", "90"},
		{"H9", "LOOKUP(2,1/(A1:A5=3),B1:B5)", "30"},
		{"H9", "SUM(MMULT(TRANSPOSE(A1:A5),B1:B5+0))", "550"},
		{"H9", "INDEX(A1:A5*B1:B5,4)", "160"},
		{"H9", "AGGREGATE(15,6,B1:B5/(A1:A5>2),1)", "30"},
		{"H3", "AGGREGATE(14,6,B1:B5,A1:A5)", "30"}, // its k is a single value
		{"H3", "AGGREGATE(9,6,B1:B5,A1:A5)", "165"},
		{"H9", "SUMPRODUCT(SUBTOTAL(9,OFFSET(A1,ROW(A1:A5)-ROW(A1),0))*B1:B5)", "550"},
		{"H9", "SUM(ROW(A2:A5))", "2"},
		{"H9", "SUM({1,2,3}+1)", "9"}, // only a range is crossed

		// Class A: the whole ranges, and what is calculated of them.
		{"H9", "SUM(MMULT(A1:B2,A1:B2))", "693"},
		{"H9", "SUM(MMULT(A1:B2*1,A1:B2+0))", "693"},
		{"H9", "MDETERM(A1:B2)", "0"},
		{"H9", "MDETERM(A1:B2+{1,0;0,0})", "20"},
		{"H9", "SUM(MINVERSE(A1:B2+{1,0;0,0}))", "0.5"},
		{"H9", "SUMXMY2(A1:A5,B1:B5)", "4455"},
		{"H9", "SUMXMY2(A1:A5*10,B1:B5+1)", "5"},
		{"H9", "SUMX2MY2(A1:A5,B1:B5)", "-5445"},
		{"H9", "SUMX2MY2(A1:A5*10,B1:B5*2)", "-16500"},
		{"H9", "SUMX2PY2(A1:A5,B1:B5)", "5555"},
		{"H9", "SUMX2PY2(A1:A5*10,B1:B5*2)", "27500"},

		// The condition is of class V, crossed, and the branches of class R,
		// given whole.
		{"H3", "SUM(IF(A1:A5>2,B1:B5,0))", "150"},
		{"H1", "SUM(IF(A1:A5>2,B1:B5,0))", "0"},
		{"H9", "SUM(IF(A1:A5>2,B1:B5,0))", "#VALUE!"},
		// Even within SUMPRODUCT.
		{"H3", "SUMPRODUCT(IF(A1:A5>2,B1:B5,0))", "150"},
		{"H1", "SUMPRODUCT(IF(A1:A5>2,B1:B5*1,0))", "0"},
	} {
		s, e := ordinarySource()
		s.set(e, x.cell, "="+x.f)
		if got := s.show(x.cell); got != x.want {
			t.Errorf("%s =%s: %s, want %s", x.cell, x.f, got, x.want)
		}
	}
}

// The same formulas typed in, or written as array ones, are not crossed.
func TestOrdinaryFormulasAsArrays(t *testing.T) {
	for f, want := range map[string]string{
		"A1:A5+100":                   "101 102 103",
		"ABS(A1:A5)":                  "1 2 3",
		"IF(A1:A5>2,A1:A5,0)":         "0 0 3",
		"IFERROR(A1:A5,0)":            "1 2 3",
		"MATCH(A1:A5,A1:A5,0)":        "1 2 3",
		"VLOOKUP(A1:A5,A1:B5,2,0)":    "10 20 30",
		"CHOOSE(A1:A5,1,2,3,4,5)":     "1 2 3",
		"IFS(A1:A5>2,A1:A5,TRUE,0)":   "0 0 3",
		"SUM(IF(A1:A5>2,B1:B5,0))":    "120",
		"SUM(ABS(A1:A5))":             "15",
		"SUMPRODUCT(A1:A5*B1:B5)":     "550",
		"LOOKUP(2,1/(A1:A5=3),B1:B5)": "30",
		"LET(x,A1:A5,x+SUM(x))":       "16 17 18",
		"SUM(A1:A5)":                  "15",
	} {
		s, e := ordinarySource()
		s.dynamic(e, "H6", f)
		got := s.show("H6")
		if strings.Contains(want, " ") {
			got += " " + s.show("H7") + " " + s.show("H8")
		}
		if got != want {
			t.Errorf("dynamic =%s: %s, want %s", f, got, want)
		}
		s, e = ordinarySource()
		p := Pos{0, 6, 8}
		e.Set(p, f, &Area{R1: 6, C1: 8, R2: 10, C2: 8})
		for _, r := range e.Recalc([]Pos{p}) {
			s.cells[[3]int{0, r.Row, r.Col}] = r.Value
		}
		got = s.show("H6")
		if strings.Contains(want, " ") {
			got += " " + s.show("H7") + " " + s.show("H8")
		}
		if got != want {
			t.Errorf("array =%s: %s, want %s", f, got, want)
		}
	}
}

// Crosses tells the formulas an ordinary reading may change.
func TestCrosses(t *testing.T) {
	for f, want := range map[string]bool{
		"A1:A5+100":                          true,
		"A1:A5":                              true,
		"SUM(IF(A1:A5>2,B1:B5,0))":           true,
		"SUM(ROW(A1:A5))":                    true,
		"VLOOKUP(A1:A5,A1:B5,2,0)":           true,
		"XS+1":                               true,
		"SUM(XS*2)":                          true,
		"LET(x,A1:A5,SUM(x*2))":              true,
		"INDEX(A1:A5,2)":                     true,
		"UNIQUE(A1:A5)":                      true,
		"{1,2}*A1":                           true,
		"MISSING(A1)+1":                      true,
		"SUM(A1:A5)":                         false,
		"A1+1":                               false,
		"SUM(XS)+PRODUCTS":                   false,
		"SUMPRODUCT(A1:A5*B1:B5)":            false,
		"LOOKUP(2,1/(A1:A5=3),B1:B5)":        false,
		"VLOOKUP(A1,A1:B5,2,0)":              false,
		"IF(A1>2,SUM(A1:A5),B1)":             false,
		"SUM(INDEX(A1:B5,0,1))":              false,
		"LET(x,A1,x+1)":                      false,
		"XLOOKUP(A1,A1:A5,B1)":               false,
		"XLOOKUP(A1,A1:A5,A1:B5)":            true,
		"SUM(LARGE(B1:B5,{1,2}))":            false,
		"ROW()+ROW(A1)+ROWS(A1:A5)":          false,
		"COUNTIF(A1:A5,A1)&TEXT(B1,\"0\")":   false,
		"@A1:A5+1":                           false,
		"SCALE(2)+FACT(A1)":                  false,
		"ISEVEN({1,2})":                      true,
		"N({1,2})":                           true,
		"T(SEQUENCE(3))":                     true,
		"SUM(T(SEQUENCE(3)))":                false, // SUM makes one value of them
		"N(A1:A3)":                           false,
		"ISEVEN(A1)":                         false,
		"COUNTIF(A1:A5,{1,2})":               true,
		"SUM(COUNTIF(A1:A5,{1,2}))":          false,
		"SCALE(A1:A5)":                       true,
		"TIMES(2)":                           true,
		"LAMBDA(x,x+A2)(1)":                  false,
		"LAMBDA(x,x+A2)(A1:A5)":              true,
		"LET(x,A1:A5,LAMBDA(x,x)(1)+SUM(x))": false,
		"LET(x,A1:A5,LAMBDA(x,x)(1)+x)":      true,
	} {
		s, e := ordinarySource()
		s.dynamic(e, "H6", f)
		if got := e.Crosses(Pos{0, 6, 8}); got != want {
			t.Errorf("=%s: %v, want %v", f, got, want)
		}
	}
}

// Every function classes names is one the engine has.
func TestClasses(t *testing.T) {
	valid := regexp.MustCompile(`^[vraVRt]*(\([vr]{2}\))?$`)
	for name, c := range classes {
		if functions[name] == nil || c == "" || !valid.MatchString(c) {
			t.Errorf("%s: %q", name, c)
		}
	}
	for name := range gives {
		if functions[name] == nil {
			t.Error(name)
		}
	}
	for i, want := range "vvrvr" {
		if got := class("SWITCH", i, 5); got != byte(want) {
			t.Errorf("SWITCH %d: %c, want %c", i, got, want)
		}
	}
	if got := class("SWITCH", 3, 4); got != 'r' {
		t.Errorf("SWITCH default: %c", got)
	}
}
