package main

type props struct{ value int64 }
type maybe func(int64) int64
type integer interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

func mix[T integer](left, right T) T            { value := left + right; value *= 3; value ^= right; return value }
func shift[T integer](value T, amount uint32) T { return value << amount }
func divide[T integer](value, divisor T) T      { return value / divisor }
func factory[T any]() func(T) T                 { return func(value T) T { return value } }

func identity[T any](value T) T          { return value }
func second[T, U any](left T, right U) U { return right }
func choose[T any](left, right T, first bool) T {
	if first {
		return left
	}
	return right
}
func first[T any](values [2]T) T                                    { return values[0] }
func readAt[T any](values [2]T, index int64) T                      { return values[index] }
func wrap[T any](value T) struct{ value T }                         { return struct{ value T }{value} }
func unwrap[T any](value struct{ value T }) T                       { return value.value }
func replace[T any](p struct{ value T }, value T) struct{ value T } { p.value = value; return p }
func apply[T, U any](value T, transform func(T) U) U                { return transform(value) }
func mapPair[T, U any](values [2]T, transform func(T) U) [2]U {
	return [2]U{transform(values[0]), transform(values[1])}
}
func relay[T any](value T) T { return identity(value) }
func repeat[T any](value T, count int64) T {
	if count == 0 {
		return value
	}
	return repeat(value, count-1)
}
func equal[T comparable](a, b T) bool         { return a == b }
func makeIdentity[T any](ignored T) func(T) T { return func(value T) T { return value } }
func localRelay[T any](value T) T {
	local := func(item T) T { return identity(item) }
	return local(value)
}
func ignore[T any](value T) {}
func countPair[T any](values [2]T) int64 {
	var count int64
	for _, value := range values {
		ignore(value)
		count++
	}
	return count
}
func double(x int64) int64  { return x * 2 }
func positive(x int64) bool { return x > 0 }
func optional(x int64) maybe {
	if x&1 == 0 {
		return nil
	}
	return double
}
func Evaluate(x int64, mode uint32) int64 {
	switch mode {
	case 0:
		return identity[int64](x)
	case 1:
		return identity(x)
	case 2:
		return second[bool, int64](true, x)
	case 3:
		return second[bool](true, x)
	case 4:
		return choose(1, x, x&1 == 0)
	case 5:
		return choose(x, 2, x&1 != 0)
	case 6:
		return first([2]int64{x, x + 1})
	case 7:
		return unwrap(wrap(x))
	case 8:
		p := props{x}
		changed := replace(p, x+2)
		return p.value ^ changed.value
	case 9:
		return apply(x, double)
	case 10:
		mapped := mapPair([2]int64{x, x + 1}, double)
		return mapped[0] ^ mapped[1]
	case 11:
		return relay(repeat(x, 4))
	case 12:
		if equal(x, x) {
			return x
		}
		return 0
	case 13:
		if equal(true, false) {
			return 0
		}
		return x
	case 14:
		values := [2]int64{x, x + 1}
		if equal(values, identity(values)) {
			return x
		}
		return 0
	case 15:
		return makeIdentity(x)(x + 1)
	case 16:
		return int64(makeIdentity(uint32(x))(uint32(x) + 1))
	case 17:
		return localRelay(x) ^ int64(localRelay(uint32(x)))
	case 18:
		f := identity[maybe](optional(x))
		if f == nil {
			return x
		}
		return f(x)
	case 19:
		values := [2]props{{x}, {x + 1}}
		return first(values).value + countPair(values)
	case 20:
		if apply(x, positive) {
			return x
		}
		return 7
	case 21:
		flags := mapPair([2]int64{x, x + 1}, positive)
		if flags[0] && flags[1] {
			return x
		}
		return 7
	case 22:
		ignore(x)
		ignore[uint8](7)
		return identity[int64](42)
	case 23:
		return int64(identity(int8(x))) ^ int64(identity(uint8(x)))
	case 24:
		return int64(identity(int16(x))) ^ int64(identity(uint16(x)))
	case 25:
		return int64(identity(int32(x))) ^ int64(identity(uint32(x)))
	case 26:
		return int64(identity(uint64(x)))
	case 27:
		return first(first(identity([2][2]int64{{x, x + 1}, {x + 2, x + 3}})))
	case 28:
		return factory[int64]()(x)
	case 29:
		if true != false && 1 == 1 {
			return x
		}
		return 0
	case 30:
		return int64(mix(int8(x), int8(x+1)))
	case 31:
		return int64(mix(int16(x), int16(x+1)))
	case 32:
		return int64(mix(int32(x), int32(x+1)))
	case 33:
		return mix(x, x+1)
	case 34:
		return int64(mix(uint8(x), uint8(x+1)))
	case 35:
		return int64(mix(uint16(x), uint16(x+1)))
	case 36:
		return int64(mix(uint32(x), uint32(x+1)))
	case 37:
		return int64(mix(uint64(x), uint64(x+1)))
	case 38:
		return shift(x, uint32(x)&127)
	default:
		return divide(x, int64(-1))
	}
}
func result() int64   { return apply[int64, int64](21, double) }
func zero() int64     { return 0 }
func negative() int64 { return -1 }
func Fail(mode uint32) int64 {
	if mode == 0 {
		return divide[int64](1, zero())
	}
	if mode == 1 {
		return identity[int64](int64(1) << negative())
	}
	values := [2]int64{1, 2}
	if mode == 2 {
		return readAt(values, negative())
	}
	return readAt(values, 2)
}
