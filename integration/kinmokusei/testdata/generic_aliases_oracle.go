package main

type props[T any] struct{ value T }
type flipped[A, B any] struct {
	left  B
	right A
}

func wrap[T any](x T) props[T]                          { return props[T]{x} }
func read[T any](p props[T]) T                          { return p.value }
func first[T any](a [2]T) T                             { return a[0] }
func mapPair[T, U any](a [2]T, f func(T) U) [2]U        { return [2]U{f(a[0]), f(a[1])} }
func replace[T any](p props[T], x T) props[T]           { p.value = x; return p }
func rearrange[T, U any](p flipped[U, T]) flipped[T, U] { return flipped[T, U]{p.right, p.left} }
func optional[T any](f func(T) T, enabled bool) func(T) T {
	if enabled {
		return f
	}
	return nil
}
func apply[T any](f func(T) T, x T) T {
	if f == nil {
		return x
	}
	return f(x)
}
func double(x int64) int64  { return x * 2 }
func positive(x int64) bool { return x > 0 }
func sum(a [2]int64) int64  { return a[0] + a[1] }
func local[T any](x T) T    { copy := func(p props[T]) T { return p.value }; return copy(wrap(x)) }
func Evaluate(x int64, mode uint32) int64 {
	switch mode {
	case 0:
		return read(props[int64]{x})
	case 1:
		return read(wrap(x))
	case 2:
		return first([2]int64{x, x + 1})
	case 3:
		return first([2]props[int64]{wrap(x), wrap(x + 1)}).value
	case 4:
		return sum(mapPair([2]int64{x, x + 1}, double))
	case 5:
		b := mapPair([2]int64{x, x + 1}, positive)
		if b[0] && b[1] {
			return x
		}
		return 7
	case 6:
		p := wrap(x)
		q := replace(p, x+2)
		return p.value ^ q.value
	case 7:
		p := flipped[int64, bool]{true, x}
		return rearrange(p).left
	case 8:
		return apply(optional(double, x&1 != 0), x)
	case 9:
		f := double
		saved := f
		f = nil
		return apply(saved, x) ^ apply(f, x)
	case 10:
		a := [2]func(int64) int64{double, double}
		return a[0](x) ^ a[1](x+1)
	case 11:
		a := [2]func(int64) int64{nil, double}
		return apply(a[0], x) ^ apply(a[1], x)
	case 12:
		return x
	case 13:
		return x
	case 14:
		return props[int64]{x}.value
	case 15:
		return local(x) ^ int64(local(uint32(x)))
	case 16:
		return sum([2]int64{x, x + 1})
	case 17:
		return read(props[int64]{x})
	case 18:
		return (func(int64) int64)(double)(x)
	case 19:
		a := [2]props[int64]{wrap(x), wrap(x + 1)}
		b := a
		b[0].value += 3
		return a[0].value ^ b[0].value
	case 20:
		var total int64
		for _, v := range [2]int64{x, x + 1} {
			total += v
		}
		return total
	case 21:
		return first(first([2][2]int64{{x, x + 1}, {x + 2, x + 3}}))
	case 22:
		return int64(int8(x))
	case 23:
		return int64(int16(x))
	case 24:
		return int64(int32(x))
	case 25:
		return x
	case 26:
		return int64(uint8(x))
	case 27:
		return int64(uint16(x))
	case 28:
		return int64(uint32(x))
	case 29:
		return int64(uint64(x))
	case 30:
		if x > 0 {
			return x
		}
		return 7
	default:
		return sum(read(props[[2]int64]{[2]int64{x, x + 1}}))
	}
}
func result() int64   { return read(wrap[int64](10))*2 + read(wrap[int64](11))*2 }
func negative() int64 { return -1 }
func zero() int64     { return 0 }
func Fail(mode uint32) int64 {
	a := [2]int64{1, 2}
	if mode == 0 {
		return a[negative()]
	}
	if mode == 1 {
		return read(wrap[int64](1 / zero()))
	}
	if mode == 2 {
		return (func(int64) int64)(double)(1 << negative())
	}
	rows := [2]props[int64]{wrap[int64](1), wrap[int64](2)}
	rows[negative()].value = 3
	return 0
}
