package main

type unary func(int64) int64
type props struct {
	value    int64
	callback unary
}

func add(x int64) int64    { return x + 3 }
func double(x int64) int64 { return x * 2 }
func choose(x int64) unary {
	if x&1 == 0 {
		return nil
	}
	return double
}
func apply(f unary, x int64) int64 {
	if f == nil {
		return x
	}
	return f(x)
}
func makeProps(x int64) props { return props{x, choose(x)} }
func identity(f unary) unary  { return f }
func ignore(x int64) {
	if x == 0 {
		return
	}
}
func Evaluate(x int64, mode uint32) int64 {
	switch mode {
	case 0:
		return apply(nil, x)
	case 1:
		return apply(double, x)
	case 2:
		return apply(choose(x), x)
	case 3:
		var f unary
		f = add
		return apply(f, x)
	case 4:
		var f unary = double
		saved := f
		f = nil
		return apply(saved, x) ^ apply(f, x)
	case 5:
		f := choose(x)
		if nil == f {
			return x + 1
		}
		return f(x)
	case 6:
		f := choose(x)
		if nil != f {
			return f(x)
		}
		return x - 1
	case 7:
		p := makeProps(x)
		return apply(p.callback, p.value)
	case 8:
		p := makeProps(x)
		saved := p
		p.callback = nil
		return apply(saved.callback, x) ^ apply(p.callback, x)
	case 9:
		fs := [2]unary{nil, double}
		saved := fs
		fs[1] = nil
		return apply(saved[1], x) ^ apply(fs[1], x)
	case 10:
		fs := [2]unary{nil, add}
		total := x
		for _, f := range fs {
			if f != nil {
				total = f(total)
			}
		}
		return total
	case 11:
		var f unary
		total := x
		for n := int64(0); n < 4; n++ {
			total = apply(f, total)
			f = choose(n)
		}
		return total
	case 12:
		return apply(identity(choose(x)), x)
	case 13:
		p := struct{ selectFn func(int64) unary }{choose}
		return apply(p.selectFn(x), x)
	case 14:
		var f func(bool) bool
		if x&1 != 0 {
			f = func(v bool) bool { return !v }
		}
		if f != nil && f(x == 0) {
			return x
		}
		return 7
	case 15:
		var f func(int64)
		if x&1 != 0 {
			f = ignore
		}
		if f != nil {
			f(x)
		}
		f = nil
		if f == nil {
			return x
		}
		return 0
	case 16:
		f := choose(x)
		if f == nil || f(x) == 0 {
			return 7
		}
		return 3
	case 17:
		p := struct{ rows [2]props }{[2]props{makeProps(x), makeProps(x + 1)}}
		p.rows[0].callback = nil
		return apply(p.rows[0].callback, x) ^ apply(p.rows[1].callback, x)
	case 18:
		var f unary
		if f != nil {
			return f(x)
		}
		return x
	default:
		var f unary
		if x&1 == 0 {
			f = add
		} else {
			f = double
		}
		return f(x)
	}
}
func result() int64   { return apply(double, 21) }
func zero() int64     { return 0 }
func negative() int64 { return -1 }
func Fail(mode uint32) int64 {
	if mode == 0 {
		var f unary = double
		if f == nil {
			return 0
		}
		return f(1 / zero())
	}
	if mode == 1 {
		var f unary = double
		if f == nil {
			return 0
		}
		return f(1 << negative())
	}
	if mode == 2 {
		fs := [1]unary{nil}
		return apply(fs[negative()], 1)
	}
	p := struct{ fs [1]unary }{[1]unary{double}}
	p.fs[negative()] = nil
	return 0
}
