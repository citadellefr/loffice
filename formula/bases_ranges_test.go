package formula

import (
	"strconv"
	"strings"
	"testing"
)

// basesBook has numbers in A, numbers written in the bases 2, 8 and 16 in B,
// C and D, numbers to round in E, small ones in F, G and H, units in I.
func basesBook() *mapBook {
	return book(map[string]any{
		"A1": 5, "A2": 10, "A3": 255,
		"B1": "101", "B2": "1111", "B3": "10000000",
		"C1": "7", "C2": "12", "C3": "77",
		"D1": "A", "D2": "1F", "D3": "7F",
		"E1": 7.5, "E2": -7.5, "E3": 13,
		"F1": 0.1, "F2": 0.5, "F3": 1,
		"G1": 8, "G2": 9, "G3": 10,
		"H1": 0, "H2": 1, "H3": 2,
		"I1": "cm", "I2": "mm", "I3": "km",
	})
}

// TestBasesOfRanges checks that the conversions of bases, the functions of
// bits, the roundings, ERF, CONVERT, ROMAN and RANDBETWEEN give one result
// for each value of an array, and of a range unless they come from the
// Analysis ToolPak, which refuse one.
func TestBasesOfRanges(t *testing.T) {
	b := basesBook()
	const (
		bin, oct, hex = `{"101";"1111";"10000000"}`, `{"7";"12";"77"}`, `{"A";"1F";"7F"}`
		nums, rounded = "{5;10;255}", "{7.5;-7.5;13}"
		places, small = "{8;9;10}", "{0;1;2}"
		units         = `{"cm";"mm";"km"}`
	)
	for _, tc := range []struct {
		f     string // @ is the argument taken value by value
		col   string // the column holding its values
		array string // the same values written in the formula
		atp   bool   // whether a range is refused
	}{
		{"BIN2DEC(@)", "B", bin, true},
		{"BIN2OCT(@)", "B", bin, true},
		{"BIN2HEX(@)", "B", bin, true},
		{"BIN2HEX(101,@)", "G", places, true},
		{"OCT2BIN(@)", "C", oct, true},
		{"OCT2DEC(@)", "C", oct, true},
		{"OCT2HEX(@)", "C", oct, true},
		{"HEX2BIN(@)", "D", hex, true},
		{"HEX2OCT(@)", "D", hex, true},
		{"HEX2DEC(@)", "D", hex, true},
		{"DEC2BIN(@)", "A", nums, true},
		{"DEC2OCT(@)", "A", nums, true},
		{"DEC2HEX(@)", "A", nums, true},
		{"DEC2HEX(5,@)", "G", places, true},
		{"BITAND(@,6)", "A", nums, false},
		{"BITOR(6,@)", "A", nums, false},
		{"BITXOR(@,6)", "A", nums, false},
		{"BITLSHIFT(@,1)", "A", nums, false},
		{"BITLSHIFT(1,@)", "H", small, false},
		{"BITRSHIFT(@,1)", "A", nums, false},
		{"CEILING.MATH(@,4)", "E", rounded, false},
		{"CEILING.MATH(13,@)", "G", places, false},
		{"CEILING.MATH(-7.5,2,@)", "H", small, false},
		{"CEILING.PRECISE(@,4)", "E", rounded, false},
		{"ISO.CEILING(@,4)", "E", rounded, false},
		{"FLOOR.MATH(@,4)", "E", rounded, false},
		{"FLOOR.PRECISE(@,4)", "E", rounded, false},
		{"ERF(@)", "F", "{0.1;0.5;1}", true},
		{"ERF(0,@)", "F", "{0.1;0.5;1}", true},
		{`CONVERT(@,"m","cm")`, "A", nums, true},
		{`CONVERT(1,@,"m")`, "I", units, true},
		{`CONVERT(1,"m",@)`, "I", units, true},
		{"ROMAN(@)", "A", nums, false},
		{"ROMAN(499,@)", "H", small, false},
		{"RANDBETWEEN(@,@)", "A", nums, true},
	} {
		var each []string
		for r := 1; r <= 3; r++ {
			each = append(each, strings.Trim(dateText(t, b, strings.ReplaceAll(tc.f, "@", tc.col+strconv.Itoa(r))), "{}"))
		}
		if strings.Contains(strings.Join(each, ""), "#") {
			t.Errorf("%s on single cells: %v", tc.f, each)
		}
		rng := tc.col + "1:" + tc.col + "3"
		for _, arg := range []string{tc.array, "+" + rng, rng} {
			f, want := strings.ReplaceAll(tc.f, "@", arg), strings.Join(each, ";")
			if arg == rng && tc.atp {
				want = "#VALUE!"
			}
			if got := strings.Trim(dateText(t, b, f), "{}"); got != want {
				t.Errorf("%s = %s, want %s", f, got, want)
			}
		}
	}
	for _, tc := range []struct{ f, want string }{
		{"SUM(BITAND({1,2,3},1))", "{2}"},
		{`CONVERT({1,2},"m",{"cm";"mm"})`, "{100,200;1000,2000}"},
		// An error stays in the cell of its value.
		{"BITAND({1,-1,3},1)", "{1,#NUM!,1}"},
		{`BITLSHIFT({1,"x",3},1)`, "{2,#VALUE!,6}"},
		{`DEC2BIN({1,512,"x"})`, `{"1",#NUM!,#VALUE!}`},
		{`HEX2DEC({"F","G"})`, "{15,#NUM!}"},
		{`CEILING.MATH({6,"x"},5)`, "{10,#VALUE!}"},
		{`ROMAN({1,4000,"x"})`, `{"I",#VALUE!,#VALUE!}`},
		{`CONVERT({1,"x"},"m","cm")`, "{100,#VALUE!}"},
		{`CONVERT(1,"m",{"cm","sec"})`, "{100,#N/A}"},
		{`ERF({0,"x"})`, "{0,#VALUE!}"},
		{`RANDBETWEEN({1,5,"x"},{1,4,3})`, "{1,#NUM!,#VALUE!}"},
		// A blank cell given as the significance is 0, one left out is 1.
		{"CEILING.MATH(6.5,Z1)", "{0}"},
		{"CEILING.MATH(6.5,)", "{7}"},
		{"CEILING.MATH({6.5;2.5},Z1)", "{0;0}"},
		{"FLOOR.PRECISE(6.5)", "{6}"},
	} {
		if got := dateText(t, b, tc.f); got != tc.want {
			t.Errorf("%s = %s, want %s", tc.f, got, tc.want)
		}
	}
}

// TestRandBetweenArrays checks that RANDBETWEEN draws one value for each
// cell of its result, each between its own bounds.
func TestRandBetweenArrays(t *testing.T) {
	b := basesBook()
	for _, tc := range []struct {
		f      string
		lo, hi []float64
	}{
		{"RANDBETWEEN({1,100,1000},{9,199,1999})", []float64{1, 100, 1000}, []float64{9, 199, 1999}},
		{"RANDBETWEEN(1,{1000;1000;1000})", []float64{1, 1, 1}, []float64{1000, 1000, 1000}},
		// The blank cells past those filled are drawn each on their own.
		{"RANDBETWEEN(+Z1:Z3,1000)", []float64{0, 0, 0}, []float64{1000, 1000, 1000}},
	} {
		e, err := Parse(tc.f)
		if err != nil {
			t.Fatal(err)
		}
		draws := 0
		c := &Context{Book: b, Row: 20, Col: 10, Locale: English, Rand: func() float64 {
			draws++
			return float64(draws) / 8
		}}
		v := c.Eval(e)
		if v.Type != TypeArray || draws != len(tc.lo) {
			t.Fatalf("%s: %s, %d draws", tc.f, v.show(), draws)
		}
		for i, lo := range tc.lo {
			x := v.Arr.At(i/v.Arr.Cols, i%v.Arr.Cols)
			want := lo + float64(int(float64(i+1)/8*(tc.hi[i]-lo+1)))
			if x.Type != TypeNumber || x.Num != want {
				t.Errorf("%s: cell %d is %s, want %g", tc.f, i, x.show(), want)
			}
		}
	}
}

// TestBasesCrossed checks that an ordinary formula takes from a range the
// value on its own row, but from the Analysis ToolPak's functions.
func TestBasesCrossed(t *testing.T) {
	s, e := newSource()
	for r := 1; r <= 5; r++ {
		s.set(e, "A"+strconv.Itoa(r), 11*r)
	}
	for _, x := range []struct{ cell, f, want string }{
		{"H3", "CEILING.MATH(A1:A5,5)", "35"},
		{"I3", "ROMAN(A:A)", `"XXXIII"`},
		{"J3", "BITAND(A1:A5,7)", "1"},
		{"K3", "DEC2HEX(A1:A5)", "#VALUE!"},
		{"L3", "RANDBETWEEN(A1:A5,100)", "#VALUE!"},
		{"M3", "DEC2HEX(A3)", `"21"`},
	} {
		s.set(e, x.cell, "="+x.f)
		if got := s.show(x.cell); got != x.want {
			t.Errorf("%s =%s: %s, want %s", x.cell, x.f, got, x.want)
		}
	}
}
