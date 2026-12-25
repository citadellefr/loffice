package xlsx

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/citadellefr/loffice/formula"
	"github.com/citadellefr/loffice/opc"
	"github.com/citadellefr/trame/ot"
)

// duplicatedBook is a workbook of two sheets whose table of strings holds
// some twice, plain and rich, as Apache POI writes them.
func duplicatedBook(t *testing.T) []byte {
	t.Helper()
	const (
		rich = `<si><r><t>ri</t></r><r><rPr><b/></rPr><t>che</t></r></si>`
		rel  = `<Relationship Id="%s" Type="` + relBase + `%s" Target="%s"/>`
		rels = `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`
		main = `application/vnd.openxmlformats-officedocument.spreadsheetml.`
	)
	table := []string{"<si><t>a</t></si>", "<si><t>a</t></si>", "<si><t>b</t></si>", rich,
		rich, "<si><t>c</t></si>", "<si><t>b</t></si>", "<si><t>d</t></si>"}
	sheet := func(cells ...string) []byte {
		return []byte(xmlHeader + `<worksheet xmlns="` + mainNS + `"><sheetData>` +
			strings.Join(cells, "") + `</sheetData></worksheet>`)
	}
	c := func(ref string, i int) string { return fmt.Sprintf(`<c r="%s" t="s"><v>%d</v></c>`, ref, i) }
	return zipOf(t, map[string][]byte{
		"[Content_Types].xml": []byte(xmlHeader + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
			`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
			`<Default Extension="xml" ContentType="application/xml"/>` +
			`<Override PartName="/xl/workbook.xml" ContentType="` + main + `sheet.main+xml"/>` +
			`<Override PartName="/xl/worksheets/sheet1.xml" ContentType="` + main + `worksheet+xml"/>` +
			`<Override PartName="/xl/worksheets/sheet2.xml" ContentType="` + main + `worksheet+xml"/>` +
			`<Override PartName="/xl/sharedStrings.xml" ContentType="` + main + `sharedStrings+xml"/></Types>`),
		"_rels/.rels": []byte(xmlHeader + rels + fmt.Sprintf(rel, "r1", "officeDocument", "xl/workbook.xml") + `</Relationships>`),
		"xl/workbook.xml": []byte(xmlHeader + `<workbook xmlns="` + mainNS + `" xmlns:r="` + strings.TrimSuffix(relBase, "/") + `"><sheets>` +
			`<sheet name="One" sheetId="1" r:id="r1"/><sheet name="Two" sheetId="2" r:id="r2"/></sheets></workbook>`),
		"xl/_rels/workbook.xml.rels": []byte(xmlHeader + rels +
			fmt.Sprintf(rel, "r1", "worksheet", "worksheets/sheet1.xml") +
			fmt.Sprintf(rel, "r2", "worksheet", "worksheets/sheet2.xml") +
			fmt.Sprintf(rel, "r3", "sharedStrings", "sharedStrings.xml") + `</Relationships>`),
		"xl/worksheets/sheet1.xml": sheet(
			`<row r="1">`, c("A1", 0), c("B1", 1), c("C1", 2), c("D1", 3), `</row>`,
			`<row r="2">`, c("A2", 4), c("B2", 5), c("C2", 6), c("D2", 7), `</row>`,
			`<row r="3"><c r="A3"><v>1</v></c></row>`),
		"xl/worksheets/sheet2.xml": sheet(`<row r="1">`, c("A1", 2), c("B1", 5), c("C1", 7), `</row>`),
		"xl/sharedStrings.xml": []byte(xmlHeader + `<sst xmlns="` + mainNS + `" count="11" uniqueCount="8">` +
			strings.Join(table, "") + `</sst>`),
	})
}

// fileStrings reads a written workbook by rank, without the reader under
// test: the texts of its <si>, its uniqueCount, and the rank each cell of
// a sheet points to.
func fileStrings(t *testing.T, data []byte, sheet string) (table []string, unique int, cells map[string]int) {
	t.Helper()
	pkg, err := opc.Open(data, opc.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	decode := func(name string, v any) {
		part, err := pkg.Read(name)
		if err == nil {
			err = xml.Unmarshal(part, v)
		}
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	var sst struct {
		Unique int `xml:"uniqueCount,attr"`
		Items  []struct {
			T string   `xml:"t"`
			R []string `xml:"r>t"`
		} `xml:"si"`
	}
	decode("xl/sharedStrings.xml", &sst)
	for _, si := range sst.Items {
		table = append(table, si.T+strings.Join(si.R, ""))
	}
	var ws struct {
		Cells []struct {
			R string `xml:"r,attr"`
			T string `xml:"t,attr"`
			V string `xml:"v"`
		} `xml:"sheetData>row>c"`
	}
	decode(sheet, &ws)
	cells = map[string]int{}
	for _, c := range ws.Cells {
		if c.T == "s" {
			i, err := strconv.Atoi(c.V)
			if err != nil || i < 0 || i >= len(table) {
				t.Fatalf("%s points to string %q of %d", c.R, c.V, len(table))
			}
			cells[c.R] = i
		}
	}
	return table, sst.Unique, cells
}

// texts are the texts of the cells of a sheet that hold some.
func texts(t *testing.T, sheet *ot.Node) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, c := range sheet.Grid.Cells() {
		var f cellFields
		_ = json.Unmarshal(c.Fields, &f)
		if len(f.V) > 0 && f.V[0] == '"' {
			s, err := strconv.Unquote(string(f.V))
			if err != nil {
				t.Fatal(err)
			}
			out[formula.CellName(c.Row, c.Col)] = s
		}
	}
	return out
}

func TestSharedStringsDuplicated(t *testing.T) {
	d, tree, err := Open(duplicatedBook(t), Limits{})
	if err != nil {
		t.Fatal(err)
	}
	one := map[string]string{"A1": "a", "B1": "a", "C1": "b", "D1": "riche", "A2": "riche", "B2": "c", "C2": "b", "D2": "d"}
	two := map[string]string{"A1": "b", "B1": "c", "C1": "d"}
	check := func(tree *ot.Tree) {
		t.Helper()
		sheets := tree.Children("book")
		for i, want := range []map[string]string{one, two} {
			if got := texts(t, sheets[i]); !maps.Equal(got, want) {
				t.Errorf("sheet %d reads %v, want %v", i+1, got, want)
			}
		}
	}
	check(tree)
	for _, cell := range []string{"D1", "A2"} {
		row, col := 1, 4
		if cell == "A2" {
			row, col = 2, 1
		}
		var f cellFields
		_ = json.Unmarshal(tree.Children("book")[0].Grid.Cell(row, col), &f)
		if f.Rich == "" {
			t.Errorf("%s lost its runs", cell)
		}
	}

	// A3 takes a new text, B3 one the table holds already
	id := tree.Children("book")[0].ID
	apply(t, d, tree, ot.Edit{{Op: ot.OpCel, ID: id, Cells: []ot.Cell{
		cell(3, 1, `{"v":"new"}`), cell(3, 2, `{"v":"d"}`),
	}}})
	one["A3"], one["B3"] = "new", "d"
	saved, err := d.Save(tree)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []map[string]string{one, two} {
		table, unique, cells := fileStrings(t, saved, fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1))
		got := map[string]string{}
		for ref, rank := range cells {
			got[ref] = table[rank]
		}
		if !maps.Equal(got, want) {
			t.Errorf("sheet %d written as %v, want %v", i+1, got, want)
		}
		if unique != len(table) || len(table) != 9 {
			t.Errorf("uniqueCount %d, %d <si>, want 9", unique, len(table))
		}
		if i == 0 && (cells["A3"] != slices.Index(table, "new") || cells["B3"] != 7) {
			t.Errorf("A3 is string %d and B3 string %d, want 8 and 7", cells["A3"], cells["B3"])
		}
	}
	_, again, err := Open(saved, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	check(again)
}

// The table read from each workbook of the corpus has as many strings as
// the file has <si>.
func TestSharedStringsCorpus(t *testing.T) {
	proof := false
	for _, f := range workbooks(t) {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		d, tree, err := Open(data, Limits{})
		if err != nil || d.sst == nil {
			continue
		}
		part, err := d.pkg.Read(d.sst.name)
		if err != nil {
			t.Fatal(err)
		}
		var sst struct {
			Items []struct{} `xml:"si"`
		}
		if err := xml.Unmarshal(part, &sst); err != nil {
			t.Logf("%s: not checked: %v", f, err)
			continue
		}
		if len(d.sst.items) != len(sst.Items) {
			t.Errorf("%s: %d strings read of %d", f, len(d.sst.items), len(sst.Items))
		}
		if strings.HasSuffix(f, "poi/FormulaEvalTestData_Copy.xlsx") {
			proof = true
			for _, sheet := range tree.Children("book") {
				if str(sheet, "name") == "EverythingTests" {
					if got := texts(t, sheet)["M7"]; got != "alphanum" {
						t.Errorf("EverythingTests!M7 is %q, want alphanum", got)
					}
					return
				}
			}
			t.Error("no sheet EverythingTests")
		}
	}
	if !proof {
		t.Error("poi/FormulaEvalTestData_Copy.xlsx not read")
	}
}
