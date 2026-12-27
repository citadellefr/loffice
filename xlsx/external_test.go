package xlsx

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/citadellefr/loffice/formula"
	"github.com/citadellefr/loffice/opc"
	"github.com/citadellefr/trame/ot"
)

const externalHead = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" +
	`<externalLink xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">`

// externalPrices keeps the values of three sheets of a workbook, the last
// one its author could not refresh.
const externalPrices = externalHead + `<externalBook xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" r:id="rId1">` +
	`<sheetNames><sheetName val="Data"/><sheetName val="L'été &amp; co"/><sheetName val="Broken"/><sheetName val="Absent"/><sheetName val="Empty"/></sheetNames>` +
	`<definedNames><definedName name="Rate" refersTo="=Data!$B$2"/></definedNames>` +
	`<sheetDataSet><sheetData sheetId="0">` +
	`<row r="1"><cell r="A1" t="str"><v>Key</v></cell><cell r="B1" t="str"><v>Price</v></cell></row>` +
	`<row r="2"><cell r="A2" t="str"><v>a &lt; b</v></cell><cell r="B2"><v>10.5</v></cell></row>` +
	`<row r="3"><cell r="A3" t="str"><v>K2</v></cell><cell r="B3"><v>20</v></cell><cell r="C3" t="b"><v>1</v></cell></row>` +
	`<row r="5"><cell r="A5" t="str"><v>K3</v></cell><cell r="B5"><v>30</v></cell><cell r="C5" t="e"><v>#DIV/0!</v></cell></row>` +
	`</sheetData><sheetData sheetId="1"><row r="1"><cell r="A1"><v>7</v></cell></row></sheetData>` +
	`<sheetData sheetId="2" refreshError="1"><row r="1"><cell r="A1"><v>1</v></cell></row></sheetData>` +
	`<sheetData sheetId="4"/></sheetDataSet></externalBook></externalLink>`

const externalDDE = externalHead + `<ddeLink ddeService="Excel" ddeTopic="book"><ddeItems><ddeItem name="A1"/></ddeItems></ddeLink></externalLink>`

// linkedBook is a workbook of one sheet, with the external links given in
// the order its formulas count them.
func linkedBook(t testing.TB, rows string, links ...string) []byte {
	t.Helper()
	var refs strings.Builder
	for i := range links {
		// ids against the order, which is that of the workbook alone
		fmt.Fprintf(&refs, `<externalReference r:id="rIdLink%d"/>`, len(links)-i)
	}
	workbook := strings.Replace(fuzzWorkbook, `</sheets>`, `</sheets><externalReferences>`+refs.String()+`</externalReferences>`, 1)
	workbook = strings.Replace(workbook, `</definedNames>`, `<definedName name="Linked">[1]Data!$B$2:$B$5</definedName></definedNames>`, 1)
	sheet := `<worksheet xmlns="` + mainNS + `"><sheetData>` + rows + `</sheetData></worksheet>`
	p, err := opc.Open(skeleton(t, []byte(workbook), []byte(sheet), []byte(fuzzStyles), []byte(fuzzStrings)), opc.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	rels, err := p.Relationships("xl/workbook.xml")
	if err != nil {
		t.Fatal(err)
	}
	for i := len(links) - 1; i >= 0; i-- {
		name := fmt.Sprintf("externalLinks/externalLink%d.xml", i+1)
		rels = append(rels, opc.Relationship{ID: fmt.Sprintf("rIdLink%d", len(links)-i), Type: relBase + "externalLink", Target: name})
		if err := p.Add("xl/"+name, "application/vnd.openxmlformats-officedocument.spreadsheetml.externalLink+xml", []byte(links[i])); err != nil {
			t.Fatal(err)
		}
	}
	if err := p.Set("xl/_rels/workbook.xml.rels", opc.MarshalRelationships(rels)); err != nil {
		t.Fatal(err)
	}
	out, err := p.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func openLinked(t *testing.T, data []byte) (*Document, *ot.Tree, *Calc) {
	t.Helper()
	d, tree, err := Open(data, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	return d, tree, d.NewCalc(tree, formula.Options{Locale: formula.English})
}

func set(row, col int, fields string) ot.Edit {
	return ot.Edit{{Op: ot.OpCel, ID: "S1", Cells: []ot.Cell{cell(row, col, fields)}}}
}

// at is the value a cell holds, as text.
func at(tree *ot.Tree, row, col int) string {
	v := valueOf(tree.Node("S1").Grid.Cell(row, col))
	switch v.Type {
	case formula.TypeNumber:
		return string(number(v.Num))
	case formula.TypeBool:
		return fmt.Sprint(v.Num != 0)
	}
	return v.Str
}

// A formula that reads another workbook is calculated with the values the
// file keeps of it.
func TestExternalLinkCachedValue(t *testing.T) {
	data := linkedBook(t, `<row r="1"><c r="A1"><f>[1]Data!B2*B1</f><v>21</v></c><c r="B1"><v>2</v></c></row>`, externalPrices)
	d, tree, c := openLinked(t, data)
	edit(t, tree, c, set(1, 2, `{"v":4}`))
	if got := at(tree, 1, 1); got != "42" {
		t.Errorf("recalculated %q, want 42", got)
	}
	_, read, _, _, out := saved(t, d, tree)
	if got := at(read, 1, 1); got != "42" {
		t.Errorf("saved as %q, want 42", got)
	}
	before, after := rawParts(t, data), rawParts(t, out)
	if name := "xl/externalLinks/externalLink1.xml"; !bytes.Equal(before[name], after[name]) || len(after[name]) == 0 {
		t.Errorf("%s changed:\n%s", name, after[name])
	}
}

// Every shape of reference reads the values kept, of any type.
func TestExternalLinkReferences(t *testing.T) {
	other := strings.NewReplacer("10.5", "1000", `val="Data"`, `val="Other"`).Replace(externalPrices)
	d, tree, c := openLinked(t, linkedBook(t, `<row r="1"><c r="A1"><v>1</v></c></row>`, externalPrices, externalDDE, other))
	for i, x := range []struct{ formula, want string }{
		{`[1]Data!A2`, "a < b"},
		{`[1]data!$B$2`, "10.5"},
		{`[3]Other!B2`, "1000"},
		{`[1]Data!C3`, "true"},
		{`[1]Data!C5`, "#DIV/0!"},
		{`'[1]L''été & co'!A1+1`, "8"},
		{`SUM([1]Data!B2:B5)`, "60.5"},
		{`SUM([1]Data!B:B)`, "60.5"},
		{`SUM([1]Data!2:3)`, "30.5"},
		{`SUM([1]Data!B2:B3,[3]Other!B2)`, "1030.5"},
		{`COUNTA([1]Data!A:C)`, "10"},
		{`COUNTBLANK([1]Data!A1:C5)`, "5"},
		{`VLOOKUP("K3",[1]Data!A:C,2,FALSE)`, "30"},
		{`VLOOKUP("k2",[1]Data!$A$1:$B$5,2,0)`, "20"},
		{`_xlfn.XLOOKUP("K2",[1]Data!A:A,[1]Data!B:B)`, "20"},
		{`_xlfn.XLOOKUP("none",[1]Data!A1:A5,[1]Data!B1:B5)`, "#N/A"},
		{`INDEX([1]Data!A:B,MATCH("K3",[1]Data!A:A,0),2)`, "30"},
		{`SUMIF([1]Data!A:A,"K*",[1]Data!B:B)`, "50"},
		{`SUM('[1]Data:L''été & co'!A1:B2)`, "17.5"},
		// known sheets, blank there
		{`[1]Data!A4&"."`, "."},
		{`[1]Data!Z99+1`, "1"},
		{`[1]Empty!A1+1`, "1"},
		{`SUM(Linked)`, "60.5"},
		{`IFERROR([1]Data!C5,"caught")`, "caught"},
		{`ROWS([1]Data!A1:A3)`, "3"},
		{`SUBTOTAL(9,[1]Data!B2:B5)`, "60.5"},
		{`SUMPRODUCT(SUBTOTAL(9,OFFSET([1]Data!B2,{0;1},0)))`, "30.5"},
		// a workbook that is not open
		{`INDIRECT("[1]Data!A2")`, "#REF!"},
		{`SUMPRODUCT(SUBTOTAL(9,INDIRECT({"[1]Data!B2";"[1]Data!B3"})))`, "#REF!"},
		// written with nothing to keep
		{`[1]Absent!A1`, "#REF!"},
		{`[1]Nowhere!A1*2`, "#REF!"},
		{`[2]Data!A1`, "#REF!"},
		{`[9]Data!A1`, "#REF!"},
		{`[1]!Rate`, "#REF!"},
		{`[1]Data!Rate*2`, "#REF!"},
	} {
		row := i + 2
		edit(t, tree, c, set(row, 1, `{"f":`+string(mustJSON(x.formula))+`}`))
		if got := at(tree, row, 1); got != x.want {
			t.Errorf("=%s is %q, want %q", x.formula, got, x.want)
		}
	}
	_ = d
}

// A formula whose source the file keeps no values of keeps its own, once
// calculated again and once saved.
func TestExternalLinkKeepsStoredValue(t *testing.T) {
	broken := externalHead + `<externalBook><sheetNames><sheetName val="Data"/></sheetNames><sheetDataSet><sheetData sheetId="0"><row r="1"><cell r="A1"><v>5</v></cell></row>`
	formulas := []string{
		`[1]Absent!A1*Z1`,
		`[1]Broken!A1*Z1`,
		`[1]Nowhere!A1*Z1`,
		`[2]Data!A1*Z1`,
		`[3]Data!A1*Z1`,
		`[9]Data!A1*Z1`,
		`SUM([1]Absent!A:A)+Z1`,
		`IFERROR([1]Absent!A1,Z1)`,
		`IF(ISERROR([2]Data!A1),Z1,Z1)`,
		`[1]!Rate*Z1`,
		`[1]Data!Rate*Z1`,
		`Z1+SHEET([1]Data!A1)`,
		`Z1+SUMPRODUCT(SUBTOTAL(9,OFFSET([1]Absent!A1,{0;1},0)))`,
		`Z1+SUMPRODUCT(--ISFORMULA([1]Data!A1:A2))`,
	}
	var rows strings.Builder
	for i, f := range formulas {
		fmt.Fprintf(&rows, `<row r="%d"><c r="A%[1]d"><f>%s</f><v>%d</v></c><c r="B%[1]d"><f>A%[1]d*1</f><v>%[3]d</v></c>`, i+1, f, 100+i)
		if i == 0 {
			rows.WriteString(`<c r="Z1"><v>2</v></c>`)
		}
		rows.WriteString(`</row>`)
	}
	data := linkedBook(t, rows.String(), externalPrices, externalDDE, broken)
	d, tree, c := openLinked(t, data)
	check := func(when string, tree *ot.Tree) {
		t.Helper()
		for i, f := range formulas {
			for col := 1; col <= 2; col++ {
				if got, want := at(tree, i+1, col), fmt.Sprint(100+i); got != want {
					t.Errorf("%s: =%s gives %q in column %d, want %s", when, f, got, col, want)
				}
			}
		}
	}
	edit(t, tree, c, set(1, 26, `{"v":3}`))
	check("recalculated", tree)
	_, read, _, _, out := saved(t, d, tree)
	check("saved", read)
	before, after := rawParts(t, data), rawParts(t, out)
	for i := 1; i <= 3; i++ {
		name := fmt.Sprintf("xl/externalLinks/externalLink%d.xml", i)
		if !bytes.Equal(before[name], after[name]) || len(after[name]) == 0 {
			t.Errorf("%s changed:\n%s", name, after[name])
		}
	}
}

// What a file keeps of other workbooks is bounded as its own cells are,
// and read whatever the order and the places it gives.
func TestReadExternalBook(t *testing.T) {
	head := externalHead + `<externalBook><sheetNames><sheetName val="S"/></sheetNames><sheetDataSet>`
	const tail = `</sheetDataSet></externalBook></externalLink>`
	read := func(cells string, left int) (*externalBook, error) {
		return readExternalBook([]byte(head+cells+tail), &left)
	}
	b, err := read(`<sheetData sheetId="7"><row r="1"><cell r="A1"><v>1</v></cell></row></sheetData>`+
		`<sheetData sheetId="0"><row r="3"><cell r="B3"><v>4</v></cell><cell r="A3"><v>3</v></cell><cell r="A3"><v>9</v></cell></row>`+
		`<row r="1"><cell><v>1</v></cell><cell><v>2</v></cell><cell r="XFE1"><v>1</v></cell><cell r="A1048577"><v>1</v></cell></row></sheetData>`, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	x := &b.sheets[0]
	var got []float64
	x.each(formula.Area{R1: 1, C1: 1, R2: formula.MaxRows, C2: formula.MaxCols}, func(_, _ int, v formula.Value) bool {
		got = append(got, v.Num)
		return true
	})
	if fmt.Sprint(got) != "[1 2 3 4]" || x.rows != 3 || x.cols != 2 || !x.known {
		t.Errorf("read %v in %d rows and %d columns, known %v", got, x.rows, x.cols, x.known)
	}
	cell := `<sheetData sheetId="0"><row r="1"><cell r="A1" t="str"><v>text</v></cell></row></sheetData>`
	if _, err := read(cell, externalCellSize+4); err != nil {
		t.Error(err)
	}
	if _, err := read(cell, externalCellSize+3); err != errExternalLarge {
		t.Errorf("past the limit: %v", err)
	}
	for _, bad := range []string{`<v>x</v>`, `<v>1e999</v>`, `<v>NaN</v>`} {
		b, err := read(`<sheetData sheetId="0"><row r="1"><cell r="A1">`+bad+`</cell></row></sheetData>`, 1<<20)
		if err != nil || b.sheets[0].known {
			t.Errorf("%s: sheet known, %v", bad, err)
		}
	}
}
