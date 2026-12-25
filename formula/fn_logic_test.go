package formula

import (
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

// TestIfHoldsSingleValues checks that no cell of what IF, IFERROR and IFNA
// give is an array or a range itself.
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
