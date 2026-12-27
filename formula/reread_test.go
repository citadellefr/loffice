package formula

import (
	"math"
	"testing"
)

// columnBook is two columns of rows cells, A the number of its row and B
// one, read without a map for the formulas which read them many times; read
// counts the cells it gave.
type columnBook struct {
	*mapBook
	rows, read int
}

func columns(rows int) *columnBook {
	b := &columnBook{mapBook: book(nil), rows: rows}
	// TREE(n) reads a column in each of its 2^n leaves.
	b.names["TREE"] = "LAMBDA(n,IF(n=0,SUM(C:C),TREE(n-1)+TREE(n-1)))"
	return b
}

func (b *columnBook) Cell(_, r, c int) Value {
	switch {
	case r < 1 || r > b.rows || c > 2:
		return Value{}
	case c == 1:
		return Num(float64(r))
	}
	return Num(1)
}

func (b *columnBook) Cells(a Area3, f func(row, col int, v Value) bool) {
	if a.C1 > 2 {
		return
	}
	for r := a.R1; r <= min(a.R2, b.rows); r++ {
		for c := a.C1; c <= min(a.C2, 2); c++ {
			b.read++
			if !f(r, c, b.Cell(a.Sheet, r, c)) {
				return
			}
		}
	}
}

func (b *columnBook) Size(int) (int, int) { return b.rows, 2 }

// A range read again at each call of a LAMBDA counts in the budget of the
// formula.
func TestRangesReadAgain(t *testing.T) {
	const thousand = 500500 // the sum of A1:A1000
	b := columns(1000)
	for _, tc := range []struct {
		f    string
		want func(r int) float64
	}{
		{"MAP(SEQUENCE(1000),LAMBDA(r,SUM(A1:A1000)))", func(int) float64 { return thousand }},
		{"MAP(SEQUENCE(1000),LAMBDA(r,NPV(r/1000000,A1:A1000)))", func(r int) float64 {
			sum := 0.0
			for i := 1; i <= 1000; i++ {
				sum += float64(i) / math.Pow(1+float64(r)/1000000, float64(i))
			}
			return sum
		}},
		{"MAP(SEQUENCE(1000),LAMBDA(r,COUNTBLANK(A1:C1000)))", func(int) float64 { return 1000 }},
		{"SCAN(0,SEQUENCE(1000),LAMBDA(a,r,a+SUM(B1:B1000)))", func(r int) float64 { return float64(1000 * r) }},
	} {
		v, _, _ := measure(t, b, tc.f)
		if !numbersOnly(v, 1000) {
			t.Errorf("%s = %s, want 1000 numbers", tc.f, v.show())
			continue
		}
		for i, x := range v.Arr.Cells {
			if want := tc.want(i + 1); math.Abs(x.Num-want) > 1e-9*want {
				t.Errorf("%s: value %d = %v, want %v", tc.f, i+1, x.Num, want)
				break
			}
		}
	}
	// A column which holds nothing costs the rows passed to tell so,
	// however it is read again.
	b = columns(1 << 20)
	if v, _, _ := measure(t, b, "SUM(MAP(SEQUENCE(100),LAMBDA(r,SUM(C:C))))"); v.show() != "0" {
		t.Errorf("100 sums of an empty column = %s, want 0", v.show())
	}
	for _, f := range []string{
		"MAP(SEQUENCE(100000),LAMBDA(r,SUM(C:C)))",
		"MAP(SEQUENCE(100000),LAMBDA(r,COUNTBLANK(C:C)))",
		"LET(s,C:C,REDUCE(0,SEQUENCE(100000),LAMBDA(a,r,a+SUM(s))))",
		"TREE(17)",
		"SCAN(0,SEQUENCE(100000),LAMBDA(a,r,a+SUM(C:C)))",
		"BYROW(SEQUENCE(100000),LAMBDA(r,SUM(C:C)))",
		"BYCOL(SEQUENCE(1,16384),LAMBDA(r,SUM(C:C)))",
		"MAKEARRAY(100000,1,LAMBDA(i,j,SUM(C:C)))",
	} {
		if v, _, _ := measure(t, b, f); v.show() != "#NUM!" {
			t.Errorf("%s = %s, want #NUM!", f, v.show())
		}
	}

	if testing.Short() {
		t.Skip("reads billions of cells: run without -short")
	}
	b = columns(100000)
	for _, f := range []string{
		"MAP(SEQUENCE(100000),LAMBDA(r,SUM(A1:A100000)))",
		"MAP(SEQUENCE(100000),LAMBDA(r,NPV(r/1000000,A1:A100000)))",
	} {
		b.read = 0
		v, d, _ := measure(t, b, f)
		t.Logf("%6.2fs %d cells read, %s = %s", d.Seconds(), b.read, f, v.show())
		if v.show() != "#NUM!" {
			t.Errorf("%s = %s, want #NUM!", f, v.show())
		}
		// The first read is free, and the last one passes the budget.
		if most := cellsPerRead*maxMade + 2*b.rows; b.read > most {
			t.Errorf("%s read %d cells, want %d at most", f, b.read, most)
		}
	}
}

// One result over whole columns full to the last row is always computed.
func TestWholeColumnsRead(t *testing.T) {
	const rows = 1 << 20
	b := columns(rows)
	sum := float64(rows) * (rows + 1) / 2
	for _, tc := range []struct {
		f    string
		want float64
	}{
		{"SUM(A:A)", sum},
		{"SUMPRODUCT(A:A,B:B)", sum},
		{"NPV(0.001,A:A)", 1001000}, // 1.001/0.001^2, the sum of i/1.001^i
		{"SUM(A:A)+SUM(A:A)+SUM(A:A)", 3 * sum},
	} {
		v, _, _ := measure(t, b, tc.f)
		if v.Type != TypeNumber || math.Abs(v.Num-tc.want) > 1e-9*tc.want {
			t.Errorf("%s = %s, want %v", tc.f, v.show(), tc.want)
		}
	}
}

// Past 2^53 a period plus one is the same number, which must not keep a
// loop over periods from ending. The payment of such a loan overflows:
// #NUM!.
func TestPeriodsBeyondExactNumbers(t *testing.T) {
	b := book(nil)
	for _, f := range []string{
		"CUMIPMT(0.001,1E+17,1000,1E+17,1E+17,0)",
		"CUMPRINC(0.001,1E+17,1000,1E+17,1E+17,0)",
		"CUMIPMT(0.001,1E+17,1000,1E+17-64,1E+17,0)",
		"CUMPRINC(0.001,1E+17,1000,1E+17-64,1E+17,0)",
	} {
		v, d, _ := measure(t, b, f)
		t.Logf("%6.2fs %s = %s", d.Seconds(), f, v.show())
		if v.show() != "#NUM!" {
			t.Errorf("%s = %s, want #NUM!", f, v.show())
		}
	}
}

// The other loops a number of the formula drives end, whatever its size.
func TestLoopsOfHugeNumbers(t *testing.T) {
	b := book(nil)
	for f, want := range map[string]string{
		`VDB(2400,300,1E+300,0,1E+300)`:      "#NUM!",
		`DDB(2400,300,1E+300,1E+300)`:        "#NUM!",
		`DB(2400,300,1E+300,1E+300)`:         "#NUM!",
		`FACT(1E+300)`:                       "#NUM!",
		`FACTDOUBLE(1E+300)`:                 "#NUM!",
		`PERMUT(1E+300,1E+17)`:               "#NUM!",
		`COMBIN(1E+300,1E+17)`:               "#NUM!",
		`GCD(1E+300,7)`:                      "1",
		`SUBSTITUTE("abc","a","x",1E+17)`:    `"abc"`,
		`SUBSTITUTE("abc","a","x",1E+300)`:   `"abc"`,
		`SUBSTITUTE("aaa","a","x",2.9)`:      `"axa"`,
		`WORKDAY(1,1E+300)`:                  "#NUM!",
		`NETWORKDAYS(1,1E+300)`:              "#NUM!",
		`COUPNUM(1,1E+300,4)`:                "#NUM!",
		`ACCRINT(1,2,1E+300,0.1,1000,4)`:     "#NUM!",
		`ACCRINT(1,1E+300,3,0.1,1000,4)`:     "#NUM!",
		`ACCRINT(-1E+300,2,3,0.1,1000,4)`:    "#NUM!",
		`ACCRINT(1,-1E+300,3,0.1,1000,4)`:    "#NUM!",
		`ACCRINT(1,2958465,2958466,0.1,1,4)`: "#NUM!",
		`ACCRINT(DATE(2300,1,1),DATE(2300,7,1),DATE(2301,1,1),0.1,1000,2)`: "100",
		`ACCRINT(1,2958465,2958465,0.1,1000,4)`:                            "810000",
	} {
		if got := eval(t, b, English, f).show(); got != want {
			t.Errorf("%s = %s, want %s", f, got, want)
		}
	}
}
