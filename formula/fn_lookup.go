package formula

import (
	"math"
	"slices"
	"strconv"
	"strings"
)

func init() {
	add(map[string]*function{
		"VLOOKUP": withOptions("VLOOKUP", fn(3, 4, func(c *Context, v []Value) Value { return c.tableLookup(v, false) }), 3),
		"HLOOKUP": withOptions("HLOOKUP", fn(3, 4, func(c *Context, v []Value) Value { return c.tableLookup(v, true) }), 3),
		"LOOKUP": fn(2, 3, func(c *Context, v []Value) Value {
			x := v[0]
			many := several(x)
			if !many {
				if x = c.scalar(x); x.Type == TypeError {
					return x
				}
			}
			t := c.array(v[1])
			var keys, results []Value
			switch {
			case len(v) > 2:
				keys, results = vector(t), vector(c.array(v[2]))
			case t.Cols > t.Rows:
				keys, results = row(t, 0), row(t, t.Rows-1)
			default:
				keys, results = column(t, 0), column(t, t.Cols-1)
			}
			n := len(keys)
			keys = blankless(keys)
			find := func(x Value) Value {
				if x.Type == TypeError {
					return x
				}
				i, _ := approximate(keys, n, x, 1, comparable)
				if i < 0 || i >= len(results) {
					return ErrNA
				}
				return results[i]
			}
			if !many {
				return find(x)
			}
			return c.mapValues(x, func(x Value) Value { return filled(find(x)) })
		}),
		"MATCH": withOptions("MATCH", fn(2, 3, func(c *Context, v []Value) Value {
			x := v[0]
			many := several(x)
			if !many {
				if x = c.scalar(x); x.Type == TypeError {
					return x
				}
			}
			t := c.array(v[1])
			if t.Rows > 1 && t.Cols > 1 {
				return ErrNA
			}
			kind := 1.0
			if len(v) > 2 && v[2].Type != TypeBlank {
				var err *Value
				if kind, err = c.number(v[2]); err != nil {
					return *err
				}
			}
			keys := vector(t)
			n := len(keys)
			if kind != 0 {
				keys = blankless(keys)
			}
			find := func(x Value) Value {
				if x.Type == TypeError {
					return x
				}
				var i int
				switch {
				case kind == 0:
					i = exact(keys, x, true, false)
				case kind > 0:
					i, _ = approximate(keys, n, x, 1, comparable)
				default:
					i, _ = approximate(keys, n, x, -1, comparable)
				}
				if i < 0 {
					return ErrNA
				}
				return Num(float64(i + 1))
			}
			if !many {
				return find(x)
			}
			return c.mapValues(x, find)
		}), 2),
		"XMATCH": withOptions("XMATCH", fn(2, 4, func(c *Context, v []Value) Value {
			t := c.array(v[1])
			if t.Rows > 1 && t.Cols > 1 {
				return ErrValue
			}
			mode, search, err := c.modes(v, 2)
			if err != nil {
				return *err
			}
			return c.mapValues(v[0], func(x Value) Value {
				if x.Type == TypeError {
					return x
				}
				i := xfind(vector(t), x, mode, search)
				if i < 0 {
					return ErrNA
				}
				return Num(float64(i + 1))
			})
		}), 2, 3),
		"XLOOKUP": withOptions("XLOOKUP", &function{min: 3, max: 6, call: func(c *Context, args []Expr) Value {
			v := make([]Value, len(args))
			for i, a := range args {
				if i != 3 {
					v[i] = c.Eval(a)
				}
			}
			keys := c.array(v[1])
			if keys.Rows > 1 && keys.Cols > 1 {
				return ErrValue
			}
			mode, search, err := c.modes(v, 4)
			if err != nil {
				return *err
			}
			byRow := keys.Cols == 1
			// What is given when nothing is found, calculated once for all
			// the values looked up.
			var none *Value
			find := func(x Value) Value {
				if x.Type == TypeError {
					return x
				}
				i := xfind(vector(keys), x, mode, search)
				if i < 0 {
					if len(args) > 3 {
						if _, missing := args[3].(missingExpr); !missing {
							if none == nil {
								v := c.Eval(args[3])
								none = &v
							}
							return *none
						}
					}
					return ErrNA
				}
				if r := v[2]; r.Type == TypeRange && len(r.Refs) == 1 {
					a := r.Refs[0]
					if byRow {
						return Value{Type: TypeRange, Refs: []Area3{{a.Sheet, Area{R1: a.R1 + i, R2: a.R1 + i, C1: a.C1, C2: a.C2}}}}
					}
					return Value{Type: TypeRange, Refs: []Area3{{a.Sheet, Area{R1: a.R1, R2: a.R2, C1: a.C1 + i, C2: a.C1 + i}}}}
				}
				t := c.array(v[2])
				if byRow {
					if i >= t.Rows {
						return ErrValue
					}
					return table(row(t, i), 1, t.Cols)
				}
				if i >= t.Cols {
					return ErrValue
				}
				return table(column(t, i), t.Rows, 1)
			}
			if lookup := c.array(v[0]); len(lookup.Cells) > 1 {
				return c.xlookupEach(lookup, c.array(v[2]), byRow, find)
			}
			return find(c.scalar(v[0]))
		}}, 4, 5),
		"INDEX": {min: 2, max: 4, call: indexCall},
		"ROW": {max: 1, call: func(c *Context, args []Expr) Value {
			if len(args) == 0 {
				return Num(float64(c.Row))
			}
			return c.places(c.Eval(args[0]), false)
		}},
		"COLUMN": {max: 1, call: func(c *Context, args []Expr) Value {
			if len(args) == 0 {
				return Num(float64(c.Col))
			}
			return c.places(c.Eval(args[0]), true)
		}},
		"ROWS":    extent("ROW", false),
		"COLUMNS": extent("COLUMN", true),
		"OFFSET": {min: 3, max: 5, volatile: true, call: func(c *Context, args []Expr) Value {
			v := c.Eval(args[0])
			if v.Type != TypeRange || len(v.Refs) != 1 {
				return ErrValue
			}
			a := v.Refs[0]
			var at []int // the arguments given
			var vs []Value
			for i := 1; i < len(args); i++ {
				if _, missing := args[i].(missingExpr); !missing {
					at, vs = append(at, i-1), append(vs, c.Eval(args[i]))
				}
			}
			return c.refsOf(vs, func(vs []Value) Value {
				n := [4]float64{2: float64(a.R2 - a.R1 + 1), 3: float64(a.C2 - a.C1 + 1)}
				for k, i := range at {
					x, err := c.number(vs[k])
					if err != nil {
						return *err
					}
					n[i] = math.Trunc(x)
				}
				return offset(a, n)
			})
		}},
		"INDIRECT": {min: 1, max: 2, volatile: true, call: func(c *Context, args []Expr) Value {
			return c.refsOf(c.evalAll(args), c.indirect)
		}},
		"ADDRESS": {min: 2, max: 5, prepare: address},
		"TRANSPOSE": fn(1, 1, func(c *Context, v []Value) Value {
			t := c.array(v[0])
			out := &Table{Rows: t.Cols, Cols: t.Rows, Cells: make([]Value, len(t.Cells))}
			for i := range t.Rows {
				for j := range t.Cols {
					out.Cells[j*t.Rows+i] = t.At(i, j)
				}
			}
			return Value{Type: TypeArray, Arr: out}
		}),
	})
}

// refsOf is the reference f gives for the arguments of OFFSET or INDIRECT,
// or a TypeRefs of those it gives for each value of arrays, combined as zip
// does. An array of a single value counts as that value.
func (c *Context) refsOf(vs []Value, f func(vs []Value) Value) Value {
	if !slices.ContainsFunc(vs, several) {
		return f(vs)
	}
	v := c.combinePast(vs, func(vs []Value, past bool) Value {
		if past {
			return ErrNA
		}
		return f(vs)
	})
	if v.Type == TypeArray {
		v.Type = TypeRefs
	}
	return v
}

// offset is the area a moved by n[0] rows and n[1] columns, made n[2] rows
// high and n[3] columns wide.
func offset(a Area3, n [4]float64) Value {
	if n[2] == 0 || n[3] == 0 {
		return ErrRef
	}
	r1, c1 := a.R1+int(n[0]), a.C1+int(n[1])
	r2, c2 := r1+int(n[2])-1, c1+int(n[3])-1
	if n[2] < 0 {
		r1, r2 = r1+int(n[2])+1, r1
	}
	if n[3] < 0 {
		c1, c2 = c1+int(n[3])+1, c1
	}
	if r1 < 1 || c1 < 1 || r2 > MaxRows || c2 > MaxCols {
		return ErrRef
	}
	return Value{Type: TypeRange, Refs: []Area3{{a.Sheet, Area{R1: r1, C1: c1, R2: r2, C2: c2}}}}
}

// indirect is the reference INDIRECT reads in a text, written as L1C1 when
// the second argument is FALSE.
func (c *Context) indirect(v []Value) Value {
	s, err := c.text(v[0])
	if err != nil {
		return *err
	}
	if len(v) > 1 {
		a1, err := c.boolean(v[1])
		if err != nil {
			return *err
		}
		if !a1 {
			return c.indirectL1C1(strings.TrimSpace(s))
		}
	}
	tokens, e := Tokens(strings.TrimSpace(s))
	if e != nil || len(tokens) != 1 {
		return ErrRef
	}
	switch tokens[0].Kind {
	case Reference:
		if tokens[0].Ref.Book != "" {
			// That workbook is not open.
			return ErrRef
		}
		return c.ref(tokens[0].Ref)
	case Name:
		x := c.name(nameExpr{name: tokens[0].Text})
		if x.Type != TypeRange {
			return ErrRef
		}
		return x
	}
	return ErrRef
}

// indexCall is INDEX. A row and a column alone give a reference when the first
// argument is one; several of them give one value each.
func indexCall(c *Context, args []Expr) Value {
	v := c.evalAll(args)
	if !slices.ContainsFunc(v[1:], several) {
		return c.indexAt(v, false)
	}
	return c.spread("INDEX", v, func(v []Value) Value { return c.indexAt(v, true) })
}

// indexAt is INDEX for one row and one column. As one of several results, a
// whole row or column gives its first value.
func (c *Context) indexAt(v []Value, one bool) Value {
	var n [3]float64
	for i := range n {
		if i+1 < len(v) && v[i+1].Type != TypeBlank {
			x, err := c.number(v[i+1])
			if err != nil {
				return *err
			}
			n[i] = math.Trunc(x)
		}
	}
	r, k, area := int(n[0]), int(n[1]), max(int(n[2]), 1)
	if r < 0 || k < 0 {
		return ErrValue
	}
	var a Area3
	var t *Table
	var rows, cols int
	if v[0].Type == TypeRange {
		if area > len(v[0].Refs) {
			return ErrRef
		}
		a = v[0].Refs[area-1]
		rows, cols = a.R2-a.R1+1, a.C2-a.C1+1
	} else {
		t = c.array(v[0])
		rows, cols = t.Rows, t.Cols
	}
	if len(v) == 2 && rows == 1 {
		r, k = 1, r
	}
	if r > rows || k > cols {
		return ErrRef
	}
	if one {
		r, k = max(r, 1), max(k, 1)
	}
	if t == nil {
		if r > 0 {
			a.R1, a.R2 = a.R1+r-1, a.R1+r-1
		}
		if k > 0 {
			a.C1, a.C2 = a.C1+k-1, a.C1+k-1
		}
		a.Rows, a.Cols, a.Cell = false, false, false
		return Value{Type: TypeRange, Refs: []Area3{a}}
	}
	switch {
	case r > 0 && k > 0:
		return t.At(r-1, k-1)
	case r > 0:
		return table(row(t, r-1), 1, t.Cols)
	case k > 0:
		return table(column(t, k-1), t.Rows, 1)
	}
	return Value{Type: TypeArray, Arr: t}
}

// address is ADDRESS. Whether an argument is given is told before the empty
// cell it may refer to is read.
func address(c *Context, v []Value) func(v []Value) Value {
	given := func(i int) bool { return len(v) > i && v[i].Type != TypeBlank }
	hasAbs, hasA1, hasSheet := given(2), given(3), given(4)
	return func(v []Value) Value {
		r, err := c.number(v[0])
		if err != nil {
			return *err
		}
		k, err := c.number(v[1])
		if err != nil {
			return *err
		}
		abs := 1.0
		if hasAbs {
			if abs, err = c.number(v[2]); err != nil {
				return *err
			}
		}
		a1 := true
		if hasA1 {
			if a1, err = c.boolean(v[3]); err != nil {
				return *err
			}
		}
		row, col := int(r), int(k)
		if row < 1 || col < 1 || row > MaxRows || col > MaxCols || abs < 1 || abs > 4 {
			return ErrValue
		}
		absRow, absCol := abs == 1 || abs == 2, abs == 1 || abs == 3
		var s string
		if a1 {
			s = colName(col, absCol) + rowName(row, absRow)
		} else {
			rc := func(prefix string, n int, abs bool) string {
				if abs {
					return prefix + strconv.Itoa(n)
				}
				return prefix + "[" + strconv.Itoa(n) + "]"
			}
			s = rc("R", row, absRow) + rc("C", col, absCol)
		}
		if hasSheet {
			sheet, err := c.text(v[4])
			if err != nil {
				return *err
			}
			ref := &Ref{Sheet: sheet}
			// The name of a workbook before that of the sheet is quoted only
			// if one of the two needs it.
			if end := strings.IndexByte(sheet, ']'); strings.HasPrefix(sheet, "[") && end > 1 && end+1 < len(sheet) && identLen(sheet[1:end]) == end-1 {
				ref.Book, ref.Sheet = sheet[1:end], sheet[end+1:]
			}
			s = ref.Prefix() + s
		}
		return Str(s)
	}
}

// extent is ROWS, or with across COLUMNS. numbers, ROW or COLUMN, gives as
// many numbers as the reference it is given has rows or columns: they are
// counted from the reference, which the array would cut at the cells in use
// and hold for nothing.
func extent(numbers string, across bool) *function {
	count := fn(1, 1, func(c *Context, v []Value) Value {
		if isRefs(v[0]) {
			return ErrValue
		}
		if v[0].Type != TypeRange {
			a := c.array(v[0])
			if across {
				return Num(float64(a.Cols))
			}
			return Num(float64(a.Rows))
		}
		r := v[0].Refs[0]
		if across {
			return Num(float64(r.C2 - r.C1 + 1))
		}
		return Num(float64(r.R2 - r.R1 + 1))
	})
	return &function{min: 1, max: 1, call: func(c *Context, args []Expr) Value {
		if x, ok := args[0].(callExpr); ok && x.name == numbers && len(x.args) == 1 {
			v := c.Eval(x.args[0])
			if v.Type != TypeRange || len(v.Refs) != 1 {
				v = c.places(v, across)
			}
			args = []Expr{valueExpr{v}}
		}
		return count.call(c, args)
	}}
}

// places is the row numbers of a reference, or its column numbers: one
// number for a single row or column, else an array of them, which stops at
// the cells the sheet holds for whole columns or rows, and for every row of
// several columns, as their table does.
func (c *Context) places(v Value, across bool) Value {
	if v.Type != TypeRange {
		return ErrValue
	}
	a := v.Refs[0]
	first, last, whole := a.R1, a.R2, a.Cols
	if across {
		first, last, whole = a.C1, a.C2, a.Rows
	}
	if whole || !across && last-first+1 == MaxRows && a.C1 < a.C2 {
		rows, cols := c.Book.Size(a.Sheet)
		if across {
			rows = cols
		}
		last = min(last, max(rows, first))
	}
	n := last - first + 1
	if n == 1 || len(v.Refs) > 1 {
		return Num(float64(first))
	}
	rows, cols := n, 1
	if across {
		rows, cols = 1, n
	}
	t := c.newTable(rows, cols, rows)
	if t == nil {
		return ErrNum
	}
	for i := range t.Cells {
		t.Cells[i] = Num(float64(first + i))
	}
	return Value{Type: TypeArray, Arr: t}
}

func table(cells []Value, rows, cols int) Value {
	return Value{Type: TypeArray, Arr: &Table{Rows: rows, Cols: cols, Cells: cells}}
}

func row(t *Table, i int) []Value {
	return t.Cells[i*t.Cols : (i+1)*t.Cols]
}

func column(t *Table, j int) []Value {
	out := make([]Value, t.Rows)
	for i := range t.Rows {
		out[i] = t.At(i, j)
	}
	return out
}

// vector is the values of a single row or column, or of a table row by
// row.
func vector(t *Table) []Value {
	return t.Cells
}

// tableLookup is VLOOKUP, or HLOOKUP when across.
func (c *Context) tableLookup(v []Value, across bool) Value {
	x, col := v[0], v[2]
	many := several(x) || several(col)
	if !many {
		if x = c.scalar(x); x.Type == TypeError {
			return x
		}
	}
	t := c.array(v[1])
	sorted := true
	var unsure *Value
	if len(v) > 3 && v[3].Type != TypeBlank {
		sorted, unsure = c.boolean(v[3])
	}
	keys := column(t, 0)
	size := t.Cols
	if across {
		keys, size = row(t, 0), t.Rows
	}
	// The keys are copied for each call, and each of an array of options:
	// they count as cells read again.
	if !c.spend(float64(len(keys) / cellsPerRead)) {
		return ErrNum
	}
	n := len(keys)
	if sorted {
		keys = blankless(keys)
	}
	find := func(x, col Value) Value {
		if x.Type == TypeError {
			return x
		}
		at, err := c.number(col)
		if err != nil {
			return *err
		}
		if unsure != nil {
			return *unsure
		}
		k := int(at)
		if k < 1 {
			return ErrValue
		}
		if k > size {
			return ErrRef
		}
		var i int
		if sorted {
			i, _ = approximate(keys, n, x, 1, comparable)
		} else {
			i = exact(keys, x, true, false)
		}
		if i < 0 {
			return ErrNA
		}
		if across {
			return t.At(k-1, i)
		}
		return t.At(i, k-1)
	}
	if !many {
		return find(x, col)
	}
	return c.zip(x, col, func(x, col Value) Value { return filled(find(x, col)) })
}

// same tells whether a key equals the value looked up: text without
// regard to case, with wildcards when asked.
func same(key, x Value, wild bool) bool {
	if x.Type == TypeText && key.Type == TypeText && wild && strings.ContainsAny(x.Str, "*?~") {
		return wildcard(x.Str).MatchString(key.Str)
	}
	if key.Type != x.Type && !(key.Type == TypeBlank || x.Type == TypeBlank) {
		return false
	}
	return compare(key, x) == 0 && (key.Type != TypeBlank || x.Type == TypeBlank)
}

// exact is the index of the first key, or last when backwards, equal to x.
func exact(keys []Value, x Value, wild, backwards bool) int {
	for n := range keys {
		i := n
		if backwards {
			i = len(keys) - 1 - n
		}
		if same(keys[i], x, wild) {
			return i
		}
	}
	return -1
}

// blankless is keys without their trailing blanks, which an approximate
// match never takes: a formula looking up many values would otherwise walk
// over them for each.
func blankless(keys []Value) []Value {
	for len(keys) > 0 && keys[len(keys)-1].Type == TypeBlank {
		keys = keys[:len(keys)-1]
	}
	return keys
}

// ordered tells whether a key takes part in the binary search of XMATCH
// and XLOOKUP, which compares values of every kind as Excel sorts them:
// numbers are below texts, and texts below booleans.
func ordered(key, _ Value) bool {
	return key.Type != TypeBlank && key.Type != TypeError
}

// comparable tells whether a key is of the kind of the value looked up,
// the only keys an approximate match of the other functions considers.
func comparable(key, x Value) bool {
	switch x.Type {
	case TypeNumber, TypeBlank:
		return key.Type == TypeNumber
	}
	return key.Type == x.Type
}

// approximate is the index of the last key no greater than x in keys
// sorted in ascending order, or with order -1 of the last key no smaller
// in keys sorted in descending order. Like Excel, it searches by halves,
// stepping over the keys takes refuses, and stops on a key equal to x:
// which one it finds in keys which are not sorted depends on all of that.
// keys may be cut of their trailing blanks, n being how many there were,
// which the halves are taken of. past is the first key beyond x, -1 when
// there is none or when a key equal to x was found.
func approximate(keys []Value, n int, x Value, order int, takes func(key, x Value) bool) (at, past int) {
	// next is the first key taken from i to end, else one past end.
	next := func(i, end int) int {
		for i <= end && !takes(keys[i], x) {
			i++
		}
		return i
	}
	last := len(keys) - 1
	lo, hi, found := 0, n-1, -1
	past = -1
	for lo <= hi {
		mid := (lo + hi) / 2
		end := min(hi, last)
		m := next(mid, end)
		if m > end {
			hi = mid - 1
			continue
		}
		switch r := compare(keys[m], x) * order; {
		case r == 0:
			// The last of the equal keys which follow, by steps doubled
			// then halved for their runs to cost little.
			for step, grow := 1, true; step > 0; {
				if i := next(m+step, last); i <= last && compare(keys[i], x) == 0 {
					m = i
					if grow {
						step *= 2
						continue
					}
				} else {
					grow = false
				}
				step /= 2
			}
			return m, -1
		case r < 0:
			found, lo = m, m+1
		default:
			past, hi = m, mid-1
		}
	}
	return found, past
}

// modes reads the match and search modes of XMATCH and XLOOKUP, the
// arguments from i on.
func (c *Context) modes(v []Value, i int) (int, int, *Value) {
	mode, search := 0.0, 1.0
	var err *Value
	if len(v) > i && v[i].Type != TypeBlank {
		if mode, err = c.number(v[i]); err != nil {
			return 0, 0, err
		}
	}
	if len(v) > i+1 && v[i+1].Type != TypeBlank {
		if search, err = c.number(v[i+1]); err != nil {
			return 0, 0, err
		}
	}
	if mode < -1 || mode > 2 || search != 1 && search != -1 && search != 2 && search != -2 {
		return 0, 0, &ErrValue
	}
	return int(mode), int(search), nil
}

// xfind is the search of XMATCH and XLOOKUP: exact, or else the next
// smaller (-1) or larger (1) key, or with wildcards (2). The search modes 2
// and -2 search by halves keys sorted in ascending and descending order.
func xfind(keys []Value, x Value, mode, search int) int {
	switch {
	case (search == 2 || search == -2) && mode != 2:
		order := search / 2
		at, past := approximate(blankless(keys), len(keys), x, order, ordered)
		switch {
		case at >= 0 && compare(keys[at], x) == 0:
			return at
		case mode == 0:
			return -1
		case mode*order < 0:
			// The next smaller key is before x in ascending order only.
			return at
		}
		return past
	case mode == 0 || mode == 2:
		return exact(keys, x, mode == 2, search < 0)
	}
	best := -1
	for n := range keys {
		i := n
		if search < 0 {
			i = len(keys) - 1 - n
		}
		k := keys[i]
		if !comparable(k, x) {
			continue
		}
		r := compare(k, x)
		if r == 0 {
			return i
		}
		if r*mode > 0 && (best < 0 || compare(k, keys[best])*mode < 0) {
			best = i
		}
	}
	return best
}

// indirectL1C1 is INDIRECT of a reference written as R1C1.
func (c *Context) indirectL1C1(s string) Value {
	r := &Ref{}
	if i := strings.LastIndexByte(s, '!'); i >= 0 {
		r.Book, r.Sheet, r.LastSheet = splitPrefix(s[:i])
		s = s[i+1:]
	}
	a, ok := readL1C1(s, c.Row, c.Col)
	if !ok || r.Book != "" {
		return ErrRef
	}
	r.Area = a
	return c.ref(r)
}

// xlookupEach is XLOOKUP of several values: the result for each, a row of
// the return array or a column, one under another for a column of values,
// side by side for a row of them. A result that is a single value, an
// error or what is given for no match, fills its place.
func (c *Context) xlookupEach(lookup, ret *Table, byRow bool, find func(Value) Value) Value {
	h, w := ret.Rows, ret.Cols
	if byRow {
		h = 1
	} else {
		w = 1
	}
	column, line := lookup.Cols == 1, lookup.Rows == 1
	if column && h != 1 || line && w != 1 || !column && !line && h*w != 1 {
		return ErrValue
	}
	if !c.room(h * w * len(lookup.Cells)) {
		return ErrNum
	}
	parts := make([][]Value, len(lookup.Cells))
	for i, x := range lookup.Cells {
		r := c.array(find(x))
		switch {
		case len(r.Cells) == 1:
			parts[i] = slices.Repeat(r.Cells, h*w)
		case r.Rows == h && r.Cols == w:
			parts[i] = r.Cells
		default:
			return ErrValue
		}
	}
	n := len(parts)
	switch {
	case column:
		return table(slices.Concat(parts...), n, w)
	case line:
		cells := make([]Value, h*n)
		for j, p := range parts {
			for i, x := range p {
				cells[i*n+j] = x
			}
		}
		return table(cells, h, n)
	}
	cells := make([]Value, n)
	for i, p := range parts {
		cells[i] = p[0]
	}
	return table(cells, lookup.Rows, lookup.Cols)
}
