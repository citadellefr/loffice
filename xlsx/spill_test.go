package xlsx

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/citadellefr/loffice/formula"
	"github.com/citadellefr/trame/ot"
)

func unzip(t *testing.T, data []byte) map[string]string {
	t.Helper()
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		files[f.Name] = string(b)
	}
	return files
}

func dynamicBook(t *testing.T) (*Document, *ot.Tree, string) {
	t.Helper()
	data, err := os.ReadFile("../testdata/xlsx/blank.xlsx")
	if err != nil {
		t.Fatal(err)
	}
	d, tree, err := Open(data, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	id := firstSheet(tree).ID
	c := NewCalc(tree, formula.Options{})
	e := ot.Edit{{Op: ot.OpCel, ID: id, Cells: []ot.Cell{
		cell(1, 1, `{"f":"SEQUENCE(3)"}`),
		cell(1, 3, `{"v":3}`), cell(2, 3, `{"v":1}`), cell(3, 3, `{"v":2}`),
		cell(1, 5, `{"f":"_xlfn._xlws.SORT(C1:C3)"}`),
		cell(1, 7, `{"f":"_xlfn._xlws.FILTER(C1:C3,C1:C3-1)"}`),
		cell(1, 8, `{"f":"SUM(A1#)"}`),
	}}}
	apply(t, d, tree, e)
	c.Follow(e, nil)
	return d, tree, id
}

// Dynamic formulas keep their spilled area, their metadata and the values
// of the cells they fill through a save, and the package describes them
// the way Excel reads them.
func TestSpillRoundTrip(t *testing.T) {
	d, tree, id := dynamicBook(t)
	want := map[[2]int]string{
		{1, 1}: `{"cm":1,"f":"_xlfn.SEQUENCE(3)","fa":"A1:A3","v":1}`,
		{2, 1}: `{"v":2}`,
		{3, 1}: `{"v":3}`,
		{1, 5}: `{"cm":1,"f":"_xlfn._xlws.SORT(C1:C3)","fa":"E1:E3","v":1}`,
		{2, 5}: `{"v":2}`,
		{3, 5}: `{"v":3}`,
		{1, 7}: `{"cm":1,"f":"_xlfn._xlws.FILTER(C1:C3,C1:C3-1)","fa":"G1:G2","v":3}`,
		{2, 7}: `{"v":2}`,
		{1, 8}: `{"f":"SUM(_xlfn.ANCHORARRAY(A1))","v":6}`,
	}
	for p, w := range want {
		if got := string(tree.Node(id).Grid.Cell(p[0], p[1])); got != w {
			t.Fatalf("cell %v typed: %s, want %s", p, got, w)
		}
	}
	saved, err := d.Save(tree)
	if err != nil {
		t.Fatal(err)
	}
	d2, again, err := Open(saved, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	for p, w := range want {
		if got := string(again.Node(firstSheet(again).ID).Grid.Cell(p[0], p[1])); got != w {
			t.Errorf("cell %v read back: %s, want %s", p, got, w)
		}
	}
	reread := NewCalc(again, formula.Options{})
	more := ot.Edit{{Op: ot.OpCel, ID: firstSheet(again).ID, Cells: []ot.Cell{cell(1, 3, `{"v":6}`)}}}
	apply(t, d2, again, more)
	reread.Follow(more, nil)
	if got := string(again.Node(firstSheet(again).ID).Grid.Cell(3, 5)); got != `{"v":6}` {
		t.Errorf("E3 after C1 changed in the reopened book: %s", got)
	}

	files := unzip(t, saved)
	meta := files["xl/metadata.xml"]
	if !strings.Contains(meta, `name="XLDAPR"`) {
		t.Errorf("metadata.xml: %s", meta)
	}
	if rels := files["xl/_rels/workbook.xml.rels"]; strings.Count(rels, relSheetMetadata) != 1 {
		t.Errorf("workbook relations: %s", rels)
	}
	if types := files["[Content_Types].xml"]; strings.Count(types, typeSheetMetadata) != 1 {
		t.Errorf("content types: %s", types)
	}
	var sheet string
	for name, x := range files {
		if strings.HasPrefix(name, "xl/worksheets/sheet") && strings.Contains(x, "SEQUENCE") {
			sheet = x
		}
	}
	for _, s := range []string{`cm="1"`, `<f t="array" ref="A1:A3">_xlfn.SEQUENCE(3)</f>`, `<f t="array" ref="E1:E3">_xlfn._xlws.SORT(C1:C3)</f>`,
		`<f t="array" ref="G1:G2">_xlfn._xlws.FILTER(C1:C3,C1:C3-1)</f>`, `_xlfn.ANCHORARRAY(A1)`} {
		if !strings.Contains(sheet, s) {
			t.Errorf("sheet lacks %s: %s", s, sheet)
		}
	}

	twice, err := d2.Save(again)
	if err != nil {
		t.Fatal(err)
	}
	files = unzip(t, twice)
	n := 0
	for name := range files {
		if strings.HasPrefix(name, "xl/metadata") {
			n++
		}
	}
	if n != 1 || strings.Count(files["xl/_rels/workbook.xml.rels"], relSheetMetadata) != 1 || strings.Count(files["[Content_Types].xml"], typeSheetMetadata) != 1 {
		t.Errorf("saved twice: %d metadata parts, relations %s", n, files["xl/_rels/workbook.xml.rels"])
	}
	if strings.Count(files["xl/metadata.xml"], "<metadataType ") != 1 {
		t.Errorf("metadata.xml saved twice: %s", files["xl/metadata.xml"])
	}
	_, third, err := Open(twice, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if got := string(json.RawMessage(third.Node(firstSheet(third).ID).Grid.Cell(1, 1))); got != want[[2]int{1, 1}] {
		t.Errorf("A1 after two saves: %s", got)
	}
}

// A formula typed is a dynamic one: saved and opened again, it keeps its
// result, for only those another reading may change carry cm.
func TestTypedFormulasReopened(t *testing.T) {
	data, err := os.ReadFile("../testdata/xlsx/blank.xlsx")
	if err != nil {
		t.Fatal(err)
	}
	d, tree, err := Open(data, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	id := firstSheet(tree).ID
	c := NewCalc(tree, formula.Options{})
	var values []ot.Cell
	for r := 1; r <= 5; r++ {
		values = append(values, cell(r, 1, fmt.Sprintf(`{"v":%d}`, r)), cell(r, 2, fmt.Sprintf(`{"v":%d}`, 10*r)))
	}
	formulas := []struct {
		row, col int
		f        string
		fa, v    string
	}{
		{3, 8, "SUM(IF(A1:A5>2,B1:B5,0))", "H3", "120"},
		{1, 9, "A1:A5+100", "I1:I5", "101"},
		{3, 10, "SUM(A1:A5)", "", "15"},
		{3, 11, "A1+1", "", "2"},
		{3, 12, "SUMPRODUCT(A1:A5*B1:B5)", "", "550"},
		{9, 13, "SUM(VLOOKUP(A1:A5,A1:B5,2,0))", "M9", "150"},
	}
	for _, x := range formulas {
		values = append(values, cell(x.row, x.col, fmt.Sprintf(`{"f":%q}`, x.f)))
	}
	e := ot.Edit{{Op: ot.OpCel, ID: id, Cells: values}}
	apply(t, d, tree, e)
	c.Follow(e, nil)
	saved, err := d.Save(tree)
	if err != nil {
		t.Fatal(err)
	}
	d2, again, err := Open(saved, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	id = firstSheet(again).ID
	check := func(when string, tree *ot.Tree) {
		t.Helper()
		for _, x := range formulas {
			want := fmt.Sprintf(`{"f":%q,"v":%s}`, x.f, x.v)
			if x.fa != "" {
				want = fmt.Sprintf(`{"cm":1,"f":%q,"fa":%q,"v":%s}`, x.f, x.fa, x.v)
			}
			got := strings.ReplaceAll(string(tree.Node(firstSheet(tree).ID).Grid.Cell(x.row, x.col)), `\u003e`, ">")
			if got != want {
				t.Errorf("%s: %s, want %s", when, got, want)
			}
		}
	}
	check("typed", tree)
	check("opened again", again)

	// every formula calculated again, away from its value then back to it
	c = NewCalc(again, formula.Options{})
	for _, v := range []string{`{"v":7}`, `{"v":1}`} {
		e := ot.Edit{{Op: ot.OpCel, ID: id, Cells: []ot.Cell{cell(1, 1, v)}}}
		apply(t, d2, again, e)
		c.Follow(e, nil)
		if got := string(again.Node(id).Grid.Cell(3, 10)); v == `{"v":7}` && !strings.Contains(got, `"v":21`) {
			t.Errorf("J3 not calculated: %s", got)
		}
	}
	check("calculated again", again)
	if got := string(again.Node(id).Grid.Cell(5, 9)); got != `{"v":105}` {
		t.Errorf("I5 calculated again: %s", got)
	}
}

// The marks of a dynamic formula follow the formula typed over it.
func TestTypedFormulaMarks(t *testing.T) {
	tree, c := spillTree(t)
	for r := 1; r <= 3; r++ {
		edit(t, tree, c, ot.Edit{{Op: ot.OpCel, ID: "S1", Cells: []ot.Cell{cell(r, 2, fmt.Sprintf(`{"v":%d}`, r))}}})
	}
	for _, x := range [][2]string{
		{"B1:B3+1", `{"cm":1,"f":"B1:B3+1","fa":"A1:A3","v":2}|{"v":3}`},
		{"1+1", `{"f":"1+1","v":2}|`},
		{"SUM(B1:B3+1)", `{"cm":1,"f":"SUM(B1:B3+1)","fa":"A1","v":9}|`},
		{"SUM(B1:B3*2)", `{"cm":1,"f":"SUM(B1:B3*2)","fa":"A1","v":12}|`},
		{"SUM(B1:B3)", `{"f":"SUM(B1:B3)","v":6}|`},
		{"B1:B3", `{"cm":1,"f":"B1:B3","fa":"A1:A3","v":1}|{"v":2}`},
		{"SUM(B1:B3+1)", `{"cm":1,"f":"SUM(B1:B3+1)","fa":"A1","v":9}|`},
	} {
		edit(t, tree, c, ot.Edit{{Op: ot.OpCel, ID: "S1", Cells: []ot.Cell{cell(1, 1, fmt.Sprintf(`{"f":%q}`, x[0]))}}})
		if got := cells(t, tree, 1, 1, 2); got != x[1] {
			t.Errorf("%s: %s, want %s", x[0], got, x[1])
		}
	}
	// the cell moves with a row inserted above it
	edit(t, tree, c, ot.Edit{{Op: ot.OpIns, ID: "S1", Dim: ot.DimRows, At: 1, N: 1}})
	if got, want := cells(t, tree, 1, 2), `{"cm":1,"f":"SUM(B2:B4+1)","fa":"A2","v":9}`; got != want {
		t.Errorf("moved: %s, want %s", got, want)
	}
}
