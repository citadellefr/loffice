package formula

import (
	"fmt"
	"strings"
	"testing"
)

func TestIfOfRanges(t *testing.T) {
	b := book(map[string]any{"A1": 1, "B1": -2, "A2": 3, "B2": 4, "D1": 10, "D2": 20,
		"F1": "x", "F2": "y", "F3": "z", "G1": 5, "G2": 6, "G3": 7})
	for _, tc := range []struct{ f, want string }{
		{"SUM(IF(A1:B2>0,A1:B2+1,0))", "11"},
		{"SUM(IF(A1:D10>0,A1:D10+1,0))", "43"},
		{"ARRAYTOTEXT(IF(A1:B2>0,A1:B2,-1),1)", "{1,-1;3,4}"},
		{"SUM(IF(A1:A2>1,IF(B1:B2>0,D1:D2)))", "20"},
		// A single row or column is repeated, cells past the smaller are #N/A.
		{"ARRAYTOTEXT(IF(A1:A2>1,A1:B2,D1:D2),1)", "{10,10;3,4}"},
		{"ARRAYTOTEXT(IF({TRUE,FALSE},D1:D2,0),1)", "{10,0;20,0}"},
		{"ARRAYTOTEXT(IF({TRUE;TRUE;FALSE},D1:D2,0),1)", "{10;20;0}"},
		{"ARRAYTOTEXT(IF({TRUE;TRUE;TRUE},D1:D2,0),1)", "{10;20;#N/A}"},
		// Branches absent, or left out.
		{"ARRAYTOTEXT(IF(A1:B1>0,5),1)", "{5,FALSE}"},
		{"ARRAYTOTEXT(IF(A1:B1>0,,5),1)", "{0,5}"},
		{"ARRAYTOTEXT(IF(A1:B1),1)", "{TRUE,TRUE}"},
		// An error of the condition is the one of its cell alone, and so is
		// an error of a branch.
		{"ARRAYTOTEXT(IF({1,#DIV/0!,0},1,2),1)", "{1,#DIV/0!,2}"},
		{"SUM(IF(A1:B2>0,1/(A1:B2>0),0))", "3"},
		// A blank cell taken is 0.
		{"MIN(IF({1;1;1},A1:A3))", "0"},
		{"COUNT(IF(A1:A3<>\"\",A1:A3))", "2"},
		{"VLOOKUP(6,IF({1,0},G1:G3,F1:F3),2,0)", "y"},
		{"VLOOKUP(6,IF({1,0},G:G,F:F),2,0)", "y"},
		{"ARRAYTOTEXT(IF({1,0},LAMBDA(x,x),2),1)", "{#CALC!,2}"},
		// A branch no cell takes is not calculated, nor stretches the result.
		{"LET(f,LAMBDA(f,n,SUM(IF({1,1}*n>0,n+f(f,n-1),0))),f(f,2))", "8"},
		{"SUM(IF({1,1},1,SEQUENCE(2000000)))", "2"},
		{"ROWS(IF({1,1},1,{1;2;3}))", "1"},
		// A single condition takes one branch, as it is.
		{"IF(A1>0,1,SEQUENCE(2000000))", "1"},
		{"LET(f,LAMBDA(f,n,IF(n>0,n+f(f,n-1),0)),f(f,4))", "10"},
		{"SUM(IF(A1>0,A1:B2,0))", "6"},
		{"ROWS(IF({1},A1:B2,0))", "2"},
		{"ISREF(IF(A1>0,A1:B2))", "TRUE"},
		{"LET(f,LAMBDA(f,n,IF({1}*n>0,n+f(f,n-1),0)),f(f,4))", "10"},

		{"ARRAYTOTEXT(IFERROR(1/(A1:B2>0),D1:D2),1)", "{1,10;1,1}"},
		{"ARRAYTOTEXT(IFERROR({1,#N/A},{7,8}),1)", "{1,8}"},
		{"SUM(IFERROR(A1:B2/(A1:B2>0),A1:B2*100))", "-192"},
		{"ARRAYTOTEXT(IFNA({1;#N/A;#VALUE!},{7;8;9}),1)", "{1;8;#VALUE!}"},
		{"SUM(IFNA(IF(A1:A2=3,1,NA()),D1:D2))", "11"},
		{"ARRAYTOTEXT(IFERROR(1/(A1:B2>0),9),1)", "{1,9;1,1}"},
		{"ARRAYTOTEXT(IFERROR({1;#N/A;#N/A},D1:D2),1)", "{1;20;#N/A}"},
		{"ARRAYTOTEXT(IFNA({1;#N/A;#N/A},D1:D2),1)", "{1;20;#N/A}"},
		{"ARRAYTOTEXT(IFNA({1,#N/A},{7;8}),1)", "{1,7;1,8}"},
		{"SUM(IFERROR({1,2},SEQUENCE(2000000)))", "3"},
		{"SUM(IFNA(A1:B2,SEQUENCE(2000000)))", "6"},
		{"IFERROR(1/0,\"none\")", "none"},
		{"IFERROR(A1,1/0)", "1"},
		{"IFNA(1/0,2)", "#DIV/0!"},
		{"SUM(IFERROR(1/0,A1:B2))", "6"},
	} {
		if got := strings.Trim(eval(t, b, English, tc.f).show(), `"`); got != tc.want {
			t.Errorf("%s = %s, want %s", tc.f, got, tc.want)
		}
	}
}

func rangeBook() *mapBook {
	return book(map[string]any{"A1": 1, "A2": 3, "A3": 2, "B1": -2,
		"D1": "a", "D2": "b", "D3": "c", "E1": 10, "E2": 20, "E3": 30,
		"F1": 2, "F2": 1, "G1": 1, "H1": 2, "I1": 3})
}

// TestChoicesAndLookupsOfRanges checks that IFS, SWITCH, CHOOSE, ISEVEN,
// ISODD and the lookups give one result for each cell of a range or array.
func TestChoicesAndLookupsOfRanges(t *testing.T) {
	b := rangeBook()
	for _, tc := range []struct{ f, want string }{
		{"SUM(IFS({1;0;1}>0,10,TRUE,1))", "21"},
		{"ARRAYTOTEXT(IFS(A1:A3>1,E1:E3,TRUE,0),1)", "{0;20;30}"},
		// The conditions before the first of several values are single.
		{"ARRAYTOTEXT(IFS(A1>9,1,A1:A3>1,2,TRUE,3),1)", "{3;2;2}"},
		// An error of a condition, or none true, in its cell alone.
		{"ARRAYTOTEXT(IFS(1/(A1:B1>0)>0,5),1)", "{5,#DIV/0!}"},
		{"ARRAYTOTEXT(IFS(A1:A3>1,5),1)", "{#N/A;5;5}"},
		{"ARRAYTOTEXT(IFS({TRUE;FALSE},1,{FALSE;FALSE;TRUE},2),1)", "{1;#N/A;#N/A}"},
		{"ARRAYTOTEXT(IFS({TRUE;FALSE},A1:A3,TRUE,0),1)", "{1;0;#N/A}"},
		{"ARRAYTOTEXT(IFS(A1:A3>1,C1:C3,TRUE,),1)", "{0;0;0}"},
		// A value or condition no cell needs does not stretch the result.
		{"ROWS(IFS({1,1},1,TRUE,{1;2;3}))", "1"},

		{"ARRAYTOTEXT(SWITCH({1;2;3},1,\"a\",2,\"b\",\"c\"),1)", `{"a";"b";"c"}`},
		{"ARRAYTOTEXT(SWITCH(A1:A3,1,\"a\",2,\"b\",\"c\"),1)", `{"a";"c";"b"}`},
		{"ARRAYTOTEXT(SWITCH(3,A1:A3,E1:E3),1)", "{#N/A;20;#N/A}"},
		{"ARRAYTOTEXT(SWITCH(2,1,0,A1:A3,E1:E3,9),1)", "{9;9;30}"},
		{"ARRAYTOTEXT(SWITCH(A1:A3,F1:F2,5),1)", "{#N/A;#N/A;#N/A}"},
		{"ARRAYTOTEXT(SWITCH({1;2},1,\"a\"),1)", `{"a";#N/A}`},
		{"ARRAYTOTEXT(SWITCH(1/(A1:B1>0),1,\"a\",\"z\"),1)", `{"a",#DIV/0!}`},
		{"ARRAYTOTEXT(SWITCH(1,{1;#N/A;2},5,6),1)", "{5;#N/A;6}"},
		{"ARRAYTOTEXT(SWITCH(A1:A3,3,C1:C3,A1:A3),1)", "{1;0;2}"},
		{"ROWS(SWITCH({1,1},1,1,{1;2;3}))", "1"},

		{"ARRAYTOTEXT(CHOOSE({1,2},{1;2},{3;4}),1)", "{1,3;2,4}"},
		{"ARRAYTOTEXT(CHOOSE(F1:F2,D1:D2,E1:E2),1)", `{10;"b"}`},
		{"ARRAYTOTEXT(CHOOSE({1;3;0},\"a\",\"b\"),1)", `{"a";#VALUE!;#VALUE!}`},
		{"ARRAYTOTEXT(CHOOSE({1;#DIV/0!},5,6),1)", "{5;#DIV/0!}"},
		{"ARRAYTOTEXT(CHOOSE({1;2},,C1),1)", "{0;0}"},
		{"VLOOKUP(\"b\",CHOOSE({1,2},{\"a\";\"b\"},{1;2}),2,FALSE)", "2"},
		{"VLOOKUP(\"b\",CHOOSE({1,2},D1:D3,E1:E3),2,FALSE)", "20"},
		{"ROWS(CHOOSE({1,1},1,{1;2;3}))", "1"},

		// The old Analysis ToolPak functions take arrays, not ranges.
		{"SUMPRODUCT(--ISEVEN({1,2,4}))", "2"},
		{"ARRAYTOTEXT(ISEVEN(+A1:A3),1)", "{FALSE;FALSE;TRUE}"},
		{"ARRAYTOTEXT(ISODD(+A1:A3),1)", "{TRUE;TRUE;FALSE}"},
		{"ARRAYTOTEXT(ISODD(A1:A3*1),1)", "{TRUE;TRUE;FALSE}"},
		{"ARRAYTOTEXT(ISODD({1;#N/A}),1)", "{TRUE;#N/A}"},
		{"ARRAYTOTEXT(LET(x,+A1:A3,ISEVEN(x)),1)", "{FALSE;FALSE;TRUE}"},
		{"ARRAYTOTEXT(ISEVEN(IF(TRUE,+A1:A3)),1)", "{FALSE;FALSE;TRUE}"},
		{"LET(x,A1:A3,ISEVEN(x))", "#VALUE!"},
		{"ISEVEN(IF(TRUE,A1:A3))", "#VALUE!"},
		{"ISEVEN(A1:A3)", "#VALUE!"},
		{"ISODD(A1:A3)", "#VALUE!"},
		{"ISODD(A1:A1)", "TRUE"},
		{"ISEVEN(C1)", "TRUE"},

		{"ARRAYTOTEXT(MATCH({3;1;9},{1;2;3},0),1)", "{3;1;#N/A}"},
		{"ARRAYTOTEXT(MATCH(A1:A3,{1;2;3},0),1)", "{1;3;2}"},
		{"ARRAYTOTEXT(MATCH(A1:A3,{1;2;3}),1)", "{1;3;2}"},
		{"ARRAYTOTEXT(MATCH(1/(A1:B1>0),{1;2},0),1)", "{1,#DIV/0!}"},

		{"ARRAYTOTEXT(VLOOKUP({2;1},{1,10;2,20},2,FALSE),1)", "{20;10}"},
		{"ARRAYTOTEXT(VLOOKUP(1,{1,10,100;2,20,200},{2,3},FALSE),1)", "{10,100}"},
		{"ARRAYTOTEXT(VLOOKUP(D1:D2,D1:E3,2,FALSE),1)", "{10;20}"},
		{"ARRAYTOTEXT(VLOOKUP(A1:A3,{1,10;3,30},2),1)", "{10;30;10}"},
		{"ARRAYTOTEXT(VLOOKUP(\"a\",D1:E3,F1:F2,FALSE),1)", `{10;"a"}`},
		{"ARRAYTOTEXT(VLOOKUP({1;9},{1,10;2,20},2,FALSE),1)", "{10;#N/A}"},
		{"ARRAYTOTEXT(VLOOKUP(1,{1,10},{1;3;0},FALSE),1)", "{1;#REF!;#VALUE!}"},
		{"ARRAYTOTEXT(VLOOKUP({1;2},A1:C3,3,FALSE),1)", "{0;0}"},

		{"ARRAYTOTEXT(HLOOKUP(G1:I1,G1:I1,1,FALSE),1)", "{1,2,3}"},
		{"ARRAYTOTEXT(HLOOKUP(2,G1:I1,{1,2},FALSE),1)", "{2,#REF!}"},

		{"ARRAYTOTEXT(LOOKUP(A1:A3,{1;2;3},{10;20;30}),1)", "{10;30;20}"},
		{"ARRAYTOTEXT(LOOKUP({0;2},E1:E3),1)", "{#N/A;#N/A}"},
		{"ARRAYTOTEXT(XLOOKUP(D1:D3,D1:D3,E1:E3),1)", "{10;20;30}"},
		{"ARRAYTOTEXT(XMATCH(D1:D3,D1:D3),1)", "{1;2;3}"},
	} {
		if got := strings.Trim(eval(t, b, English, tc.f).show(), `"`); got != tc.want {
			t.Errorf("%s = %s, want %s", tc.f, got, tc.want)
		}
	}
}

// TestChoicesOfSingleValues checks that with a single value IFS, SWITCH and
// CHOOSE calculate what they need alone, and give it as it is.
func TestChoicesOfSingleValues(t *testing.T) {
	b := rangeBook()
	for _, tc := range []struct{ f, want string }{
		{"IFS(A1>0,1,TRUE,SEQUENCE(2000000))", "1"},
		{"IFS(A1>0,1,SEQUENCE(2000000),2)", "1"},
		{"SWITCH(A1,1,5,SEQUENCE(2000000),6,SEQUENCE(2000000))", "5"},
		{"SWITCH(A1,9,SEQUENCE(2000000),1,5)", "5"},
		{"CHOOSE(1,5,SEQUENCE(2000000))", "5"},
		{"ISREF(IFS(A1>0,A1:B2))", "TRUE"},
		{"ISREF(SWITCH(A1,1,A1:B2))", "TRUE"},
		{"ISREF(CHOOSE(2,1,A1:B2))", "TRUE"},
		{"ROWS(IFS({1},A1:B2))", "2"},
		{"ROWS(CHOOSE(1,E1:E3))", "3"},
		{"SUM(SWITCH(A1,1,E1:E3))", "60"},
		{"SUM(CHOOSE(2,A1:A2,E1:E3))", "60"},
		{"LET(f,LAMBDA(f,n,IFS(n>0,n+f(f,n-1),TRUE,0)),f(f,4))", "10"},
		{"LET(f,LAMBDA(f,n,SWITCH(n,0,0,n+f(f,n-1))),f(f,4))", "10"},
		{"LET(f,LAMBDA(f,n,CHOOSE((n>0)+1,0,n+f(f,n-1))),f(f,4))", "10"},
		// On arrays too, a recursion no cell takes stops.
		{"LET(f,LAMBDA(f,n,SUM(IFS({1,1}*n>0,n+f(f,n-1),TRUE,0))),f(f,2))", "8"},
		{"LET(f,LAMBDA(f,n,SUM(SWITCH({1,1}*n,0,0,n+f(f,n-1)))),f(f,2))", "8"},
		{"LET(f,LAMBDA(f,n,SUM(CHOOSE({1,1}*(n>0)+1,0,n+f(f,n-1)))),f(f,2))", "8"},
	} {
		if got := eval(t, b, English, tc.f).show(); got != tc.want {
			t.Errorf("%s = %s, want %s", tc.f, got, tc.want)
		}
	}
}

// TestChoicesOfRangesOnce checks that on a range each argument of IFS,
// SWITCH and CHOOSE is calculated once at most, and not at all when no cell
// needs it: RAND counts the calculations.
func TestChoicesOfRangesOnce(t *testing.T) {
	b := rangeBook()
	for _, tc := range []struct {
		f    string
		want int
	}{
		{"IFS(A1:A3>1,RAND(),TRUE,RAND())", 2},
		{"IFS(A1:A3>0,RAND(),RAND()>0,RAND())", 1},
		{"IFS(A1:A3>1,1,RAND()>0,2,RAND()>0,RAND())", 1},
		{"IFS(A1:A3>9,RAND(),TRUE,1)", 0},
		{"SWITCH(A1:A3,1,RAND(),2,RAND(),RAND())", 3},
		{"SWITCH(A1:A3,1,0,3,0,2,0,RAND(),RAND(),RAND())", 0},
		{"SWITCH(1/(A1:A3>9),RAND(),RAND(),RAND())", 0},
		{"CHOOSE(F1:F2,RAND(),RAND(),RAND())", 2},
		{"CHOOSE({1,1},RAND(),RAND())", 1},
	} {
		e, err := Parse(tc.f)
		if err != nil {
			t.Fatalf("%s: %v", tc.f, err)
		}
		n := 0
		c := &Context{Book: b, Row: 20, Col: 10, Locale: English, Rand: func() float64 { n++; return 0.5 }}
		c.Eval(e)
		if n != tc.want {
			t.Errorf("%s calculates RAND %d times, want %d", tc.f, n, tc.want)
		}
	}
}

// TestIfHoldsSingleValues checks that no cell of what IF, IFERROR, IFNA and
// the other choices and lookups give is an array or a range itself.
func TestIfHoldsSingleValues(t *testing.T) {
	b := book(map[string]any{"A1": 1, "B1": -2, "A2": 3, "B2": 4, "D1": 10, "D2": 20})
	for _, f := range []string{
		"IF(A1:B2>0,A1:B2,D1:D2)",
		"IF(A1:B2>0,A1:B2+1,{1;2})",
		"IF(A:B>0,A:B,D:D)",
		"IF({1,0},LAMBDA(x,x),A1:A2)",
		"IFERROR(1/(A1:B2>0),D1:D2)",
		"IFERROR(1/(A:B>0),D:D+1)",
		"IFERROR(A1:B2,D1:D2)",
		"IFNA({1;#N/A},D1:D2)",
		"IFNA({1;#N/A},{1,2}+1)",
		"IFS(A1:B2>0,A1:B2,TRUE,D1:D2)",
		"IFS({1,0},LAMBDA(x,x),TRUE,A1:A2)",
		"SWITCH(A1:B2,1,A1:A2,D1:D2)",
		"SWITCH(1,{1,2},A1:B2,LAMBDA(x,x))",
		"CHOOSE({1,2},A1:A2,D1:D2)",
		"CHOOSE({1,2},LAMBDA(x,x),A:A)",
		"ISEVEN(+A1:B2)",
		"ISODD(+A:A)",
		"MATCH(A1:B2,A1:A2,0)",
		"VLOOKUP(A1:A2,A1:B2,{1,2},FALSE)",
		"VLOOKUP(1,A1:B2,{1,2},FALSE)",
		"HLOOKUP(A1:B1,A1:B2,{1;2},FALSE)",
		"LOOKUP(A1:A2,A1:B2)",
	} {
		v, _, _ := measure(t, b, f)
		if v.Type != TypeArray {
			t.Errorf("%s is no array: %s", f, v.show())
			continue
		}
		for _, x := range v.Arr.Cells {
			if x.Type == TypeArray || x.Type == TypeRange || x.Type == TypeLambda {
				t.Errorf("%s holds %s", f, x.show())
			}
		}
	}
}

// TestIfOfRangesOnce checks that a branch is calculated once, not for each
// cell: 6000 times 6000 cells would take gigabytes.
func TestIfOfRangesOnce(t *testing.T) {
	budgeted(t, 20, []budgetCase{
		{"SUM(IF(A1:B3000+1,A1:B3000+1,A1:B3000+1))", "6003"},
		{"SUM(IFERROR(1/(A1:B3000>5),A1:B3000+1))", "6003"},
		{"SUM(IFNA(IF(A1:B3000>5,1,NA()),A1:B3000+1))", "6003"},
		{"SUM(IF(A:B>0,A:B+1,0))", "5"},
	})
}

// TestChoicesOfWholeColumns checks that whole columns of a short sheet take
// little memory and time.
func TestChoicesOfWholeColumns(t *testing.T) {
	budgeted(t, 20, []budgetCase{
		{"SUM(IFS(A:A>1,A:A,TRUE,0))", "2"},
		{"SUM(SWITCH(A:A,1,10,2,20,0))", "30"},
		{"SUM(IFERROR(CHOOSE(A:A,10,A:A),0))", "12"},
		{"SUM(--ISEVEN(+A:A))", "1"},
		{"SUM(--ISODD(+A:A))", "1"},
		{"COUNT(MATCH(A:A,A:A,0))", "2"},
		{"SUM(IFERROR(VLOOKUP(A:A,A:A,1,FALSE),0))", "3"},
		{"SUM(IFERROR(VLOOKUP(2,A:B,{1,2},FALSE),0))", "2"},
		{"SUM(IFERROR(HLOOKUP(1:1,1:1,1,FALSE),0))", "1"},
		{"COUNT(LOOKUP(A:A,A:A))", "2"},
	})
}

// TestBudget checks that a formula past its budget is #NUM! as a whole,
// before it takes much memory.
func TestBudget(t *testing.T) {
	budgeted(t, 700, []budgetCase{
		// No function hides that a limit was passed.
		{"IF(SEQUENCE(1,2000),SEQUENCE(2000))", "#NUM!"},
		{"SUM(IF(SEQUENCE(1,2000),SEQUENCE(2000)))", "#NUM!"},
		{"COUNT(IF(SEQUENCE(1,2000),SEQUENCE(2000)))", "#NUM!"},
		{"ISERROR(IF(SEQUENCE(1,2000),SEQUENCE(2000)))", "#NUM!"},
		{"IFNA(IF(SEQUENCE(1,2000),SEQUENCE(2000)),0)", "#NUM!"},
		{"AGGREGATE(9,6,IF(SEQUENCE(1,2000),SEQUENCE(2000)))", "#NUM!"},
		{"IFERROR(SEQUENCE(2000000),0)", "#NUM!"},
		{"ISERROR(SEQUENCE(2000000))", "#NUM!"},
		{"SUM(1,IFERROR(SUM(MAKEARRAY(2000,2000,LAMBDA(r,c,1))),0))", "#NUM!"},
		{"IFERROR(IF(SEQUENCE(1,2000),SEQUENCE(2000)),0)", "#NUM!"},
		{"COUNT(MMULT(SEQUENCE(70000),SEQUENCE(1,70000)))", "#NUM!"},
		{"COUNT(CHOOSEROWS(SEQUENCE(1,10000),SEQUENCE(10000,1,1,0)))", "#NUM!"},
		{"COUNT(XLOOKUP(SEQUENCE(10000),SEQUENCE(1000),SEQUENCE(1000,1000)))", "#NUM!"},
		{"IFERROR(IFS(SEQUENCE(1,2000)>0,SEQUENCE(2000)),0)", "#NUM!"},
		{"IFERROR(SWITCH(SEQUENCE(1,2000),1,SEQUENCE(2000)),0)", "#NUM!"},
		{"IFERROR(CHOOSE(SEQUENCE(1,2000)^0,SEQUENCE(2000)),0)", "#NUM!"},
		{"COUNT(MATCH(SEQUENCE(2000000),{1},0))", "#NUM!"},
		{"COUNT(VLOOKUP(SEQUENCE(1,2000),{1,2},SEQUENCE(2000)))", "#NUM!"},
		{"COUNT(--ISEVEN(SEQUENCE(2000000)))", "#NUM!"},
		// Long texts.
		{"COUNTA(SEQUENCE(100000)&REPT(\"x\",32000))", "#NUM!"},
		{"COUNTA(MAP(SEQUENCE(100000),LAMBDA(x,REPT(\"x\",32000))))", "#NUM!"},
		{"REDUCE(\"x\",SEQUENCE(60),LAMBDA(a,x,a&a))", "#VALUE!"},
	})
}

// TestBudgetOfLongCalculations checks the limits it takes a while to
// reach, and that what a formula no longer uses does not count.
func TestBudgetOfLongCalculations(t *testing.T) {
	if testing.Short() {
		t.Skip("long")
	}
	const million = "SEQUENCE(1000000)"
	budgeted(t, 2000, []budgetCase{
		{"LET(a," + million + ",b,a+1,c,b+1,d,c+1,e,d+1,f,e+1,g,f+1,h,g+1,i,h+1,SUM(a,i))", "#NUM!"},
		{"SUM(1" + strings.Repeat(",SUM("+million+")", 9) + ")", "4.5000045e+12"},
		{"ROWS(REDUCE(0,SEQUENCE(4200),LAMBDA(a,x,VSTACK(a,x))))", "4201"},
		{"SUM(MAP(SEQUENCE(100000),LAMBDA(x,SUM(SEQUENCE(100)))))", "505000000"},
		{"LET(f,LAMBDA(f,n,f(f,n+1)+f(f,n+1)),f(f,1))", "#NUM!"},
	})
}

type budgetCase struct{ f, want string }

// budgeted checks the values of formulas, and that none allocates more
// than most megabytes, garbage included.
func budgeted(t *testing.T, most uint64, cases []budgetCase) {
	t.Helper()
	b := book(map[string]any{"A1": 1, "A2": 2})
	for _, tc := range cases {
		v, d, n := measure(t, b, tc.f)
		if got := v.show(); got != tc.want {
			t.Errorf("%s = %s, want %s", tc.f, got, tc.want)
		}
		if n>>20 > most {
			t.Errorf("%s allocated %d MB", tc.f, n>>20)
		}
		t.Logf("%s: %v, %d MB", tc.f, d, n>>20)
	}
}

// A formula neither dynamic nor an array one, as loaded from an old file,
// takes from a range given for one value the cell on its own row.
func TestChoicesAndLookupsCrossed(t *testing.T) {
	s, e := newSource()
	for cell, v := range map[string]int{
		"A1": 1, "A2": 2, "A3": 3,
		"D1": 1, "D2": 2, "D3": 3, "E1": 10, "E2": 20, "E3": 30,
		"F1": 1, "F2": 1, "F3": 2, "G1": 0, "G2": 0, "G3": 1,
	} {
		s.set(e, cell, v)
	}
	for _, x := range []struct{ cell, f, want string }{
		{"K3", `VLOOKUP(A:A,D:E,2,FALSE)`, "30"},
		{"K2", `VLOOKUP(3,D1:E3,F1:F3,FALSE)`, "3"},
		{"L2", `MATCH(A:A,D:D,0)`, "2"},
		{"M3", `LOOKUP(A:A,D1:D3,E1:E3)`, "30"},
		{"N3", `SWITCH(A1:A3,1,"a",2,"b",3,"c")`, `"c"`},
		{"N2", `SWITCH(2,A1:A3,"x","no")`, `"x"`},
		{"O3", `CHOOSE(A1:A3,"a","b","c")`, `"c"`},
		{"P3", `IFS(G1:G3,"yes",TRUE,"no")`, `"yes"`},
		{"Q3", `IFS(TRUE,A1:A3)`, "3"},
		// What is taken as a table is not crossed.
		{"R3", `SUMPRODUCT(--ISNUMBER(MATCH(A1:A3,D1:D3,0)))`, "3"},
		{"S3", `SUM(INDEX(ISNUMBER(MATCH(A1:A3,D1:D3,0))*1,0))`, "3"},
		{"T3", `LOOKUP(2,1/ISNUMBER(MATCH(A1:A3,D1:D3,0)),E1:E3)`, "30"},
		{"U3", `VLOOKUP(3,CHOOSE({1,2},D:D,E:E),2,FALSE)`, "30"},
	} {
		s.set(e, x.cell, "="+x.f)
		r, c, _ := ParseCell(x.cell)
		if got := s.cells[[3]int{0, r, c}].show(); got != x.want {
			t.Errorf("%s =%s: %s, want %s", x.cell, x.f, got, x.want)
		}
	}
	// The same formulas typed in give one result per cell.
	for _, x := range []struct{ cell, f, want string }{
		{"H1", `VLOOKUP(A1:A3,D1:E3,2,FALSE)`, "10 20 30"},
		{"I1", `MATCH(A1:A3,D1:D3,0)`, "1 2 3"},
		{"J1", `LOOKUP(A1:A3,D1:D3,E1:E3)`, "10 20 30"},
		{"V1", `SWITCH(A1:A3,1,"a",2,"b",3,"c")`, `"a" "b" "c"`},
		{"W1", `CHOOSE(A1:A3,"a","b","c")`, `"a" "b" "c"`},
		{"X1", `IFS(G1:G3,"yes",TRUE,"no")`, `"no" "no" "yes"`},
	} {
		s.dynamic(e, x.cell, x.f)
		_, c, _ := ParseCell(x.cell)
		got := fmt.Sprint(s.cells[[3]int{0, 1, c}].show(), " ", s.cells[[3]int{0, 2, c}].show(), " ", s.cells[[3]int{0, 3, c}].show())
		if got != x.want {
			t.Errorf("%s =%s: %s, want %s", x.cell, x.f, got, x.want)
		}
	}
}
