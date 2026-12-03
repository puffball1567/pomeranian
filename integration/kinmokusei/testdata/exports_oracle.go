package main

type Count int64
type State uint16
type Props[T any] struct {
	Value T
	Limit T
}
type Step = func(Count) Count
type Number interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

const Limit int64 = 21
const Enabled = true
const Mask uint8 = 240
const I8 int8 = -128
const I16 int16 = -32768
const I32 int32 = -2147483648
const I64 int64 = -9223372036854775808
const U8 uint8 = 255
const U16 uint16 = 65535
const U32 uint32 = 4294967295
const U64 uint64 = 18446744073709551615

func (v Count) next() Count               { return v + 1 }
func (v State) score() int64              { return int64(v) }
func Id[T any](v T) T                     { return v }
func Add[T Number](v, w T) T              { return v + w }
func Card(p Props[int64]) int64           { return min(max(p.Value, int64(0)), p.Limit) * 2 }
func MakeProps(v int64) Props[int64]      { return Props[int64]{v, Limit} }
func Map[T any](v [2]T, f func(T) T) [2]T { return [2]T{f(v[0]), f(v[1])} }
func Factory[T any]() func(T) T           { return func(v T) T { return v } }
func Select(enabled bool) Step {
	if enabled {
		return Advance
	}
	return nil
}
func Zero() int64           { return 0 }
func Negative() int64       { return -1 }
func Beyond() int64         { return 2 }
func Copy(v int64) int64    { return v }
func Bad() int64            { return int64(1) << Negative() }
func Left(v int64) int64    { return Id(v) + 11 }
func Right(v int64) int64   { return Id(v) + 13 }
func Legacy(v int64) int64  { return v * 3 }
func Advance(v Count) Count { return v.next() }
func Evaluate(x int64, mode uint32) int64 {
	switch mode {
	case 0:
		return int64(Id(int8(x)) + I8)
	case 1:
		return int64(Id(int16(x)) + I16)
	case 2:
		return int64(Id(int32(x)) + I32)
	case 3:
		return Id(x) + I64
	case 4:
		return int64(Id(uint8(x)) + U8)
	case 5:
		return int64(Id(uint16(x)) + U16)
	case 6:
		return int64(Id(uint32(x)) + U32)
	case 7:
		return int64(Id(uint64(x)) + U64)
	case 8:
		return Card(MakeProps(x))
	case 9:
		p := MakeProps(x)
		original := p
		p.Value++
		return original.Value + p.Value
	case 10:
		v := [2]Count{Count(x), Count(x + 1)}
		mapped := Map(v, Advance)
		return int64(mapped[0]) + int64(mapped[1])
	case 11:
		pass := Factory[int64]()
		return pass(x)
	case 12:
		if Enabled {
			return int64(uint8(x) & Mask)
		}
		return 0
	case 13:
		return State(x).score()
	case 14:
		return Left(x) + Right(x)
	case 15:
		return Legacy(x) + 7
	case 16:
		return int64(Id(Count(x)).next())
	case 17:
		step := Select(x != 0)
		if step != nil {
			return int64(step(Count(x)))
		}
		return 0
	case 18:
		return min(max(x, -Limit), Limit)
	case 19:
		switch State(x) {
		case 41:
			return 1
		case 42:
			return 2
		default:
			return 0
		}
	case 20:
		var total int64
		for i := range Count(x & 15) {
			total += int64(i)
		}
		return total
	case 21:
		v := [2]int64{x, Limit}
		var total int64
		for _, value := range v {
			total += value
		}
		return total
	case 22:
		const Limit int64 = 99
		return Card(MakeProps(x)) + Limit
	case 23:
		var card func(Props[int64]) int64 = Card
		return card(Props[int64]{x, Limit})
	case 24:
		return int64(Add(uint8(x), U8))
	case 25:
		return int64(Add[Count](Count(x), Count(Limit)))
	case 26:
		pass := Factory[State]()
		return pass(State(x)).score()
	case 27:
		p := struct{ Callbacks [2]Step }{[2]Step{Advance, Advance}}
		return int64(p.Callbacks[uint32(x)&1](Count(x)))
	case 28:
		return int64(uint8(1) << (uint32(x) & 15))
	case 29:
		v := [2]int64{Left(x), Right(x)}
		return v[uint32(x)&1]
	case 30:
		return int64(Map[Count]([2]Count{Count(x), 1}, Advance)[0])
	default:
		return int64(Add(int8(x), int8(1))) + Copy(x)
	}
}
func result() int64 { return Card(Props[int64]{50, Limit}) }
func Fail(mode uint32) int64 {
	if mode == 0 {
		return 1 / Zero()
	}
	if mode == 1 {
		return int64(1) << Negative()
	}
	v := [2]int64{Limit, 42}
	if mode == 2 {
		return v[Negative()]
	}
	if mode == 3 {
		return v[Beyond()]
	}
	if mode == 4 {
		return Add(1/Zero(), Bad())
	}
	return Card(Props[int64]{1 / Zero(), Copy(Limit)})
}
