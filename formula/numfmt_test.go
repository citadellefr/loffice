package formula

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

var update = flag.Bool("update", false, "rewrite the vectors in testdata/formula")

var nnbsp = string(rune(0x202f))

// formatCases are numbers written by formats, as both the engine and the
// Dart package write them.
var formatCases = []struct {
	l    *Locale
	n    float64
	code string
	want string
}{
	{English, 1234.567, "#,##0.00", "1,234.57"},
	// Cut to 15 digits before it is scaled, or it rounds down.
	{English, 26754.25499999995, "0.00", "26754.26"},
	{English, -1234.567, "#,##0.00;[Red](#,##0.00)", "(1,234.57)"},
	{English, 0, `0.00;-0.00;"zero"`, "zero"},
	{English, -5, "0", "-5"},
	{English, -5, "0;0", "5"},
	{English, -0.001, "0.00", "0.00"},
	{English, 0.25, "0%", "25%"},
	{English, 0.1234, "0.0%", "12.3%"},
	{English, 12345.678, "0.00E+00", "1.23E+04"},
	{English, 0.000123, "0.00E+00", "1.23E-04"},
	{English, 12345, "##0.0E+0", "12.3E+3"},
	{English, 1.5, "# ?/?", "1 1/2"},
	{English, 0.75, "?/4", "3/4"},
	{English, 2, "# ?/?", "2    "},
	{English, 0.333, "# ??/??", "  1/3 "},
	{English, 5, "000", "005"},
	{English, 1234567, "#,##0,", "1,235"},
	{English, 1234567, "0.0,,", "1.2"},
	{English, 3.14159, "#.##", "3.14"},
	{English, 3, "#.##", "3."},
	{English, 0.5, "#.##", ".5"},
	{English, 0, "#", ""},
	{English, 1.5, "0.0?", "1.5 "},
	{English, 123, `"$"#,##0`, "$123"},
	{English, 1234, `[$€-40C] #,##0`, "€ 1,234"},
	{English, 1234.5, "General", "1234.5"},
	{English, 100, `[>=100]"big";"small"`, "big"},
	{English, 5, `[>=100]"big";"small"`, "small"},
	{English, 12, `0 "kg"`, "12 kg"},
	{English, 12, `0\ \k\g`, "12 kg"},
	{English, 1234, "0_);(0)", "1234 "},
	{English, 5551234, "000-0000", "555-1234"},
	{English, 45651, "dd/mm/yyyy", "25/12/2024"},
	{English, 45651, "mmm d, yyyy", "Dec 25, 2024"},
	{English, 45651, "dddd", "Wednesday"},
	{English, 45651.75, "hh:mm", "18:00"},
	{English, 45651.75, "h:mm AM/PM", "6:00 PM"},
	{English, 45651.0000115741, "h:mm:ss", "0:00:01"},
	{English, 0.5000057870, "hh:mm:ss.00", "12:00:00.50"},
	{English, 1.5, "[h]:mm", "36:00"},
	{English, 0.0625, "[mm]:ss", "90:00"},
	{English, 45651, "yy-m-d", "24-12-25"},
	{French, 1234.567, "#,##0.00", "1" + nnbsp + "234,57"},
	{French, 1234.5, `#,##0.00 "€"`, "1" + nnbsp + "234,50 €"},
	{French, 45651, "dddd d mmmm yyyy", "mercredi 25 décembre 2024"},
	{French, 45651, "d mmm yy", "25 déc. 24"},
	{French, 0.5, "0.00%", "50,00%"},
	{French, 1234.5, "General", "1234,5"},
	{English, 1.0 / 3, "General", "0.333333333333333"},
	{English, 1e20, "General", "1E+20"},
	{English, -0.000000000123, "General", "-1.23E-10"},
	{French, 0.1 + 0.2, "General", "0,3"},
	{French, -1234.5, "#,##0.00 \"€\";-#,##0.00 \"€\"", "-1" + nnbsp + "234,50 €"},
	{French, 0.075, "0.0%", "7,5%"},
	{French, 45651.5, "dd/mm/yyyy hh:mm", "25/12/2024 12:00"},
	{French, 45292, "mmmm yyyy", "janvier 2024"},
	{French, 45292, "ddd d mmm", "lun. 1 janv."},
}

func TestFormat(t *testing.T) {
	for _, c := range formatCases {
		if got := c.l.Format(c.n, ParseFormat(c.code), false); got != c.want {
			t.Errorf("%v with %q = %q, want %q", c.n, c.code, got, c.want)
		}
	}
	for _, c := range []struct{ text, code, want string }{
		{"abc", `@ "x"`, "abc x"},
		{"abc", "0.00", "abc"},
		{"abc", `0;0;0;"<"@">"`, "<abc>"},
	} {
		if got := English.FormatText(c.text, ParseFormat(c.code)); got != c.want {
			t.Errorf("%q with %q = %q, want %q", c.text, c.code, got, c.want)
		}
	}
}

// TestFormatVectors writes the cases for the Dart package, which replays
// them.
func TestFormatVectors(t *testing.T) {
	type vector struct {
		Locale string  `json:"locale"`
		N      float64 `json:"n"`
		Code   string  `json:"code"`
		Want   string  `json:"want"`
	}
	var vectors []vector
	for _, c := range formatCases {
		locale := "en"
		if c.l == French {
			locale = "fr"
		}
		vectors = append(vectors, vector{locale, c.n, c.code, c.want})
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(vectors); err != nil {
		t.Fatal(err)
	}
	const path = "../testdata/formula/formats.json"
	if *update {
		if err := os.MkdirAll("../testdata/formula", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if old, err := os.ReadFile(path); err != nil || !bytes.Equal(old, b.Bytes()) {
		t.Fatalf("%s is stale: go test ./formula -run FormatVectors -update", path)
	}
}

// TestFormatsExcel replays what Excel saved for TEXT in its own
// workbooks.
func TestFormatsExcel(t *testing.T) {
	data, err := os.ReadFile("../testdata/formula/formats-excel.json")
	if err != nil {
		t.Fatal(err)
	}
	var vectors []struct {
		Locale   string  `json:"locale"`
		N        float64 `json:"n"`
		Code     string  `json:"code"`
		Want     string  `json:"want"`
		Date1904 bool    `json:"date1904"`
		Bool     bool    `json:"bool"` // n is a boolean
	}
	if err := json.Unmarshal(data, &vectors); err != nil {
		t.Fatal(err)
	}
	for _, v := range vectors {
		l := English
		if v.Locale == "fr" {
			l = French
		}
		var got string
		if v.Bool {
			code := strings.ReplaceAll(v.Code, `"`, `""`)
			got = eval(t, nil, l, "TEXT("+strconv.FormatBool(v.N != 0)+`,"`+code+`")`).Str
		} else {
			got = l.Format(v.N, ParseFormat(v.Code), v.Date1904)
		}
		if got != v.Want {
			t.Errorf("%v with %q = %q, want %q", v.N, v.Code, got, v.Want)
		}
	}
}

// TestFormatHostile formats with malformed codes and codes as long as a
// cell: nothing panics nor takes time beyond their length.
func TestFormatHostile(t *testing.T) {
	long := func(s string) string { return strings.Repeat(s, maxText/len(s)) }
	start := time.Now()
	for _, code := range []string{
		"\u212a\u212a\u212ageneral", "\xff\xfeam/pm", `"open`, "[open", `\`, "_", "*", "a/", "/0", "0/", "E+", "[h].", ";;;;;;",
		long("0"), long("?"), "0." + long("#"), "0." + long("?"), "# " + long("?") + "/" + long("?"), "#" + long(" ") + "/0",
		long("E+"), "0" + long("E+0"), long("/"), long("0/"), long("m "), long("[h]"), long("a/p"), long("@"),
		"h:mm:ss." + long("0"), "[s]." + long("0"), long(";"), long(","), "0" + long("%"), long(`\`),
	} {
		f := ParseFormat(code)
		for _, n := range []float64{0, -1, 0.5, 1234567.891, 1e308, -1e308} {
			English.Format(n, f, false)
			English.Format(n, f, true)
		}
		English.FormatText(long("x"), f)
		if d := time.Since(start); d > time.Minute {
			t.Fatalf("still at %.20q after %v", code, d)
		}
	}
	t.Log(time.Since(start))
}

// Numerators past an int64 are written in full, as the Dart does
// (dart/test/number_format_test.dart has the same cases).
func TestFractionOfHugeNumbers(t *testing.T) {
	for _, c := range []struct {
		n          float64
		code, want string
	}{
		{1e20, "#/16", "1600000000000000000000/16"},
		{1e20, "#/##", "100000000000000000000/1"},
		{1e300, "#/16", "16000000000000000840076164083270723979271497297730546478653665848188839327822531132581942001287165824699271101326142050831080371765766889210316674956587311725574195214825212859805283740716609440949903251759532799121297904623482254081194443884482279913268140621120909485409850711555142189847350408642560/16"},
		{1e300, "#/##", "1000000000000000052504760255204420248704468581108159154915854115511802457988908195786371375080447864043704443832883878176942523235360430575644792184786706982848387200926575803737830233794788090059368953234970799945081119038967640880074652742780142494579258788820056842838115669472196386865459400540160/1"},
		{-1e20, "#/16", "-1600000000000000000000/16"},
		// the numerator is past the largest number
		{1e308, "#/16", "###########"},
	} {
		if got := English.Format(c.n, ParseFormat(c.code), false); got != c.want {
			t.Errorf("%g with %s: got %q, want %q", c.n, c.code, got, c.want)
		}
	}
}

// Go and Dart write the same text for a format with both an exponent and a
// fraction.
func TestFractionWithExponent(t *testing.T) {
	for _, c := range []struct{ code, want string }{
		{"#/#E+0", "0/0E+0"},
		{"0/16E+0", "0/0E+0"},
	} {
		if got := English.Format(1.5, ParseFormat(c.code), false); got != c.want {
			t.Errorf("%s: got %q, want %q", c.code, got, c.want)
		}
	}
}

// A percentage can be past the largest number when the number is not.
func TestPercentPastLargestNumber(t *testing.T) {
	for _, code := range []string{"# ?/?%", "0%"} {
		for _, n := range []float64{1e308, -1e308} {
			if got := English.Format(n, ParseFormat(code), false); got != "###########" {
				t.Errorf("%g with %s: got %q", n, code, got)
			}
		}
	}
}
