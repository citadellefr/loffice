package formula

import "unsafe"

// budget is what a formula has spent, against one that would take the
// memory of the machine or calculate for minutes.
type budget struct {
	// running is set while Eval calculates, over once a limit is passed.
	running, over bool
	// held counts the cells of the arrays in use, texts what the texts
	// written into arrays take, in cells too, and made all that was ever
	// made.
	held, texts, made int
}

// maxHeld bounds the cells a formula holds at once, 600 MB: enough for
// several whole columns full to the last row.
const maxHeld = 1 << 23

// maxMade bounds the cells a formula makes in all, a LAMBDA called taking
// the time of callCells: a few seconds of calculation.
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
