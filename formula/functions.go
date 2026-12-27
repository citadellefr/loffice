package formula

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// function is a function formulas may call.
type function struct {
	min, max int // arguments; max -1 for as many as Excel takes
	call     func(c *Context, args []Expr) Value
	// prepare, set instead of call, is given all the arguments, then what it
	// returns is called for each value of those taken value by value: see
	// byValue.
	prepare func(c *Context, v []Value) func(v []Value) Value
	// volatile functions give another value each time: the engine
	// calculates them, and what depends on them, after every change.
	volatile bool
	// structural functions give another value only when the sheets of the
	// book change: the engine calculates them then, see Structural.
	structural bool
}

var functions = map[string]*function{}

func add(fs map[string]*function) {
	for name, f := range fs {
		if f.prepare != nil {
			f.call = func(c *Context, args []Expr) Value {
				v := c.evalAll(args)
				if readsRefs[name] && slices.ContainsFunc(v, isRefs) {
					return c.spreadRefs(name, v, f)
				}
				return c.spread(name, v, f.prepare(c, v))
			}
		}
		functions[name] = f
	}
}

// Volatile tells whether a function gives another value each time.
func Volatile(name string) bool {
	f := functions[FunctionName(name)]
	return f != nil && f.volatile
}

// Known tells whether the engine calculates a function.
func Known(name string) bool {
	return functions[FunctionName(name)] != nil
}

// fn is a function of fixed arguments, each calculated first. Those which
// are not single values are told in classes.
func fn(min, max int, f func(c *Context, v []Value) Value) *function {
	return &function{min: min, max: max, call: func(c *Context, args []Expr) Value {
		return f(c, c.evalAll(args))
	}}
}

func (c *Context) evalAll(args []Expr) []Value {
	v := make([]Value, len(args))
	for i, a := range args {
		v[i] = c.Eval(a)
	}
	return v
}

// byValue is a function giving one result for each value of the arguments
// it takes as single values: those of class v, V or t in classes, which is
// all there is to declare. f is given single values there, and the other
// arguments as they are, ranges and arrays whole.
//
// A function with much to do once for all its results, such as reading its
// ranges, sets prepare itself, as ifs does.
func byValue(min, max int, f func(c *Context, v []Value) Value) *function {
	return &function{min: min, max: max, prepare: func(c *Context, _ []Value) func(v []Value) Value {
		return func(v []Value) Value { return f(c, v) }
	}}
}

// spread applies f to the arguments v of a function, for each value of those
// it takes as single values, combined as zip does. Without an array among
// them, f is called once and its result given as it is.
func (c *Context) spread(name string, v []Value, f func(v []Value) Value) Value {
	var at []int
	var vs []Value
	alone := true
	for i, x := range v {
		cl := class(name, i, len(v))
		if name == "AGGREGATE" && i == 3 && c.ranked(v) && !(isAlone(v[0]) && isAlone(v[1])) {
			cl = 'v' // else LARGE takes all of them, and sorts once
		}
		if isRefs(x) && strings.IndexByte("vVt", cl) >= 0 {
			return ErrValue // f could take the error as a value: COUNTIF counts errors
		}
		switch cl {
		case 't':
			if x.Type == TypeRange && !singleCell(x) {
				return ErrValue
			}
		case 'v', 'V':
		default:
			continue
		}
		at, vs, alone = append(at, i), append(vs, x), alone && isAlone(x)
	}
	given := slices.Clone(v)
	call := func(vs []Value) Value {
		for k, i := range at {
			given[i] = vs[k]
		}
		return f(given)
	}
	if !alone {
		return c.combinePast(vs, func(vs []Value, past bool) Value {
			if past {
				return ErrNA // f could take it as a value: COUNTIF counts errors
			}
			return c.write(c.scalar(call(vs)))
		})
	}
	for k, x := range vs {
		if vs[k] = c.deref(x); x.Type == TypeLambda {
			vs[k] = ErrCalc
		}
	}
	return call(vs)
}

// withOptions makes a function which combines its own arrays give one result
// for each value of the arguments at, its options, when one is an array.
func withOptions(name string, f *function, at ...int) *function {
	call := f.call
	f.call = func(c *Context, args []Expr) Value {
		args = slices.Clone(args)
		var many bool
		for _, i := range at {
			if i < len(args) {
				v := c.Eval(args[i])
				args[i], many = valueExpr{v}, many || several(v) || isRefs(v)
			}
		}
		if !many {
			return call(c, args)
		}
		v := c.evalAll(args)
		if v[1].Type == TypeRange && !slices.Contains(at, 1) {
			// The keys of a lookup, read once for all the options.
			v[1] = Value{Type: TypeArray, Arr: c.array(v[1])}
		}
		return c.spread(name, v, func(v []Value) Value {
			given := make([]Expr, len(v))
			for i, x := range v {
				given[i] = valueExpr{x}
				if _, missing := args[i].(missingExpr); missing {
					given[i] = args[i] // the default of XLOOKUP is #N/A, not a blank
				}
			}
			return call(c, given)
		})
	}
	return f
}

// readsRefs are the functions of byValue which give one result for each
// reference of a TypeRefs, given where they take a range.
var readsRefs = map[string]bool{
	"SUBTOTAL": true, "AGGREGATE": true, "COUNTBLANK": true, "N": true, "T": true,
	"COUNTIF": true, "COUNTIFS": true, "SUMIF": true, "SUMIFS": true,
	"AVERAGEIF": true, "AVERAGEIFS": true, "MINIFS": true, "MAXIFS": true,
}

func isRefs(v Value) bool { return v.Type == TypeRefs }

// spreadRefs is spread for a function of readsRefs given some TypeRefs: it is
// called for each of their references, combined with its single values.
func (c *Context) spreadRefs(name string, v []Value, f *function) Value {
	var at []int
	var vs []Value
	for i, x := range v {
		cl := class(name, i, len(v))
		if name == "AGGREGATE" && i == 3 && c.ranked(v) {
			cl = 'v'
		}
		switch {
		case isRefs(x) && cl == 'v':
			return ErrValue
		case isRefs(x):
			x.Type = TypeArray // of references, given as such to the function below
		case cl == 'v' && !isAlone(x):
		default:
			continue
		}
		at, vs = append(at, i), append(vs, x)
	}
	held := c.held
	return c.combinePast(vs, func(vs []Value, past bool) Value {
		if past {
			return ErrNA
		}
		given := slices.Clone(v)
		for k, i := range at {
			if given[i] = vs[k]; isRefs(v[i]) && vs[k].Type == TypeError {
				return vs[k] // OFFSET past the sheet
			}
		}
		// What a reference takes to read is free for the next one.
		held = max(held, c.held)
		x := c.write(c.scalar(c.spread(name, given, f.prepare(c, given))))
		c.held = held
		return x
	})
}

// structural marks a function to calculate again when the sheets change.
func structural(f *function) *function {
	f.structural = true
	return f
}

// math1 is a function of one number, applied to each value of an array.
func math1(f func(n float64) Value) *function {
	return fn(1, 1, func(c *Context, v []Value) Value {
		return c.mapValues(v[0], func(x Value) Value {
			n, err := c.number(x)
			if err != nil {
				return *err
			}
			return f(n)
		})
	})
}

// math2 is a function of two numbers, applied element by element.
func math2(min int, def float64, f func(a, b float64) Value) *function {
	return fn(min, 2, func(c *Context, v []Value) Value {
		b := Num(def)
		if len(v) > 1 && v[1].Type != TypeBlank {
			b = v[1]
		}
		return c.zip(v[0], b, func(x, y Value) Value {
			m, err := c.number(x)
			if err != nil {
				return *err
			}
			n, err := c.number(y)
			if err != nil {
				return *err
			}
			return f(m, n)
		})
	})
}

// each calls f with every value the arguments hold, telling whether it
// was given directly rather than by a range or an array. The blank cells
// of ranges are skipped, the blank arguments kept.
func (c *Context) each(args []Expr, f func(v Value, direct bool) bool) {
	for _, a := range args {
		if !c.eachOf(c.Eval(a), f) {
			return
		}
	}
}

func (c *Context) eachOf(v Value, f func(v Value, direct bool) bool) bool {
	switch v.Type {
	case TypeRange:
		counted := c.reread()
		for _, a := range v.Refs {
			if !c.readCells(a, counted, func(_, _ int, x Value) bool { return f(x, false) }) {
				return false
			}
		}
		return true
	case TypeArray:
		t := v.Arr
		if c.over || c.reread() && !c.spend(float64(t.Rows*t.Cols/cellsPerRead)) {
			return false
		}
		for i := range t.Rows {
			for j := range t.Cols {
				if !f(t.At(i, j), false) {
					return false
				}
			}
		}
		return true
	}
	return f(c.deref(v), true)
}

// numbers calls f with the numbers the arguments hold, as SUM takes them:
// the numbers of ranges and arrays, and the values given directly that
// read as numbers. The first error stops it, and is returned.
func (c *Context) numbers(args []Expr, f func(n float64)) *Value {
	var err *Value
	c.each(args, c.taking(f, &err))
	return err
}

// taking is what numbers does with each value: f is called with the
// number it gives, and err set to the error which stops it.
func (c *Context) taking(f func(n float64), err **Value) func(v Value, direct bool) bool {
	return func(v Value, direct bool) bool {
		switch {
		case v.Type == TypeError:
			found := v
			*err = &found
			return false
		case v.Type == TypeNumber:
			f(v.Num)
		case direct:
			n, e := c.number(v)
			if e != nil {
				*err = e
				return false
			}
			f(n)
		}
		return true
	}
}

// numberList is the numbers the arguments hold, as numbers takes them.
func (c *Context) numberList(args []Expr) ([]float64, *Value) {
	var out []float64
	err := c.numbers(args, func(n float64) { out = append(out, n) })
	return out, err
}

// criterion is a condition of COUNTIF and its kin: "<5", "apple*",
// "<>", a number.
type criterion struct {
	op   string
	num  float64
	isN  bool
	text string
	re   *regexp.Regexp
	err  string
	bool int // -1 when the criterion is not a boolean
}

func (c *Context) criterion(v Value) criterion {
	v = c.scalar(v)
	cr := criterion{op: "=", bool: -1}
	switch v.Type {
	case TypeNumber:
		cr.num, cr.isN = v.Num, true
		return cr
	case TypeBool:
		cr.bool = int(v.Num)
		return cr
	case TypeError:
		cr.err = v.Str
		return cr
	case TypeBlank:
		cr.num, cr.isN = 0, true
		return cr
	}
	s := v.Str
	for _, op := range []string{"<=", ">=", "<>", "<", ">", "="} {
		if strings.HasPrefix(s, op) {
			cr.op, s = op, s[len(op):]
			break
		}
	}
	if n, ok := c.parseNumber(s); ok && s != "" {
		cr.num, cr.isN = n, true
		return cr
	}
	switch {
	case strings.EqualFold(s, "TRUE") || strings.EqualFold(s, c.Locale.True):
		cr.bool = 1
		return cr
	case strings.EqualFold(s, "FALSE") || strings.EqualFold(s, c.Locale.False):
		cr.bool = 0
		return cr
	case strings.HasPrefix(s, "#") && IsError(strings.ToUpper(s)):
		cr.err = strings.ToUpper(s)
		return cr
	}
	cr.text = s
	if (cr.op == "=" || cr.op == "<>") && strings.ContainsAny(s, "*?") {
		cr.re = wildcard(s)
	}
	return cr
}

// wildcard is the pattern of text with the wildcards of Excel: * any
// characters, ? one, ~ escaping them.
func wildcard(s string) *regexp.Regexp {
	return regexp.MustCompile("(?is)^" + wildcardPattern(s) + "$")
}

func wildcardPattern(s string) string {
	s = strings.ToValidUTF8(s, "\uFFFD")
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '~':
			if i+1 < len(s) {
				_, n := utf8.DecodeRuneInString(s[i+1:])
				b.WriteString(regexp.QuoteMeta(s[i+1 : i+1+n]))
				i += n
			} else {
				b.WriteString("~")
			}
		case '*':
			b.WriteString(".*")
		case '?':
			b.WriteString(".")
		default:
			j := i
			for j < len(s) && s[j] != '~' && s[j] != '*' && s[j] != '?' {
				j++
			}
			b.WriteString(regexp.QuoteMeta(s[i:j]))
			i = j - 1
		}
	}
	return b.String()
}

// match tells whether a value meets the criterion.
func (cr *criterion) match(v *Value) bool {
	switch {
	case cr.err != "":
		is := v.Type == TypeError && v.Str == cr.err
		return is == (cr.op == "=")
	case cr.bool >= 0:
		if v.Type != TypeBool {
			return cr.op == "<>"
		}
		return cmpOp(cr.op, int(v.Num)-cr.bool)
	case cr.isN:
		if v.Type != TypeNumber {
			return cr.op == "<>"
		}
		return cmpOp(cr.op, compareFloat(v.Num, cr.num))
	}
	if cr.text == "" && (cr.op == "=" || cr.op == "<>") {
		empty := v.Type == TypeBlank || v.Type == TypeText && v.Str == ""
		return empty == (cr.op == "=")
	}
	if cr.re != nil {
		ok := v.Type == TypeText && cr.re.MatchString(v.Str)
		return ok == (cr.op == "=")
	}
	if v.Type != TypeText {
		return cr.op == "<>"
	}
	return cmpOp(cr.op, strings.Compare(foldCase(v.Str), foldCase(cr.text)))
}

func compareFloat(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func cmpOp(op string, r int) bool {
	switch op {
	case "=":
		return r == 0
	case "<>":
		return r != 0
	case "<":
		return r < 0
	case ">":
		return r > 0
	case "<=":
		return r <= 0
	}
	return r >= 0
}
