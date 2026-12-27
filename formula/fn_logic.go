package formula

import (
	"math"
	"slices"
)

func init() {
	add(map[string]*function{
		"IF": {min: 1, max: 3, call: func(c *Context, args []Expr) Value {
			cond := c.Eval(args[0])
			if !several(cond) {
				return c.branch(cond, args)
			}
			t := c.grid(cond)
			// A branch no cell takes is not calculated: its size is not
			// known, and does not stretch the result.
			var branches [2]Value
			for i, b := range []bool{true, false} {
				if slices.ContainsFunc(t.Cells, func(v Value) bool {
					is, err := c.boolean(v)
					return err == nil && is == b
				}) {
					branches[i] = c.choice(b, args)
				}
			}
			return c.combine([]Value{{Type: TypeArray, Arr: t}, branches[0], branches[1]}, func(v []Value) Value {
				b, err := c.boolean(v[0])
				if err != nil {
					return *err
				}
				if b {
					return filled(v[1])
				}
				return filled(v[2])
			})
		}},
		"IFS": {min: 2, max: 254, call: func(c *Context, args []Expr) Value {
			if len(args)%2 != 0 {
				return ErrNA
			}
			for i := 0; i < len(args); i += 2 {
				v := c.Eval(args[i])
				if several(v) {
					// The conditions before are single and false.
					return c.cases(Value{}, v, args[i:], func(_, t Value) (bool, *Value) { return c.boolean(t) })
				}
				b, err := c.boolean(v)
				if err != nil {
					return *err
				}
				if b {
					return c.Eval(args[i+1])
				}
			}
			return ErrNA
		}},
		"IFERROR": {min: 2, max: 2, call: func(c *Context, args []Expr) Value {
			return c.instead(args, func(v Value) bool { return v.Type == TypeError })
		}},
		"IFNA": {min: 2, max: 2, call: func(c *Context, args []Expr) Value {
			return c.instead(args, func(v Value) bool { return v.Type == TypeError && v.Str == ErrNA.Str })
		}},
		"AND": logical(func(n, t int) bool { return t == n }),
		"OR":  logical(func(n, t int) bool { return t > 0 }),
		"XOR": logical(func(n, t int) bool { return t%2 == 1 }),
		"NOT": fn(1, 1, func(c *Context, v []Value) Value {
			return c.mapValues(v[0], func(x Value) Value {
				b, err := c.boolean(x)
				if err != nil {
					return *err
				}
				return Boolean(!b)
			})
		}),
		"TRUE":  fn(0, 0, func(*Context, []Value) Value { return Boolean(true) }),
		"FALSE": fn(0, 0, func(*Context, []Value) Value { return Boolean(false) }),
		"SWITCH": {min: 3, max: 254, call: func(c *Context, args []Expr) Value {
			x, rest := c.Eval(args[0]), args[1:]
			match := func(x, v Value) (bool, *Value) {
				switch {
				case x.Type == TypeError:
					return false, &x
				case v.Type == TypeError:
					return false, &v
				}
				return compare(x, v) == 0 && x.Type == v.Type, nil
			}
			if several(x) {
				t := c.grid(x)
				x = Value{Type: TypeArray, Arr: t}
				if !slices.ContainsFunc(t.Cells, func(v Value) bool { return v.Type != TypeError }) {
					return x
				}
				return c.cases(x, c.Eval(rest[0]), rest, match)
			}
			if x = c.scalar(x); x.Type == TypeError {
				return x
			}
			for len(rest) >= 2 {
				v := c.Eval(rest[0])
				if several(v) {
					// The cases before are single and did not match.
					return c.cases(x, v, rest, match)
				}
				is, err := match(x, c.scalar(v))
				if err != nil {
					return *err
				}
				if is {
					return c.Eval(rest[1])
				}
				rest = rest[2:]
			}
			if len(rest) == 1 {
				return c.Eval(rest[0])
			}
			return ErrNA
		}},
		"CHOOSE": {min: 2, max: 255, call: func(c *Context, args []Expr) Value {
			pick := func(v Value) (int, *Value) {
				n, err := c.number(v)
				if err != nil {
					return 0, err
				}
				i := int(math.Trunc(n))
				if i < 1 || i >= len(args) {
					return 0, &ErrValue
				}
				return i, nil
			}
			index := c.Eval(args[0])
			if !several(index) {
				i, err := pick(index)
				if err != nil {
					return *err
				}
				return c.Eval(args[i])
			}
			t := c.grid(index)
			taken := make([]bool, len(args))
			for _, v := range t.Cells {
				if i, err := pick(v); err == nil {
					taken[i] = true
				}
			}
			// As for IF, a value no cell takes is not calculated and
			// does not stretch the result.
			vs := make([]Value, len(args))
			vs[0] = Value{Type: TypeArray, Arr: t}
			for i := 1; i < len(args); i++ {
				if taken[i] {
					vs[i] = c.Eval(args[i])
				}
			}
			return c.combine(vs, func(v []Value) Value {
				i, err := pick(v[0])
				if err != nil {
					return *err
				}
				return filled(v[i])
			})
		}},
		"ISBLANK":   is(func(c *Context, v Value) bool { return v.Type == TypeBlank }),
		"ISERROR":   is(func(c *Context, v Value) bool { return v.Type == TypeError }),
		"ISERR":     is(func(c *Context, v Value) bool { return v.Type == TypeError && v.Str != ErrNA.Str }),
		"ISNA":      is(func(c *Context, v Value) bool { return v.Type == TypeError && v.Str == ErrNA.Str }),
		"ISNUMBER":  is(func(c *Context, v Value) bool { return v.Type == TypeNumber }),
		"ISTEXT":    is(func(c *Context, v Value) bool { return v.Type == TypeText }),
		"ISNONTEXT": is(func(c *Context, v Value) bool { return v.Type != TypeText }),
		"ISLOGICAL": is(func(c *Context, v Value) bool { return v.Type == TypeBool }),
		"ISEVEN":    parity(0),
		"ISODD":     parity(1),
		"ISREF": {min: 1, max: 1, call: func(c *Context, args []Expr) Value {
			v := c.Eval(args[0])
			return Boolean(v.Type == TypeRange || isRefs(v))
		}},
		"ISFORMULA": {min: 1, max: 1, call: func(c *Context, args []Expr) Value {
			v := c.Eval(args[0])
			if v.Type != TypeRange {
				return ErrValue
			}
			f, ok := c.Book.(interface {
				HasFormula(sheet, row, col int) bool
			})
			a := v.Refs[0]
			if a.Sheet < 0 {
				return c.lose()
			}
			if !several(v) || len(v.Refs) > 1 {
				return Boolean(ok && f.HasFormula(a.Sheet, a.R1, a.C1))
			}
			t := c.table(a)
			if c.over {
				return ErrNum
			}
			// The table read is shared: the answers take another, in its place
			// in the count.
			out := &Table{Rows: t.Rows, Cols: t.Cols, Cells: make([]Value, len(t.Cells))}
			for i := range out.Cells {
				out.Cells[i] = Boolean(ok && f.HasFormula(a.Sheet, a.R1+i/t.Cols, a.C1+i%t.Cols))
			}
			return Value{Type: TypeArray, Arr: out}
		}},
		"NA": fn(0, 0, func(*Context, []Value) Value { return ErrNA }),
		"ERROR.TYPE": byValue(1, 1, func(c *Context, v []Value) Value {
			x := c.scalar(v[0])
			if x.Type != TypeError {
				return ErrNA
			}
			for i, code := range []string{"#NULL!", "#DIV/0!", "#VALUE!", "#REF!", "#NAME?", "#NUM!", "#N/A", "#GETTING_DATA"} {
				if x.Str == code {
					return Num(float64(i + 1))
				}
			}
			return ErrNA
		}),
		"TYPE": fn(1, 1, func(c *Context, v []Value) Value {
			x := v[0]
			if x.Type == TypeRange && !singleCell(x) {
				return Num(64)
			}
			switch c.deref(x).Type {
			case TypeNumber, TypeBlank:
				return Num(1)
			case TypeText:
				return Num(2)
			case TypeBool:
				return Num(4)
			case TypeError:
				return Num(16)
			}
			return Num(64)
		}),
		"N": referenced(func(x Value) Value {
			switch x.Type {
			case TypeNumber, TypeBool:
				return Num(x.Num)
			case TypeError:
				return x
			}
			return Num(0)
		}),
	})
}

// referenced is how N and T read their argument: a range by its first
// cell, an array value by value.
func referenced(f func(Value) Value) *function {
	return byValue(1, 1, func(c *Context, v []Value) Value {
		x := v[0]
		switch {
		case x.Type == TypeArray:
			return c.mapValues(x, f)
		case x.Type == TypeRange && len(x.Refs) == 1:
			a := x.Refs[0]
			return f(c.Book.Cell(a.Sheet, a.R1, a.C1))
		}
		return f(c.scalar(x)) // several areas are #VALUE!
	})
}

// several tells whether a value is an array or a range of several values.
func several(v Value) bool {
	return v.Type == TypeRange && !singleCell(v) || v.Type == TypeArray && v.Arr.Rows*v.Arr.Cols > 1
}

func singleCell(v Value) bool {
	return len(v.Refs) == 1 && v.Refs[0].R1 == v.Refs[0].R2 && v.Refs[0].C1 == v.Refs[0].C2
}

// branch is what IF gives for a single condition: only the branch it takes
// is calculated.
func (c *Context) branch(cond Value, args []Expr) Value {
	b, err := c.boolean(cond)
	if err != nil {
		return *err
	}
	return c.choice(b, args)
}

// choice calculates the branch IF takes for a condition.
func (c *Context) choice(cond bool, args []Expr) Value {
	i := 2
	if cond {
		i = 1
	}
	if i >= len(args) {
		return Boolean(cond)
	}
	if _, missing := args[i].(missingExpr); missing {
		return Num(0)
	}
	return c.Eval(args[i])
}

// instead is the first argument, the second in place of the errors caught:
// calculated once at most, and only when there is one. As for IF, it does
// not stretch the result otherwise.
func (c *Context) instead(args []Expr, caught func(Value) bool) Value {
	v := c.Eval(args[0])
	if several(v) {
		v = Value{Type: TypeArray, Arr: c.grid(v)}
		if !slices.ContainsFunc(v.Arr.Cells, caught) {
			return v
		}
		return c.combine([]Value{v, c.Eval(args[1])}, func(v []Value) Value {
			if caught(v[0]) {
				return v[1]
			}
			return v[0]
		})
	}
	if v = c.deref(v); v.Type == TypeArray {
		v = v.Arr.Cells[0]
	}
	if caught(v) {
		return c.Eval(args[1])
	}
	return v
}

// filled is a value an array takes from a cell: an empty one is 0.
func filled(v Value) Value {
	if v.Type == TypeBlank {
		return Num(0)
	}
	return v
}

// cases is IFS and SWITCH once a value tested is a range or an array: each
// cell takes the result of the first test it passes. args are the tests
// left, each followed by its result, then the default if any; test is the
// first of them, calculated, and x what SWITCH compares. An argument is
// calculated once at most, and only when a cell still undecided needs it:
// otherwise it does not stretch the result.
func (c *Context) cases(x, test Value, args []Expr, passes func(x, test Value) (bool, *Value)) Value {
	// vs is x, then each test and its result, blank when no cell takes it.
	vs := []Value{x}
	// open is true in the cells still undecided, left while there are any.
	open, left := Boolean(true), true
	for left && len(args) >= 2 {
		if len(vs) > 1 {
			test = c.Eval(args[0])
		}
		taken := false
		left = false
		next := c.combine([]Value{open, x, test}, func(v []Value) Value {
			if v[0].Type != TypeBool || v[0].Num == 0 {
				return Boolean(false)
			}
			is, err := passes(v[1], v[2])
			undecided := !is && err == nil
			taken, left = taken || is, left || undecided
			return Boolean(undecided)
		})
		if open.Type == TypeArray {
			c.held -= len(open.Arr.Cells)
		}
		open = next
		var result Value
		if taken {
			result = c.Eval(args[1])
		}
		vs = append(vs, test, result)
		args = args[2:]
	}
	if left && len(args) == 1 {
		vs = append(vs, c.Eval(args[0]))
	}
	return c.combine(vs, func(v []Value) Value {
		i := 1
		for ; i+1 < len(v); i += 2 {
			is, err := passes(v[0], v[i])
			if err != nil {
				return *err
			}
			if is {
				return filled(v[i+1])
			}
		}
		if i < len(v) {
			return filled(v[i])
		}
		return ErrNA
	})
}

// logical is AND, OR and XOR: whether they hold for n values of which t
// are true. Text in ranges is passed over.
func logical(f func(n, t int) bool) *function {
	return &function{min: 1, max: 255, call: func(c *Context, args []Expr) Value {
		n, t := 0, 0
		var err *Value
		c.each(args, func(v Value, direct bool) bool {
			switch v.Type {
			case TypeError:
				found := v
				err = &found
				return false
			case TypeNumber, TypeBool:
				n++
				if v.Num != 0 {
					t++
				}
			case TypeText:
				if direct {
					b, e := c.boolean(v)
					if e != nil {
						err = e
						return false
					}
					n++
					if b {
						t++
					}
				}
			}
			return true
		})
		if err != nil {
			return *err
		}
		if n == 0 {
			return ErrValue
		}
		return Boolean(f(n, t))
	}}
}

func is(f func(c *Context, v Value) bool) *function {
	return fn(1, 1, func(c *Context, v []Value) Value {
		return c.mapValues(v[0], func(x Value) Value { return Boolean(f(c, x)) })
	})
}

// parity is ISEVEN and ISODD. They come from the Analysis ToolPak, and
// Excel gives them #VALUE! for a range of several cells, though they take
// an array, which +A1:A3 makes of one:
// https://techcommunity.microsoft.com/discussions/excelgeneral/possible-bug-iseven-and-isodd-give-value-error-with-dynamic-array-parameter/1371714
func parity(want int) *function {
	return byValue(1, 1, func(c *Context, v []Value) Value {
		if v[0].Type == TypeBlank {
			return Boolean(want == 0)
		}
		n, err := c.number(v[0])
		if err != nil {
			return *err
		}
		return Boolean(int64(math.Abs(math.Trunc(n)))%2 == int64(want))
	})
}
