package formula

import (
	"encoding/binary"
	"iter"
	"math"
)

// layout tells where a function of criteria takes the range of the values
// it sums, beside the ranges and their criteria.
type layout int

const (
	noSum    layout = iota // COUNTIFS: the first range stands for it
	sumFirst               // SUMIFS
	sumLast                // SUMIF: after a single pair, and optional
)

// ifs is COUNTIF, SUMIFS and their kin, one result for each criterion.
// result is given the values where the criteria are met, and how many cells
// meet them past those the sheets hold, all blank.
func ifs(min, max int, l layout, result func(met iter.Seq[Value], blanks int) Value) *function {
	return &function{min: min, max: max, prepare: func(c *Context, v []Value) func(v []Value) Value {
		m, err := c.matcher(v, l)
		if err != nil {
			return func([]Value) Value { return *err }
		}
		return func(v []Value) Value {
			crits := make([]Value, len(m.tables))
			for i := range crits {
				crits[i] = v[m.first+2*i+1]
			}
			return m.once(crits, func(crits []criterion) Value {
				return result(m.met(crits), m.blanksPast(crits))
			})
		}
	}}
}

func countOf(met iter.Seq[Value], blanks int) Value {
	n := blanks
	for range met {
		n++
	}
	return Num(float64(n))
}

func totalOf(met iter.Seq[Value], _ int) Value {
	sum := 0.0
	for v := range met {
		if v.Type == TypeNumber {
			sum += v.Num
		}
	}
	return Num(sum)
}

func averageOf(met iter.Seq[Value], _ int) Value {
	sum, n := 0.0, 0
	for v := range met {
		if v.Type == TypeNumber {
			sum, n = sum+v.Num, n+1
		}
	}
	if n == 0 {
		return ErrDiv0
	}
	return Num(sum / float64(n))
}

func extremeOf(f func(a, b float64) float64) func(iter.Seq[Value], int) Value {
	return func(met iter.Seq[Value], _ int) Value {
		m, any := 0.0, false
		for v := range met {
			switch {
			case v.Type != TypeNumber:
			case !any:
				m, any = v.Num, true
			default:
				m = f(m, v.Num)
			}
		}
		return Num(m)
	}
}

// matcher finds the cells of ranges of the same shape which meet criteria.
type matcher struct {
	c     *Context
	first int // the first range among the arguments
	area  Area3
	// tables are the values of the ranges of the criteria, sum of the range
	// summed.
	tables []*Table
	sum    *Table

	// results are those found, by their criteria, scans the number of times
	// all the cells were read and indexes what was made of the tables not to
	// read them again.
	results map[string]Value
	scans   int
	indexes []*index
}

// scansBeforeIndex is how many times cells are read for as many criteria
// before an index is made of them.
const scansBeforeIndex = 8

// cellsPerMade is how many cells compared with a criterion take the time of
// one made. A pattern takes that of patternCells.
const (
	cellsPerMade = 16
	patternCells = 32
)

func (c *Context) matcher(v []Value, l layout) (*matcher, *Value) {
	m := &matcher{c: c, results: map[string]Value{}}
	pairs, sum := v, []Value(nil)
	switch {
	case l == sumFirst:
		m.first, pairs, sum = 1, v[1:], v[:1]
	case l == sumLast && len(v) > 2:
		pairs, sum = v[:2], v[2:]
	}
	if len(pairs)%2 != 0 {
		return nil, &ErrValue
	}
	var areas []Area3
	for i := 0; i < len(pairs); i += 2 {
		if r := pairs[i]; r.Type != TypeRange || len(r.Refs) != 1 {
			return nil, &ErrValue
		}
		areas = append(areas, pairs[i].Refs[0])
	}
	m.area = areas[0]
	height, width := m.area.R2-m.area.R1, m.area.C2-m.area.C1
	for _, s := range sum {
		if s.Type != TypeRange || len(s.Refs) != 1 {
			return nil, &ErrValue
		}
		a := s.Refs[0]
		if l == sumLast {
			// the sum range takes the shape of the range, from its first cell
			a = Area3{a.Sheet, Area{R1: a.R1, C1: a.C1, R2: a.R1 + height, C2: a.C1 + width}}
		}
		areas = append(areas, a)
	}
	for _, a := range areas {
		if a.R2-a.R1 != height || a.C2-a.C1 != width {
			return nil, &ErrValue
		}
	}
	tables, err := c.tables(areas)
	if err != nil {
		return nil, err
	}
	m.tables, m.sum = tables[:len(pairs)/2], tables[0]
	if len(sum) > 0 {
		m.sum = tables[len(tables)-1]
	}
	m.indexes = make([]*index, len(m.tables))
	return m, nil
}

// tables are the values of areas of the same shape, bounded alike by the
// cells their sheets hold, to be read by At.
func (c *Context) tables(areas []Area3) ([]*Table, *Value) {
	rows, cols := 0, 0
	for _, a := range areas {
		r, k := c.Book.Size(a.Sheet)
		rows, cols = max(rows, r-a.R1+1), max(cols, k-a.C1+1)
	}
	rows = min(max(rows, 1), areas[0].R2-areas[0].R1+1)
	cols = min(max(cols, 1), areas[0].C2-areas[0].C1+1)
	out := make([]*Table, len(areas))
	for i, a := range areas {
		a.R2, a.C2 = a.R1+rows-1, a.C1+cols-1
		a.Rows, a.Cols = false, false
		out[i] = c.table(a)
		if out[i].Rows != rows || out[i].Cols != cols {
			return nil, &ErrNum
		}
	}
	return out, nil
}

// once is the result f gives for criteria, calculated the first time they
// are met.
func (m *matcher) once(vs []Value, f func(crits []criterion) Value) Value {
	var key []byte
	crits := make([]criterion, len(vs))
	for _, v := range vs {
		key = append(key, byte(v.Type))
		key = binary.LittleEndian.AppendUint64(key, math.Float64bits(v.Num))
		key = binary.AppendUvarint(key, uint64(len(v.Str)))
		key = append(key, v.Str...)
	}
	if out, ok := m.results[string(key)]; ok {
		return out
	}
	for i, v := range vs {
		crits[i] = m.c.criterion(v)
	}
	out := f(crits)
	if m.c.hold(2 + len(key)/64) {
		m.results[string(key)] = out
	}
	return out
}

// met gives the values summed where the criteria are met, row by row.
func (m *matcher) met(crits []criterion) iter.Seq[Value] {
	return func(yield func(Value) bool) {
		n := m.sum.Rows * m.sum.Cols
		// met tells whether cell i, or that which stands for it, meets them.
		met := func(i int) bool {
			for j := range crits {
				t := m.tables[j]
				if !crits[j].match(&t.Cells[t.index(i)]) {
					return false
				}
			}
			return true
		}
		if x, l, ok := m.shortest(crits); ok {
			m.spend(l.n, crits)
			for i := l.first; l.n > 0; l.n-- {
				if met(int(i)) && !yield(m.sum.Cells[m.sum.index(int(i))]) {
					return
				}
				i = x.next[i]
			}
			return
		}
		if m.scans++; m.scans > 1 { // a single result is never refused
			m.spend(n, crits)
		}
		for i := range n {
			if met(i) && !yield(m.sum.Cells[m.sum.index(i)]) {
				return
			}
		}
	}
}

// spend counts the time n cells take to compare with criteria.
func (m *matcher) spend(n int, crits []criterion) {
	cost := 0
	for i := range crits {
		if crits[i].re != nil {
			cost += patternCells
		} else {
			cost++
		}
	}
	m.c.made += n * cost / cellsPerMade
	m.c.hold(0)
}

// blanksPast counts the cells of the ranges past those of the tables when
// blanks meet the criteria.
func (m *matcher) blanksPast(crits []criterion) int {
	for i := range crits {
		if !crits[i].match(&Value{}) {
			return 0
		}
	}
	return (m.area.R2-m.area.R1+1)*(m.area.C2-m.area.C1+1) - m.sum.Rows*m.sum.Cols
}

// index lists the cells of a table by their value.
type index struct {
	lists map[cellKey]cellList
	next  []int32 // for each cell, the next one of the same value
}

type cellKey struct {
	t   Type
	num float64
	str string
}

type cellList struct {
	first int32
	n     int
}

// shortest is the shortest list of cells which holds all those meeting the
// criteria, once enough of them were looked for. There is none when no
// criterion is that a cell has a given value.
func (m *matcher) shortest(crits []criterion) (x *index, l cellList, ok bool) {
	if m.scans < scansBeforeIndex {
		return nil, l, false
	}
	for j := range crits {
		key, is := crits[j].key()
		if !is {
			continue
		}
		if m.indexes[j] == nil {
			if !m.c.hold(m.sum.Rows * m.sum.Cols) {
				return nil, l, false
			}
			m.indexes[j] = newIndex(m.tables[j])
		}
		if found := m.indexes[j].lists[key]; !ok || found.n < l.n {
			x, l, ok = m.indexes[j], found, true
		}
	}
	return x, l, ok
}

func newIndex(t *Table) *index {
	n := t.Rows * t.Cols
	x := &index{lists: map[cellKey]cellList{}, next: make([]int32, n)}
	for i := n - 1; i >= 0; i-- {
		v := t.Cells[t.index(i)]
		key := cellKey{t: v.Type}
		switch v.Type {
		case TypeNumber, TypeBool:
			key.num = v.Num
		case TypeText:
			key.str = foldCase(v.Str)
		case TypeError:
			key.str = v.Str
		default:
			continue
		}
		l := x.lists[key]
		x.next[i] = l.first
		x.lists[key] = cellList{int32(i), l.n + 1}
	}
	return x
}

// key is the value of the cells which meet the criterion, when it is a
// single one: match says the same.
func (cr *criterion) key() (cellKey, bool) {
	switch {
	case cr.op != "=" || cr.re != nil:
		return cellKey{}, false
	case cr.err != "":
		return cellKey{t: TypeError, str: cr.err}, true
	case cr.bool >= 0:
		return cellKey{t: TypeBool, num: float64(cr.bool)}, true
	case cr.isN:
		return cellKey{t: TypeNumber, num: cr.num}, true
	case cr.text != "":
		return cellKey{t: TypeText, str: foldCase(cr.text)}, true
	}
	return cellKey{}, false // empty cells, which a table may not hold
}
