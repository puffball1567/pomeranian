package main

type unary func(int64) int64
type props struct{ value, offset int64 }

func add(x int64) int64    { return x + 3 }
func double(x int64) int64 { return x * 2 }
func choose(x int64) unary {
	if x&1 == 0 {
		return add
	}
	return double
}
func apply(f unary, x int64) int64 { return f(x) }
func twice(f unary, x int64) int64 { return f(f(x)) }
func identity(f unary) unary       { return f }
func ignore(x int64) {
	if x == 0 {
		return
	}
}
func consumer(f func(int64), x int64) { f(x) }
func pair(p props) props              { p.value += p.offset; return p }
func array(x [2]int64) [2]int64       { return [2]int64{x[1], x[0]} }
func recurse(f unary, x, n int64) int64 {
	if n == 0 {
		return x
	}
	return recurse(f, f(x), n-1)
}
func Evaluate(x int64, mode uint32) int64 {
	switch mode {
	case 0:
		return apply(add, x)
	case 1:
		return twice(double, x)
	case 2:
		return choose(x)(x)
	case 3:
		f := choose(x)
		return f(x)
	case 4:
		var f unary = add
		saved := f
		f = double
		return f(x) ^ saved(x)
	case 5:
		f := func(v int64) int64 { return v ^ 7 }
		return apply(f, x)
	case 6:
		return identity(choose(x))(x)
	case 7:
		higher := apply
		return higher(add, x)
	case 8:
		return (func(v int64) int64 { return v - 3 })(x)
	case 9:
		f := func(v int64) int64 { return v + 5 }
		f = double
		return f(x)
	case 10:
		return apply(func(v int64) int64 { return v ^ 13 }, x)
	case 11:
		f := add
		total := x
		for n := int64(0); n < 4; n++ {
			total = f(total)
			f = choose(n)
		}
		return total
	case 12:
		f := pair
		p := props{x, 2}
		return f(p).value ^ p.value
	case 13:
		f := array
		return f([2]int64{x, x + 1})[0]
	case 14:
		f := ignore
		f(x)
		consumer(f, x)
		return x
	case 15:
		return recurse(choose(x), x, 3)
	case 16:
		f := func() unary { return double }
		return f()(x)
	case 17:
		f := func(v int8) int8 { return v*3 + 1 }
		return int64(f(int8(x)))
	case 18:
		f := func(v uint8) uint8 { return v*3 + 1 }
		return int64(f(uint8(x)))
	case 19:
		f := func(v int16) int16 { return v*3 + 1 }
		return int64(f(int16(x)))
	case 20:
		f := func(v uint16) uint16 { return v*3 + 1 }
		return int64(f(uint16(x)))
	case 21:
		f := func(v int32) int32 { return v*3 + 1 }
		return int64(f(int32(x)))
	case 22:
		f := func(v uint32) uint32 { return v*3 + 1 }
		return int64(f(uint32(x)))
	default:
		f := func(v uint64) uint64 { return v*3 + 1 }
		return int64(f(uint64(x)))
	}
}
func result() int64 { return apply(double, 21) }
func zero() int64   { return 0 }
func neg() int64    { return -1 }
func Fail(mode uint32) int64 {
	if mode == 0 {
		f := func(x int64) int64 { return 1 / x }
		return apply(f, 0)
	}
	if mode == 1 {
		f := func(x int64) int64 { return 1 << x }
		return apply(f, -1)
	}
	if mode == 2 {
		f := array
		return f([2]int64{1, 2})[neg()]
	}
	return apply(choose(1/zero()), 1<<neg())
}
