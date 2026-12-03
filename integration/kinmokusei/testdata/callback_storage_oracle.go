package main

type unary func(int64) int64
type props struct {
	value    int64
	callback unary
}
type group struct{ rows [2]props }

func add(x int64) int64    { return x + 3 }
func double(x int64) int64 { return x * 2 }
func choose(x int64) unary {
	if x&1 == 0 {
		return add
	}
	return double
}
func makeProps(x int64) props      { return props{x, choose(x)} }
func makeArray() [2]unary          { return [2]unary{add, double} }
func changed(p props) props        { p.callback = double; p.value++; return p }
func render(p props) int64         { return p.callback(p.value) }
func apply(p props, x int64) int64 { return p.callback(x) }
func ignore(x int64) {
	if x == 0 {
		return
	}
}
func Evaluate(x int64, mode uint32) int64 {
	switch mode {
	case 0:
		p := props{x, add}
		return p.callback(p.value)
	case 1:
		p := props{x, func(v int64) int64 { return v ^ 7 }}
		return render(p)
	case 2:
		p := makeProps(x)
		saved := p
		p.callback = double
		return render(p) ^ render(saved)
	case 3:
		return makeProps(x).callback(x)
	case 4:
		p := makeProps(x)
		f := p.callback
		return f(x)
	case 5:
		return changed(makeProps(x)).callback(x)
	case 6:
		fs := [2]unary{add, double}
		return fs[x&1](x)
	case 7:
		fs := makeArray()
		saved := fs
		fs[0] = double
		return fs[0](x) ^ saved[0](x)
	case 8:
		return makeArray()[x&1](x)
	case 9:
		g := group{[2]props{makeProps(x), makeProps(x + 1)}}
		saved := g
		g.rows[0].callback = double
		return render(g.rows[0]) ^ render(saved.rows[0])
	case 10:
		a := [2][2]unary{{add, double}, {double, add}}
		a[1][0] = choose(x)
		return a[1][0](x)
	case 11:
		a := [2]unary{add, double}
		total := x
		for _, f := range a {
			total = f(total)
		}
		return total
	case 12:
		a := [2]unary{add, double}
		total := x
		for _, f := range a {
			a[1] = add
			total = f(total)
		}
		return total
	case 13:
		rows := [2]props{makeProps(x), makeProps(x + 1)}
		var total int64
		for _, p := range rows {
			p.callback = double
			total += render(p)
		}
		return total ^ render(rows[0])
	case 14:
		p := makeProps(x)
		for n := int64(0); n < 3; n++ {
			p.value = p.callback(p.value)
			p.callback = choose(n)
		}
		return p.value
	case 15:
		p := struct{ callback func(int64) }{ignore}
		p.callback(x)
		return x
	case 16:
		p := struct{ choose func(int64) unary }{choose}
		return p.choose(x)(x)
	case 17:
		components := [2]func(props) int64{render, render}
		return components[x&1](makeProps(x))
	case 18:
		p := struct{ array func() [2]unary }{makeArray}
		return p.array()[x&1](x)
	case 19:
		fs := [0]unary{}
		saved := fs
		return int64(len(saved)) + x
	case 20:
		p := struct{ outer struct{ callback unary } }{struct{ callback unary }{double}}
		return p.outer.callback(x)
	case 21:
		p := makeProps(x)
		f := p.callback
		p.callback = double
		return apply(p, x) ^ f(x)
	case 22:
		p := struct{ callback func(bool) bool }{func(v bool) bool { return !v }}
		if p.callback(x == 0) {
			return x
		}
		return 7
	default:
		p := struct{ callback func(uint64) uint64 }{func(v uint64) uint64 { return v*3 + 1 }}
		return int64(p.callback(uint64(x)))
	}
}
func result() int64   { return render(props{21, double}) }
func negative() int64 { return -1 }
func zero() int64     { return 0 }
func Fail(mode uint32) int64 {
	if mode == 0 {
		return makeArray()[negative()](1)
	}
	if mode == 1 {
		p := struct{ callback unary }{func(v int64) int64 { return 1 / v }}
		return p.callback(zero())
	}
	if mode == 2 {
		p := struct{ callback unary }{func(v int64) int64 { return 1 << v }}
		return p.callback(negative())
	}
	p := struct{ callbacks [2]unary }{[2]unary{add, double}}
	p.callbacks[negative()] = double
	return 0
}
