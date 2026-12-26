package formula

import (
	"strings"
	"testing"
	"time"
)

// textBook has texts in A1:A3, numbers in B1:B3 and formats in C1:C2.
func textBook() *mapBook {
	return book(map[string]any{
		"A1": "ab-c", "B1": 1, "C1": "0", "D1": "-",
		"A2": "de-f", "B2": 2, "C2": "0.00", "D2": "e",
		"A3": "gh-i", "B3": 3,
	})
}

func textCases(t *testing.T, b Book, cases []struct{ f, want string }) {
	t.Helper()
	for _, tc := range cases {
		if got := strings.Trim(eval(t, b, English, tc.f).show(), `"`); got != tc.want {
			t.Errorf("%s = %s, want %s", tc.f, got, tc.want)
		}
	}
}

// TestTextOfRanges checks that the functions of text give one result for
// each value of a range or an array.
func TestTextOfRanges(t *testing.T) {
	textCases(t, textBook(), []struct{ f, want string }{
		{`ARRAYTOTEXT(LEFT(A1:A3,2),1)`, `{"ab";"de";"gh"}`},
		{`ARRAYTOTEXT(LEFT({"ab","cd"}),1)`, `{"a","c"}`},
		{`ARRAYTOTEXT(LEFT("abc",B1:B3),1)`, `{"a";"ab";"abc"}`},
		{`ARRAYTOTEXT(LEFTB(A1:A3,2),1)`, `{"ab";"de";"gh"}`},
		{`ARRAYTOTEXT(LEFTB({"ab","cd"}),1)`, `{"a","c"}`},
		{`ARRAYTOTEXT(RIGHT(A1:A3,2),1)`, `{"-c";"-f";"-i"}`},
		{`ARRAYTOTEXT(RIGHT({"ab","cd"}),1)`, `{"b","d"}`},
		{`ARRAYTOTEXT(RIGHTB(A1:A3,2),1)`, `{"-c";"-f";"-i"}`},
		{`ARRAYTOTEXT(RIGHTB({"ab","cd"}),1)`, `{"b","d"}`},
		{`ARRAYTOTEXT(MID(A1:A3,2,2),1)`, `{"b-";"e-";"h-"}`},
		{`ARRAYTOTEXT(MID("abc",{1,2},1),1)`, `{"a","b"}`},
		{`ARRAYTOTEXT(MIDB(A1:A3,2,2),1)`, `{"b-";"e-";"h-"}`},
		{`ARRAYTOTEXT(MIDB("abc",{1,2},1),1)`, `{"a","b"}`},
		{`ARRAYTOTEXT(REPT(A1:A3,B1:B3),1)`, `{"ab-c";"de-fde-f";"gh-igh-igh-i"}`},
		{`ARRAYTOTEXT(REPT("x",{1,2}),1)`, `{"x","xx"}`},
		{`ARRAYTOTEXT(REPLACE(A1:A3,1,2,"z"),1)`, `{"z-c";"z-f";"z-i"}`},
		{`ARRAYTOTEXT(REPLACE("abc",{1,2},1,"z"),1)`, `{"zbc","azc"}`},
		{`ARRAYTOTEXT(SUBSTITUTE(A1:A3,"-",""),1)`, `{"abc";"def";"ghi"}`},
		{`ARRAYTOTEXT(SUBSTITUTE("aaa","a","b",{1,2}),1)`, `{"baa","aba"}`},
		{`ARRAYTOTEXT(SUBSTITUTE(A1:A3,"","x"),1)`, `{"ab-c";"de-f";"gh-i"}`},
		{`ARRAYTOTEXT(EXACT(A1:A3,"de-f"),1)`, `{FALSE;TRUE;FALSE}`},
		{`ARRAYTOTEXT(EXACT({"a","A"},"a"),1)`, `{TRUE,FALSE}`},
		{`ARRAYTOTEXT(FIXED(B1:B3,1),1)`, `{"1.0";"2.0";"3.0"}`},
		{`ARRAYTOTEXT(FIXED({1,2},0),1)`, `{"1","2"}`},
		{`ARRAYTOTEXT(DOLLAR(B1:B3,0),1)`, `{"$1";"$2";"$3"}`},
		{`ARRAYTOTEXT(DOLLAR({1,2}),1)`, `{"$1.00","$2.00"}`},
		{`ARRAYTOTEXT(TEXT(B1:B3,"0.0"),1)`, `{"1.0";"2.0";"3.0"}`},
		{`ARRAYTOTEXT(TEXT(1,C1:C2),1)`, `{"1";"1.00"}`},
		{`ARRAYTOTEXT(TEXT({1,2},"00"),1)`, `{"01","02"}`},
		{`ARRAYTOTEXT(VALUE(TEXT(B1:B3,"0")),1)`, `{1;2;3}`},
		{`ARRAYTOTEXT(VALUE({"4","x"}),1)`, `{4,#VALUE!}`},
		{`ARRAYTOTEXT(VALUE(B1:B3),1)`, `{1;2;3}`},
		{`ARRAYTOTEXT(NUMBERVALUE(B1:B3),1)`, `{1;2;3}`},
		{`ARRAYTOTEXT(NUMBERVALUE({"1,5","2"},",","."),1)`, `{1.5,2}`},
		{`ARRAYTOTEXT(VALUETOTEXT(A1:A3,1),1)`, `{"""ab-c""";"""de-f""";"""gh-i"""}`},
		{`ARRAYTOTEXT(VALUETOTEXT({1,2}),1)`, `{"1","2"}`},
		{`ARRAYTOTEXT(VALUETOTEXT("a",{0,1}),1)`, `{"a","""a"""}`},
		{`ARRAYTOTEXT(ARRAYTOTEXT(B1:B3,{0,1}),1)`, `{"1, 2, 3","{1;2;3}"}`},
		{`ARRAYTOTEXT(CONCATENATE(A1:A3,"!"),1)`, `{"ab-c!";"de-f!";"gh-i!"}`},
		{`ARRAYTOTEXT(CONCATENATE({"a","b"},"c"),1)`, `{"ac","bc"}`},
		{`ARRAYTOTEXT(HYPERLINK(A1:A3),1)`, `{"ab-c";"de-f";"gh-i"}`},
		{`ARRAYTOTEXT(HYPERLINK("u",{"a","b"}),1)`, `{"a","b"}`},
		{`ARRAYTOTEXT(FIND("-",A1:A3),1)`, `{3;3;3}`},
		{`ARRAYTOTEXT(FIND({"a","b"},"ab"),1)`, `{1,2}`},
		{`ARRAYTOTEXT(SEARCH("E",A1:A3),1)`, `{#VALUE!;2;#VALUE!}`},
		{`ARRAYTOTEXT(SEARCH({"a","b"},"AB"),1)`, `{1,2}`},
		{`ARRAYTOTEXT(TEXTBEFORE(A1:A3,"-"),1)`, `{"ab";"de";"gh"}`},
		{`ARRAYTOTEXT(TEXTBEFORE({"a-b","c-d"},"-"),1)`, `{"a","c"}`},
		{`ARRAYTOTEXT(TEXTAFTER(A1:A3,"-"),1)`, `{"c";"f";"i"}`},
		{`ARRAYTOTEXT(TEXTAFTER({"a-b","c-d"},"-"),1)`, `{"b","d"}`},
		{`ARRAYTOTEXT(TEXTAFTER("a-b-c","-",{1,2}),1)`, `{"b-c","c"}`},
		{`ARRAYTOTEXT(TEXTAFTER(A1:A3,"z",1,0,0,{"x","y"}),1)`, `{"x","y";"x","y";"x","y"}`},
		{`ARRAYTOTEXT(TEXTAFTER({"a","b"},"z",1,0,0,{"x","y"}),1)`, `{"x","y"}`},

		// The delimiters of an array or a range are taken together, the
		// longest where several begin together.
		{`TEXTBEFORE("a b-c",{"-"," "})`, "a"},
		{`TEXTAFTER("a b-c",{"-"," "},-1)`, "c"},
		{`TEXTBEFORE("Red riding",{"red","R"},1,1)`, ""},
		{`TEXTAFTER("a--b",{"-","--"})`, "b"},
		{`ARRAYTOTEXT(TEXTBEFORE(A1:A3,D1:D2),1)`, `{"ab";"d";"gh"}`},
		{`ARRAYTOTEXT(TEXTAFTER(A1:A3,{"-","e"}),1)`, `{"c";"-f";"i"}`},

		// TEXTSPLIT of several texts gives the first piece of each.
		{`ARRAYTOTEXT(TEXTSPLIT(A1:A3,"-"),1)`, `{"ab";"de";"gh"}`},
		{`ARRAYTOTEXT(TEXTSPLIT({"a b","c d"}," "),1)`, `{"a","c"}`},
		{`ARRAYTOTEXT(TEXTSPLIT(A1:A3,{"-","b"}),1)`, `{"a";"de";"gh"}`},
		{`ARRAYTOTEXT(TEXTSPLIT("a,,b",",",,{FALSE,TRUE}),1)`, `{"a","a"}`},
		{`ARRAYTOTEXT(TEXTSPLIT("a-b c",{"-"," "}),1)`, `{"a","b","c"}`},
		{`ARRAYTOTEXT(TEXTSPLIT({"a-b"},"-"),1)`, `{"a","b"}`},

		// N and T read a range by its first cell, an array value by value.
		{`N(B1:B3)`, "1"},
		{`N(B2:B3)`, "2"},
		{`ARRAYTOTEXT(N(B1:B3*1),1)`, `{1;2;3}`},
		{`ARRAYTOTEXT(N({1,"a",TRUE}),1)`, `{1,0,1}`},
		{`T(A1:A3)`, "ab-c"},
		{`T(B1:B3)`, ""},
		{`ARRAYTOTEXT(T(A1:A3&""),1)`, `{"ab-c";"de-f";"gh-i"}`},
		{`ARRAYTOTEXT(T({"a",1}),1)`, `{"a",""}`},

		// CONCAT and TEXTJOIN gather their arguments.
		{`CONCAT(A1:A2)`, "ab-cde-f"},
		{`TEXTJOIN(";",TRUE,A1:A2)`, "ab-c;de-f"},
	})
}

// TestTextCombined checks that several arrays combine element by element.
func TestTextCombined(t *testing.T) {
	textCases(t, textBook(), []struct{ f, want string }{
		{`ARRAYTOTEXT(MID("abcdef",{1,2,3},{1;2}),1)`, `{"a","b","c";"ab","bc","cd"}`},
		{`ROWS(MID("abcdef",{1,2,3},{1;2}))`, "2"},
		{`COLUMNS(MID("abcdef",{1,2,3},{1;2}))`, "3"},
		{`ARRAYTOTEXT(LEFT({"ab";"cd";"ef"},{1;2}),1)`, `{"a";"cd";#N/A}`},
	})
}

// TestTextErrors checks that an error stays in the result of its own cell.
func TestTextErrors(t *testing.T) {
	b := book(map[string]any{"A1": "abc", "A2": "#DIV/0!", "A3": "cab"})
	textCases(t, b, []struct{ f, want string }{
		{`ARRAYTOTEXT(LEFT(A1:A3,1),1)`, `{"a";#DIV/0!;"c"}`},
		{`ARRAYTOTEXT(FIND("a",A1:A3),1)`, `{1;#DIV/0!;2}`},
	})
}

// TestTextTotals checks the totals taken of the texts of a range.
func TestTextTotals(t *testing.T) {
	b := book(map[string]any{"A1": "abba", "A2": "bob", "A3": "ana", "A4": "", "A5": "Alex"})
	textCases(t, b, []struct{ f, want string }{
		{`SUM(--(LEFT(A1:A5,1)="a"))`, "3"},
		{`SUMPRODUCT(LEN(A1:A5)-LEN(SUBSTITUTE(A1:A5,"a","")))`, "4"},
	})
}

// A cell that is empty is not an argument left out.
func TestTextEmptyCell(t *testing.T) {
	textCases(t, textBook(), []struct{ f, want string }{
		{`FIXED(12.5,Z1)`, "13"},
		{`FIXED(12.5,)`, "12.50"},
		{`ARRAYTOTEXT(FIXED(12.5,Z1:Z2),1)`, `{"13";"13"}`},
		{`NUMBERVALUE("2.5",Z1)`, "#VALUE!"},
		{`NUMBERVALUE("1,000",".",Z1)`, "#VALUE!"},
		{`TEXTBEFORE("a-b","-",Z1)`, "#VALUE!"},
		{`TEXTAFTER("a-b","-",Z1)`, "#VALUE!"},
		{`TEXTBEFORE("a-b","-",)`, "a"},
		{`ARRAYTOTEXT(TEXTSPLIT("a,b;c",",",";",,,Z1),1)`, `{"a","b";"c",}`},
	})
}

// TestTextOfRow checks that an ordinary formula reads a range given for a
// single text by its own row.
func TestTextOfRow(t *testing.T) {
	s, e := newSource()
	for i, x := range []string{"un", "deux", "trois", "quatre", "cinq"} {
		s.set(e, "A"+string(rune('1'+i)), x)
		s.set(e, "B"+string(rune('1'+i)), i+1)
	}
	s.set(e, "C3", "=LEFT(A1:A5,1)")
	s.set(e, "D3", `=TEXT(B:B,"0")`)
	s.set(e, "E3", "=N(B1:B5)")
	for cell, want := range map[string]string{"C3": `"t"`, "D3": `"3"`, "E3": "1"} {
		if got := s.show(cell); got != want {
			t.Errorf("%s = %s, want %s", cell, got, want)
		}
	}
}

// TestTextOfWholeColumns checks that the texts of a whole column are read
// in time and memory in proportion to the cells filled.
func TestTextOfWholeColumns(t *testing.T) {
	b := longBook(1000)
	for _, f := range []string{"LEFT(A:A,1)", `TEXTBEFORE(B:B," ")`, `TEXTSPLIT(B:B," ")`, `ARRAYTOTEXT(LEFT(B:B,{1,2}))`} {
		v, d, n := measure(t, b, f)
		if v.Type == TypeError {
			t.Errorf("%s = %s", f, v.Str)
		}
		if d > 5*time.Second || n > 32<<20 {
			t.Errorf("%s: %v, %d bytes", f, d, n)
		}
	}
}

// Lower case may take more bytes than the letter, as of Ⱥ: the places found
// ignoring case must still be those of the text.
func TestTextFoldedPlaces(t *testing.T) {
	textCases(t, textBook(), []struct{ f, want string }{
		{`TEXTAFTER("ȺȺȺx-","X",1,1)`, "-"},
		{`TEXTBEFORE("ȺȺȺx-y","X",1,1)`, "ȺȺȺ"},
		{`ARRAYTOTEXT(TEXTSPLIT("ȺȺxb","X",,,1),1)`, `{"ȺȺ","b"}`},
		{`SEARCH("x","ȺȺȺx")`, "4"},
		{`SEARCH("ß","STRAẞE")`, "5"},
		{`TEXTBEFORE("STRAẞE","ß",1,1)`, "STRA"},
		{`TEXTAFTER("ȺaẞbẞȺ","ß",2,1)`, "Ⱥ"},
		{`ARRAYTOTEXT(TEXTSPLIT("aẞbßc","ß",,,1),1)`, `{"a","b","c"}`},
	})
}
