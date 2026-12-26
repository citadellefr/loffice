package xlsx

import (
	"bytes"
	"cmp"
	"errors"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/citadellefr/loffice/formula"
	"github.com/citadellefr/loffice/internal/xmldom"
	"github.com/citadellefr/loffice/internal/xmltok"
	"github.com/citadellefr/loffice/opc"
)

// externalBook is what the file keeps of another workbook its formulas
// read, nil when it keeps nothing they can be calculated with. Nothing is
// ever read outside the file.
type externalBook struct {
	sheets []externalSheet
}

// externalSheet is a sheet of another workbook, known when the file keeps
// the values its formulas read there.
type externalSheet struct {
	name       string
	known      bool
	cells      []externalCell // by row then column
	rows, cols int
}

type externalCell struct {
	row, col int32
	kind     formula.Type
	num      float64
	str      string
}

// externalCellSize is the memory of a cell, its text apart, counted against
// Limits.MaxCellData.
const externalCellSize = 40

var (
	errNoCache       = errors.New("xlsx: no values kept")
	errExternalLarge = errors.New("xlsx: too many values kept")
)

// readExternal reads the values the file keeps of other workbooks, in the
// order the formulas count them. A link whose part cannot be read keeps
// nothing: the workbook opens without.
func (d *Document) readExternal(root *xmldom.Element) {
	left := d.limits.MaxCellData - d.cellData
	read := map[string]*externalBook{}
	for _, e := range elements(root.Child(mainNS, "externalReferences"), "externalReference") {
		name := d.externalPart(relID(e, root))
		b, ok := read[name]
		if !ok && name != "" {
			if data, err := d.pkg.Read(name); err == nil {
				b, _ = readExternalBook(data, &left)
			}
			read[name] = b
		}
		d.external = append(d.external, b)
	}
}

// externalPart is the part of an external link of the workbook.
func (d *Document) externalPart(id string) string {
	for _, r := range d.bookRels {
		if r.ID == id && r.Type == relExternalLink && !r.External {
			if name, err := opc.Resolve(d.bookName, r.Target); err == nil {
				return name
			}
		}
	}
	return ""
}

// readExternalBook reads the part of an external link, whose cells take
// what they need of left. A DDE or OLE link has no cells.
func readExternalBook(data []byte, left *int) (*externalBook, error) {
	var b *externalBook
	s := xmltok.New(data)
	for {
		tok, ok := s.Next()
		if !ok {
			break
		}
		if tok.Kind != xmltok.StartElement {
			continue
		}
		var err error
		switch name := local(tok.Name); {
		case name == "externalLink", b != nil && (name == "sheetNames" || name == "sheetDataSet"):
			// what they hold comes next
		case name == "externalBook" && b == nil:
			b = &externalBook{}
		case name == "sheetName" && b != nil:
			raw, _ := tok.Attr("val")
			var val []byte
			if val, err = xmltok.Unescape(nil, raw); err == nil {
				b.sheets = append(b.sheets, externalSheet{name: decodeEscapes(string(val))})
			}
		case name == "sheetData" && b != nil:
			id, _ := tok.Attr("sheetId")
			failed, _ := tok.Attr("refreshError")
			i, bad := strconv.Atoi(string(id))
			if bad != nil || i < 0 || i >= len(b.sheets) || truthy(string(failed)) {
				_, err = s.SkipElement(tok)
				break
			}
			err = b.sheets[i].read(s, left)
		default:
			_, err = s.SkipElement(tok)
		}
		if err != nil {
			return nil, err
		}
	}
	if s.Err() != nil {
		return nil, s.Err()
	}
	if b == nil {
		return nil, errNoCache
	}
	return b, nil
}

// read reads the cells of a <sheetData> element just opened. The sheet
// stays unknown when one has a value that cannot be read.
func (x *externalSheet) read(s *xmltok.Scanner, left *int) error {
	x.known, x.cells = true, nil
	depth := s.Depth()
	row, col := 0, 0
	for {
		tok, ok := s.Next()
		if !ok {
			return s.Err()
		}
		if tok.Kind == xmltok.EndElement && s.Depth() < depth {
			break
		}
		if tok.Kind != xmltok.StartElement {
			continue
		}
		switch local(tok.Name) {
		case "row":
			row, col = row+1, 0
			if r, ok := tok.Attr("r"); ok {
				n, err := strconv.Atoi(string(r))
				if err != nil {
					n = 0
				}
				row = n
			}
			continue
		case "cell":
		default:
			if _, err := s.SkipElement(tok); err != nil {
				return err
			}
			continue
		}
		at := row
		col++
		if r, ok := tok.Attr("r"); ok {
			if at, col, ok = formula.ParseCell(string(r)); !ok {
				at = 0
			}
		}
		kind, _ := tok.Attr("t")
		raw, err := s.SkipElement(tok)
		if err != nil {
			return err
		}
		v, ok, err := externalValue(raw, string(kind))
		if err != nil {
			return err
		}
		if !ok {
			x.known = false
		}
		if v.Type == formula.TypeBlank || at < 1 || at > formula.MaxRows || col < 1 || col > formula.MaxCols {
			continue
		}
		if *left -= externalCellSize + len(v.Str); *left < 0 {
			return errExternalLarge
		}
		x.cells = append(x.cells, externalCell{int32(at), int32(col), v.Type, v.Num, v.Str})
		x.rows, x.cols = max(x.rows, at), max(x.cols, col)
	}
	order := func(a, b externalCell) int {
		return cmp.Or(cmp.Compare(a.row, b.row), cmp.Compare(a.col, b.col))
	}
	if !slices.IsSortedFunc(x.cells, order) {
		slices.SortStableFunc(x.cells, order)
	}
	x.cells = slices.CompactFunc(x.cells, func(a, b externalCell) bool { return order(a, b) == 0 })
	return nil
}

// externalValue reads the value of a <cell> element of the type given,
// blank without one, and tells whether it could be understood.
func externalValue(raw []byte, kind string) (formula.Value, bool, error) {
	var text []byte
	found := false
	s := xmltok.New(raw)
	for {
		tok, ok := s.Next()
		if !ok {
			break
		}
		if tok.Kind != xmltok.StartElement || local(tok.Name) != "v" {
			continue
		}
		body, err := s.SkipElement(tok)
		if err != nil {
			return formula.Value{}, false, err
		}
		found = true
		if tok.SelfClosing {
			continue
		}
		body = body[tok.End-tok.Offset:]
		if text, err = xmltok.Unescape(nil, body[:bytes.LastIndexByte(body, '<')]); err != nil {
			return formula.Value{}, false, err
		}
	}
	if s.Err() != nil {
		return formula.Value{}, false, s.Err()
	}
	if kind == "str" && found {
		return formula.Str(decodeEscapes(string(text))), true, nil
	}
	v := strings.TrimSpace(string(text))
	if v == "" {
		return formula.Value{}, true, nil
	}
	switch kind {
	case "", "n":
		n, err := strconv.ParseFloat(v, 64)
		return formula.Num(n), err == nil && !math.IsInf(n, 0) && !math.IsNaN(n), nil
	case "b":
		return formula.Boolean(truthy(v)), true, nil
	case "e":
		return formula.Err(v), true, nil
	}
	return formula.Value{}, false, nil
}

// find is the place of the first cell at row and col or after.
func (x *externalSheet) find(row, col int) int {
	return sort.Search(len(x.cells), func(i int) bool {
		c := &x.cells[i]
		return int(c.row) > row || int(c.row) == row && int(c.col) >= col
	})
}

func (c *externalCell) value() formula.Value {
	return formula.Value{Type: c.kind, Num: c.num, Str: c.str}
}

func (x *externalSheet) value(row, col int) formula.Value {
	if i := x.find(row, col); i < len(x.cells) && int(x.cells[i].row) == row && int(x.cells[i].col) == col {
		return x.cells[i].value()
	}
	return formula.Value{}
}

// each calls f with the cells of an area, until it returns false.
func (x *externalSheet) each(a formula.Area, f func(row, col int, v formula.Value) bool) {
	for i := x.find(a.R1, a.C1); i < len(x.cells); {
		c := &x.cells[i]
		row, col := int(c.row), int(c.col)
		switch {
		case row > a.R2:
			return
		case col < a.C1:
			i = x.find(row, a.C1)
		case col > a.C2:
			i = x.find(row+1, a.C1)
		default:
			if !f(row, col, c.value()) {
				return
			}
			i++
		}
	}
}

// External gives the handles of sheets of another workbook, from -1 down
// in the order of the links and of their sheets.
func (c *Calc) External(book, first, last string) ([]int, bool) {
	n, err := strconv.Atoi(book)
	if err != nil || n < 1 || n > len(c.external) || c.external[n-1] == nil {
		return nil, false
	}
	sheets := c.external[n-1].sheets
	named := func(name string) int {
		return slices.IndexFunc(sheets, func(x externalSheet) bool { return strings.EqualFold(x.name, name) })
	}
	i := named(first)
	j := i
	if last != "" {
		j = named(last)
	}
	if i < 0 || j < 0 {
		return nil, false
	}
	base := -1
	for _, b := range c.external[:n-1] {
		if b != nil {
			base -= len(b.sheets)
		}
	}
	var out []int
	for k := min(i, j); k <= max(i, j); k++ {
		if !sheets[k].known {
			return nil, false
		}
		out = append(out, base-k)
	}
	return out, true
}

// externalSheet is the sheet of another workbook a handle of External
// stands for.
func (c *Calc) externalSheet(handle int) *externalSheet {
	i := -1 - handle
	for _, b := range c.external {
		if b == nil {
			continue
		}
		if i < len(b.sheets) {
			return &b.sheets[i]
		}
		i -= len(b.sheets)
	}
	return &externalSheet{}
}
