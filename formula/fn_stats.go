package formula

import (
	"math"
	"slices"
	"sort"
)

func init() {
	add(map[string]*function{
		"AVERAGE": {min: 1, max: 255, call: func(c *Context, args []Expr) Value {
			sum, n := 0.0, 0
			if err := c.numbers(args, func(x float64) { sum, n = sum+x, n+1 }); err != nil {
				return *err
			}
			if n == 0 {
				return ErrDiv0
			}
			return Num(sum / float64(n))
		}},
		"AVERAGEA": {min: 1, max: 255, call: func(c *Context, args []Expr) Value {
			xs, err := c.numbersA(args)
			if err != nil {
				return *err
			}
			if len(xs) == 0 {
				return ErrDiv0
			}
			return Num(sumOf(xs) / float64(len(xs)))
		}},
		"COUNT": {min: 1, max: 255, call: func(c *Context, args []Expr) Value {
			n := 0
			for _, a := range args {
				given := c.Eval(a)
				if isRefs(given) {
					return ErrValue // not an error left out of the count
				}
				c.eachOf(given, func(v Value, direct bool) bool {
					if v.Type == TypeNumber {
						n++
					} else if direct && v.Type != TypeError {
						if _, err := c.number(v); err == nil && v.Type != TypeBlank {
							n++
						}
					}
					return true
				})
			}
			return Num(float64(n))
		}},
		"COUNTA": {min: 1, max: 255, call: func(c *Context, args []Expr) Value {
			n := 0
			for _, a := range args {
				if _, missing := a.(missingExpr); missing {
					n++
					continue
				}
				given := c.Eval(a)
				if isRefs(given) {
					return ErrValue // not an error counted
				}
				c.eachOf(given, func(v Value, direct bool) bool {
					if v.Type != TypeBlank || direct {
						n++
					}
					return true
				})
			}
			return Num(float64(n))
		}},
		"COUNTBLANK": byValue(1, 1, func(c *Context, v []Value) Value {
			if v[0].Type != TypeRange || len(v[0].Refs) != 1 {
				return ErrValue
			}
			a := v[0].Refs[0]
			total := (a.R2 - a.R1 + 1) * (a.C2 - a.C1 + 1)
			c.readCells(a, c.reread(), func(_, _ int, x Value) bool {
				if !(x.Type == TypeText && x.Str == "") {
					total--
				}
				return true
			})
			return Num(float64(total))
		}),
		"COUNTIF":    ifs(2, 2, noSum, countOf),
		"COUNTIFS":   ifs(2, 254, noSum, countOf),
		"AVERAGEIF":  ifs(2, 3, sumLast, averageOf),
		"AVERAGEIFS": ifs(3, 255, sumFirst, averageOf),
		"MAXIFS":     ifs(3, 255, sumFirst, extremeOf(math.Max)),
		"MINIFS":     ifs(3, 255, sumFirst, extremeOf(math.Min)),
		"MAX":        extreme(math.Max, false),
		"MIN":        extreme(math.Min, false),
		"MAXA":       extreme(math.Max, true),
		"MINA":       extreme(math.Min, true),
		"MEDIAN": {min: 1, max: 255, call: func(c *Context, args []Expr) Value {
			xs, err := c.numberList(args)
			if err != nil {
				return *err
			}
			if len(xs) == 0 {
				return ErrNum
			}
			sort.Float64s(xs)
			return Num(percentile(xs, 0.5))
		}},
		"MODE":      mode(),
		"MODE.SNGL": mode(),
		"LARGE":     nth(true),
		"SMALL":     nth(false),
		"RANK":      rank(false),
		"RANK.EQ":   rank(false),
		"RANK.AVG":  rank(true),
		"STDEV":     spread(true, true, false),
		"STDEV.S":   spread(true, true, false),
		"STDEVA":    spread(true, true, true),
		"STDEVP":    spread(false, true, false),
		"STDEV.P":   spread(false, true, false),
		"STDEVPA":   spread(false, true, true),
		"VAR":       spread(true, false, false),
		"VAR.S":     spread(true, false, false),
		"VARA":      spread(true, false, true),
		"VARP":      spread(false, false, false),
		"VAR.P":     spread(false, false, false),
		"VARPA":     spread(false, false, true),
		"PERCENTILE": quantile(func(xs []float64, k float64) Value {
			if k < 0 || k > 1 {
				return ErrNum
			}
			return Num(percentile(xs, k))
		}),
		"PERCENTILE.INC": quantile(func(xs []float64, k float64) Value {
			if k < 0 || k > 1 {
				return ErrNum
			}
			return Num(percentile(xs, k))
		}),
		"PERCENTILE.EXC": quantile(percentileExc),
		"QUARTILE": quantile(func(xs []float64, q float64) Value {
			q = math.Trunc(q)
			if q < 0 || q > 4 {
				return ErrNum
			}
			return Num(percentile(xs, q/4))
		}),
		"QUARTILE.INC": quantile(func(xs []float64, q float64) Value {
			q = math.Trunc(q)
			if q < 0 || q > 4 {
				return ErrNum
			}
			return Num(percentile(xs, q/4))
		}),
		"QUARTILE.EXC": quantile(func(xs []float64, q float64) Value {
			q = math.Trunc(q)
			if q <= 0 || q >= 4 {
				return ErrNum
			}
			return percentileExc(xs, q/4)
		}),
		"AVEDEV": {min: 1, max: 255, call: func(c *Context, args []Expr) Value {
			xs, err := c.numberList(args)
			if err != nil {
				return *err
			}
			if len(xs) == 0 {
				return ErrNum
			}
			m := sumOf(xs) / float64(len(xs))
			d := 0.0
			for _, x := range xs {
				d += math.Abs(x - m)
			}
			return Num(d / float64(len(xs)))
		}},
		"DEVSQ": {min: 1, max: 255, call: func(c *Context, args []Expr) Value {
			xs, err := c.numberList(args)
			if err != nil {
				return *err
			}
			if len(xs) == 0 {
				return ErrNum
			}
			m := sumOf(xs) / float64(len(xs))
			d := 0.0
			for _, x := range xs {
				d += (x - m) * (x - m)
			}
			return Num(d)
		}},
		"GEOMEAN": {min: 1, max: 255, call: func(c *Context, args []Expr) Value {
			xs, err := c.numberList(args)
			if err != nil {
				return *err
			}
			if len(xs) == 0 {
				return ErrNum
			}
			l := 0.0
			for _, x := range xs {
				if x <= 0 {
					return ErrNum
				}
				l += math.Log(x)
			}
			return Num(math.Exp(l / float64(len(xs))))
		}},
		"HARMEAN": {min: 1, max: 255, call: func(c *Context, args []Expr) Value {
			xs, err := c.numberList(args)
			if err != nil {
				return *err
			}
			if len(xs) == 0 {
				return ErrNum
			}
			s := 0.0
			for _, x := range xs {
				if x <= 0 {
					return ErrNum
				}
				s += 1 / x
			}
			return Num(float64(len(xs)) / s)
		}},
		"CORREL":          pairs(correl),
		"PEARSON":         pairs(correl),
		"SLOPE":           pairs(func(ys, xs []float64) Value { return regression(ys, xs, true) }),
		"INTERCEPT":       pairs(func(ys, xs []float64) Value { return regression(ys, xs, false) }),
		"FORECAST":        forecast(),
		"FORECAST.LINEAR": forecast(),
		"COVARIANCE.P":    pairs(func(ys, xs []float64) Value { return covariance(ys, xs, false) }),
		"COVAR":           pairs(func(ys, xs []float64) Value { return covariance(ys, xs, false) }),
		"COVARIANCE.S":    pairs(func(ys, xs []float64) Value { return covariance(ys, xs, true) }),
		"STANDARDIZE": byValue(3, 3, func(c *Context, v []Value) Value {
			var n [3]float64
			for i := range n {
				x, err := c.number(v[i])
				if err != nil {
					return *err
				}
				n[i] = x
			}
			if n[2] <= 0 {
				return ErrNum
			}
			return Num((n[0] - n[1]) / n[2])
		}),
	})
}

func sumOf(xs []float64) float64 {
	s := 0.0
	for _, x := range xs {
		s += x
	}
	return s
}

// numbersA is the values of the arguments as AVERAGEA takes them: text in
// ranges counts as 0, booleans as 1 or 0.
func (c *Context) numbersA(args []Expr) ([]float64, *Value) {
	var out []float64
	var err *Value
	c.each(args, func(v Value, direct bool) bool {
		switch v.Type {
		case TypeError:
			found := v
			err = &found
			return false
		case TypeNumber, TypeBool:
			out = append(out, v.Num)
		case TypeText:
			if direct {
				n, e := c.number(v)
				if e != nil {
					err = e
					return false
				}
				out = append(out, n)
			} else {
				out = append(out, 0)
			}
		}
		return true
	})
	return out, err
}

func extreme(f func(a, b float64) float64, a bool) *function {
	return &function{min: 1, max: 255, call: func(c *Context, args []Expr) Value {
		var xs []float64
		var err *Value
		if a {
			xs, err = c.numbersA(args)
		} else {
			xs, err = c.numberList(args)
		}
		if err != nil {
			return *err
		}
		if len(xs) == 0 {
			return Num(0)
		}
		m := xs[0]
		for _, x := range xs[1:] {
			m = f(m, x)
		}
		return Num(m)
	}}
}

func mode() *function {
	return &function{min: 1, max: 255, call: func(c *Context, args []Expr) Value {
		// Unlike the others, MODE takes nothing but a number for a
		// value given alone, be it written or in a single cell.
		var xs []float64
		for _, a := range args {
			if _, ok := a.(missingExpr); ok {
				xs = append(xs, 0)
				continue
			}
			v := c.Eval(a)
			if v.Type == TypeRange && singleCell(v) {
				v = c.deref(v) // blank cells are not walked through
			}
			lone := v.Type != TypeArray && v.Type != TypeRange
			var bad *Value
			c.eachOf(v, func(x Value, _ bool) bool {
				switch {
				case x.Type == TypeNumber:
					xs = append(xs, x.Num)
				case x.Type == TypeError:
					bad = &x
				case lone:
					bad = &ErrValue
				}
				return bad == nil
			})
			if bad != nil {
				return *bad
			}
		}
		counts := map[float64]int{}
		most := 0
		for _, x := range xs {
			counts[x]++
			most = max(most, counts[x])
		}
		if most < 2 {
			return ErrNA
		}
		// Of the values found most often, the first of the data.
		return Num(xs[slices.IndexFunc(xs, func(x float64) bool { return counts[x] == most })])
	}}
}

func nth(largest bool) *function {
	return &function{min: 2, max: 2, prepare: func(c *Context, v []Value) func(v []Value) Value {
		var xs []float64
		var bad *Value
		if x := v[0]; x.Type == TypeBool || x.Type == TypeText {
			// A value given alone is read as a number; in a cell it is not.
			n, err := c.number(x)
			xs, bad = []float64{n}, err
		} else {
			xs, bad = c.numbersIn(x)
		}
		sort.Float64s(xs)
		return func(v []Value) Value {
			if bad != nil {
				return *bad
			}
			k, err := c.number(v[1])
			if err != nil {
				return *err
			}
			i := int(math.Ceil(k))
			if i < 1 || i > len(xs) {
				return ErrNum
			}
			if largest {
				return Num(xs[len(xs)-i])
			}
			return Num(xs[i-1])
		}
	}}
}

func rank(average bool) *function {
	return &function{min: 2, max: 3, prepare: func(c *Context, v []Value) func(v []Value) Value {
		var xs []float64
		var bad *Value
		if v[1].Type == TypeRange {
			xs, bad = c.numbersIn(v[1])
			sort.Float64s(xs)
		}
		return func(v []Value) Value {
			x, err := c.number(v[0])
			if err != nil {
				return *err
			}
			if v[1].Type != TypeRange {
				return ErrValue
			}
			ascending := false
			if len(v) > 2 {
				o, err := c.number(v[2])
				if err != nil {
					return *err
				}
				ascending = o != 0
			}
			if bad != nil {
				return *bad
			}
			first := sort.SearchFloat64s(xs, x)
			same := sort.Search(len(xs)-first, func(i int) bool { return xs[first+i] > x })
			if same == 0 {
				return ErrNA
			}
			before := len(xs) - first - same
			if ascending {
				before = first
			}
			if average {
				return Num(float64(before) + float64(same+1)/2)
			}
			return Num(float64(before + 1))
		}
	}}
}

// spread is the variance or the standard deviation, of a sample or of the
// whole population.
func spread(sample, root, a bool) *function {
	return &function{min: 1, max: 255, call: func(c *Context, args []Expr) Value {
		var xs []float64
		var err *Value
		if a {
			xs, err = c.numbersA(args)
		} else {
			xs, err = c.numberList(args)
		}
		if err != nil {
			return *err
		}
		n := float64(len(xs))
		if sample && n < 2 || n < 1 {
			return ErrDiv0
		}
		m := sumOf(xs) / n
		d := 0.0
		for _, x := range xs {
			d += (x - m) * (x - m)
		}
		if sample {
			d /= n - 1
		} else {
			d /= n
		}
		if root {
			return Num(math.Sqrt(d))
		}
		return Num(d)
	}}
}

// quantile is a function of the sorted numbers of its first argument, for
// each value of the second.
func quantile(f func(sorted []float64, k float64) Value) *function {
	return &function{min: 2, max: 2, prepare: func(c *Context, v []Value) func(v []Value) Value {
		xs, bad := c.numbersIn(v[0])
		sort.Float64s(xs)
		return func(v []Value) Value {
			if bad != nil {
				return *bad
			}
			if len(xs) == 0 {
				return ErrNum
			}
			k, err := c.number(v[1])
			if err != nil {
				return *err
			}
			return f(xs, k)
		}
	}}
}

// percentile interpolates between the sorted values, as PERCENTILE.INC.
func percentile(s []float64, k float64) float64 {
	pos := k * float64(len(s)-1)
	i := int(math.Floor(pos))
	if i+1 >= len(s) {
		return s[len(s)-1]
	}
	return s[i] + (pos-float64(i))*(s[i+1]-s[i])
}

func percentileExc(s []float64, k float64) Value {
	pos := k*float64(len(s)+1) - 1
	if pos < 0 || pos > float64(len(s)-1) {
		return ErrNum
	}
	i := int(math.Floor(pos))
	if i+1 >= len(s) {
		return Num(s[i])
	}
	return Num(s[i] + (pos-float64(i))*(s[i+1]-s[i]))
}

// pairs is a function of two ranges of numbers, taken where both hold one.
func pairs(f func(ys, xs []float64) Value) *function {
	return fn(2, 2, func(c *Context, v []Value) Value {
		a, b := c.pair(v[0], v[1])
		if len(a.Cells) != len(b.Cells) {
			return ErrNA
		}
		var ys, xs []float64
		for i := range a.Cells {
			y, x := a.Cells[i], b.Cells[i]
			if y.Type == TypeError {
				return y
			}
			if x.Type == TypeError {
				return x
			}
			if y.Type == TypeNumber && x.Type == TypeNumber {
				ys, xs = append(ys, y.Num), append(xs, x.Num)
			}
		}
		return f(ys, xs)
	})
}

func means(ys, xs []float64) (float64, float64) {
	return sumOf(ys) / float64(len(ys)), sumOf(xs) / float64(len(xs))
}

func correl(ys, xs []float64) Value {
	if len(xs) < 2 {
		return ErrDiv0
	}
	my, mx := means(ys, xs)
	var sxy, sxx, syy float64
	for i := range xs {
		sxy += (xs[i] - mx) * (ys[i] - my)
		sxx += (xs[i] - mx) * (xs[i] - mx)
		syy += (ys[i] - my) * (ys[i] - my)
	}
	if sxx == 0 || syy == 0 {
		return ErrDiv0
	}
	return Num(sxy / math.Sqrt(sxx*syy))
}

func regression(ys, xs []float64, slope bool) Value {
	if len(xs) < 1 {
		return ErrDiv0
	}
	my, mx := means(ys, xs)
	var sxy, sxx float64
	for i := range xs {
		sxy += (xs[i] - mx) * (ys[i] - my)
		sxx += (xs[i] - mx) * (xs[i] - mx)
	}
	if sxx == 0 {
		return ErrDiv0
	}
	b := sxy / sxx
	if slope {
		return Num(b)
	}
	return Num(my - b*mx)
}

func covariance(ys, xs []float64, sample bool) Value {
	n := float64(len(xs))
	if n == 0 || sample && n < 2 {
		return ErrDiv0
	}
	my, mx := means(ys, xs)
	s := 0.0
	for i := range xs {
		s += (xs[i] - mx) * (ys[i] - my)
	}
	if sample {
		return Num(s / (n - 1))
	}
	return Num(s / n)
}

func forecast() *function {
	slope := pairs(func(ys, xs []float64) Value { return regression(ys, xs, true) })
	intercept := pairs(func(ys, xs []float64) Value { return regression(ys, xs, false) })
	return &function{min: 3, max: 3, prepare: func(c *Context, v []Value) func(v []Value) Value {
		args := []Expr{valueExpr{v[1]}, valueExpr{v[2]}}
		b := slope.call(c, args)
		a := intercept.call(c, args)
		return func(v []Value) Value {
			x, err := c.number(v[0])
			if err != nil {
				return *err
			}
			if b.Type == TypeError {
				return b
			}
			if a.Type == TypeError {
				return a
			}
			return Num(a.Num + b.Num*x)
		}
	}}
}

// valueExpr is a value already calculated, passed on to a function.
type valueExpr struct{ v Value }

func (valueExpr) expr() {}
