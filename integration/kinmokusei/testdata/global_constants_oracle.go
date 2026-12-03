package main

const base int64 = 7
const limit int64 = base * 3
const enabled bool = limit == 21 && true
const mask uint8 = ^uint8(15)
const i8 int8 = -7
const i16 int16 = -300
const i32 int32 = -70000
const i64 int64 = -9223372036854775808
const u8 uint8 = 240
const u16 uint16 = 60000
const u32 uint32 = 4000000000
const u64 uint64 = 18446744073709551615
const folded int64 = min(1<<100, 5)
const shift uint32 = 8
const inferred = uint16(1234)
const zero int64 = 0
const negative int64 = -1
const twice int64 = limit * 2

func id[T any](value T) T         { return value }
func copyValue(value int64) int64 { return value }
func addBase(value int64) int64   { return value + base }
func factory[T any](value T) T    { pass := func(x T) T { return x }; return pass(value) }
func card(value int64) int64      { return min(max(value, int64(0)), limit) * 2 }
func left(value int64) int64      { const offset int64 = 11; return value + offset }
func right(value int64) int64     { const offset int64 = 13; return value - offset }
func Evaluate(x int64, mode uint32) int64 {
	switch mode {
	case 0:
		return int64(int8(x) + i8)
	case 1:
		return int64(int16(x) + i16)
	case 2:
		return int64(int32(x) + i32)
	case 3:
		return x + i64
	case 4:
		return int64(uint8(x) + u8)
	case 5:
		return int64(uint16(x) + u16)
	case 6:
		return int64(uint32(x) + u32)
	case 7:
		return int64(uint64(x) + u64)
	case 8:
		return card(x)
	case 9:
		if enabled {
			return x + twice
		}
		return 0
	case 10:
		return int64(uint8(x) & mask)
	case 11:
		return x + folded
	case 12:
		return int64(uint8(1) << (uint32(x) & shift))
	case 13:
		const base int64 = 99
		return addBase(x) + base
	case 14:
		local := func(value int64) int64 { return value + base }
		return local(x)
	case 15:
		return int64(id(inferred)) + x
	case 16:
		return left(x) + right(x)
	case 17:
		data := [2]int64{base, limit}
		return data[uint32(x)&1]
	case 18:
		total := x
		for i := int64(0); i < base; i++ {
			total += i
		}
		return total
	case 19:
		switch x {
		case base:
			return 1
		case limit:
			return 2
		default:
			return 0
		}
	case 20:
		return x + factory(limit)
	case 21:
		view := struct {
			value   int64
			enabled bool
		}{limit, enabled}
		if view.enabled {
			return x + view.value
		}
		return 0
	case 22:
		return x + int64(id(u64))
	default:
		return x + min(base, limit)
	}
}
func result() int64 { return card(50) }
func Fail(mode uint32) int64 {
	if mode == 0 {
		return 1 / copyValue(zero)
	}
	if mode == 1 {
		return int64(1) << copyValue(negative)
	}
	values := [2]int64{base, limit}
	if mode == 2 {
		return values[copyValue(negative)]
	}
	return values[copyValue(base)]
}
