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
	// answered is set once a function has computed a result from a series:
	// see later.
	answered bool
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

// hold counts n cells more in use, telling whether the budget allows them.
func (c *Context) hold(n int) bool {
	c.held += n
	c.made += n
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
