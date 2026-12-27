package formula

import "unsafe"

// budget is what a formula has spent, against one that would take the
// memory of the machine or calculate for minutes.
type budget struct {
	// running is set while Eval calculates, over once a limit is passed.
	running, over bool
	// lost is set once the formula reads another workbook whose values are
	// not known.
	lost bool
	// held counts the cells of the arrays in use, texts what the texts
	// written into arrays take, in cells too, and made all that was ever
	// made.
	held, texts, made int
	// cache holds the tables read from areas, which the reads that follow
	// share; cached counts the cells their memory takes. See table.
	cache  map[Area3]*Table
	cached int
	// answered is set once a function has computed a result from a series:
	// see later. read is set once one has read a series: see reread.
	answered, read bool
}

// maxHeld bounds the cells a formula holds at once, 72 bytes each, 600 MB:
// enough for several whole columns full to the last row, on a machine of
// 4 GB. Just under it, seven arrays of 1048576 cells kept by a LET take
// 512 MB and 3 s, on a busy machine.
const maxHeld = 1 << 23

// maxMade bounds the cells a formula makes in all, a LAMBDA called taking
// the time of callCells: a few seconds of calculation. Just under it, 60
// sums of a million cells take 6 s and 145 MB at most, on a busy machine.
// A term of a series computed again (see spend) counts as a cell made, 45
// to 110 ns: NPV and its kind stop after 3 to 8 s, where 100000 rates over
// 100000 flows would take 11 minutes, and as many IRR estimates hours.
const (
	maxMade   = 1 << 26
	callCells = 32
)

// cellsPerRead is how many cells read again take the time of one made: a
// cell of a workbook takes 90 to 200 ns to read the first time and 13 ns from
// what the engine keeps of the area, against 45 to 110 ns for a cell made. A
// row passed takes a sixty-fourth of a cell: 8 to 80 ns where it holds cells
// in other columns, and nothing where the sheet holds none in it or from what
// the engine keeps (see passer). A formula reads 500 million cells again at
// most: 7 s from what the engine keeps, a minute or two for areas that all
// differ, more on a wide sheet whose columns read are nearly empty.
const cellsPerRead = 8

// keptCells is what a table kept takes beyond its cells, in cells.
const keptCells = 4

// exceed stops the formula being calculated, which becomes #NUM!.
func (c *Context) exceed() {
	c.over = true
}

// exceeds tells whether an array of n cells passes a limit, stopping the
// formula when it does.
func (c *Context) exceeds(n, limit int) bool {
	if n > limit {
		c.exceed()
	}
	return n > limit
}

// hold counts n cells made and in use, telling whether the budget allows
// them.
func (c *Context) hold(n int) bool {
	c.made += n
	return c.use(n)
}

// use counts n cells more in use, telling whether the budget allows them.
// The tables kept give way to them.
func (c *Context) use(n int) bool {
	c.held += n
	if c.held+c.texts+c.cached > maxHeld {
		c.cache, c.cached = nil, 0
	}
	if c.held+c.texts > maxHeld || c.made > maxMade {
		c.exceed()
	}
	return !c.over
}

// spend counts work that makes no cell, which takes the time of n cells
// made, telling whether the budget allows it. n may be any number a formula
// gives, such as the periods of a loan.
func (c *Context) spend(n float64) bool {
	n = max(n, 0)
	if !(n <= float64(maxMade-c.made)) {
		c.exceed()
	} else {
		c.made += int(n)
	}
	return !c.over
}

// later tells, as a function starts a result from a series, whether to count
// its terms: all but those of the first of the formula, so that a single
// result is never refused, however long its series.
func (c *Context) later() bool {
	counted := c.answered
	c.answered = true
	return counted
}

// reread tells, as a function starts reading a range or an array, whether to
// count it: all but the first of the formula, which is never refused, however
// long.
func (c *Context) reread() bool {
	counted := c.read
	c.read = true
	return counted
}

// passer is a Book which tells how many rows a read of an area passes at
// most, when that may be fewer than those it spans.
type passer interface{ Passed(a Area3) int }

// readCells calls f with the cells of an area until f returns false, and
// counts the read when counted is set. It tells whether to go on: f did, and
// the budget allows it.
func (c *Context) readCells(a Area3, counted bool, f func(row, col int, v Value) bool) bool {
	if c.over {
		return false
	}
	n, more := 0, true
	c.Book.Cells(a, func(row, col int, v Value) bool {
		n++
		more = f(row, col, v)
		return more
	})
	if counted {
		rows, _ := c.Book.Size(a.Sheet)
		span := max(min(a.R2, rows)-a.R1+1, 0)
		if b, ok := c.Book.(passer); ok {
			span = min(span, b.Passed(a))
		}
		n += span / cellsPerRead
		more = c.spend(float64(n/cellsPerRead)) && more
	}
	return more
}

// room tells whether the budget allows a function to make an array of n
// cells, no more than maxSize.
func (c *Context) room(n int) bool {
	return !c.exceeds(n, maxSize) && c.hold(n)
}

// write counts the text of a value calculated for an array, beyond what a
// cell takes.
func (c *Context) write(v Value) Value {
	if v.Type == TypeText {
		c.texts += len(v.Str) / int(unsafe.Sizeof(v))
		c.hold(0)
	}
	return v
}
