package main

type I8 int8
type I16 int16
type I32 int32
type I64 int64
type U8 uint8
type U16 uint16
type U32 uint32
type U64 uint64
type State uint16
type Status = State

const (
	Empty      State = 0
	Ready      State = 8
	NextState  State = 9
	Complete   State = 42
	AliasState State = 42
	Mask       U8    = 240
	Folded     State = NextState + 1
)

type Props[T any] struct {
	Value  T
	Update func(T) T
}
type Step = func(State) State

func Id[T any](v T) T { return v }
func WithState[T any](v T, state State) T {
	if state == Empty {
		return v
	}
	return Id(v)
}
func Next(v State) State        { return v + 1 }
func Copy(v int64) int64        { return v }
func Read(v State) State        { return v }
func Card(p Props[State]) State { return p.Update(p.Value) }
func Left() int64               { type Code int16; const ready Code = 11; return int64(ready) }
func Right() int64              { type Code int16; const ready Code = 13; return int64(ready) }
func Evaluate(x int64, mode uint32) int64 {
	switch mode {
	case 0:
		return int64(I8(x) + I8(127))
	case 1:
		return int64(I16(x) + I16(32767))
	case 2:
		return int64(I32(x) + I32(2147483647))
	case 3:
		return int64(I64(x) + I64(9223372036854775807))
	case 4:
		return int64(U8(x) + U8(255))
	case 5:
		return int64(U16(x) + U16(65535))
	case 6:
		return int64(U32(x) + U32(4294967295))
	case 7:
		return int64(U64(x) + U64(18446744073709551615))
	case 8:
		switch State(x) {
		case Empty:
			return 1
		case Ready:
			return 2
		case NextState:
			return 3
		case Complete:
			return 4
		default:
			return x
		}
	case 9:
		return int64(U8(x) & Mask)
	case 10:
		values := [2]State{Ready, State(x)}
		original := values
		values[0]++
		return int64(values[0]) + int64(original[uint32(x)&1])
	case 11:
		return int64(Card(Props[State]{State(x), Next}))
	case 12:
		var step Step = Next
		return int64(step(State(x)))
	case 13:
		var step Step
		if x != 0 {
			step = Next
		}
		if step != nil {
			return int64(step(State(x)))
		}
		return 0
	case 14:
		return int64(Id(State(x)))
	case 15:
		return int64(Id[U64](U64(x)))
	case 16:
		return WithState(x, State(x))
	case 17:
		return int64(min(max(State(x), Ready), Complete))
	case 18:
		var total int64
		for i := range U8(x & 15) {
			total += int64(i)
			i = 255
		}
		return total
	case 19:
		return int64(Folded) + int64(AliasState)
	case 20:
		return int64(U8(State(x)))
	case 21:
		return Left() + Right() + x
	case 22:
		return int64(U8(1) << uint32(x&15))
	case 23:
		values := [2]State{Ready, State(x)}
		var total int64
		for _, v := range values {
			total += int64(v)
		}
		return total
	case 24:
		v := I8(x)
		return int64(v / I8(-1))
	case 25:
		values := [2]State{State(x), Ready}
		same := [2]State{Ready, Ready}
		if values == same {
			return 1
		}
		return 0
	case 26:
		var total int64
		for i := range I8(-3) {
			total += int64(i)
		}
		return total
	case 27:
		return int64(Status(x))
	case 28:
		return int64(^U16(x))
	case 29:
		props := struct{ Values [2]State }{[2]State{Ready, State(x)}}
		props.Values[uint32(x)&1] += 2
		return int64(props.Values[0]) + int64(props.Values[1])
	case 30:
		return int64(min(U8(1)<<uint32(x&15), U8(255)))
	default:
		return int64(Id(I8(x))) + int64(Id(U8(x))) + int64(Id(State(x)))
	}
}
func result() int64 { return int64(Card(Props[State]{41, Next})) }
func Fail(mode uint32) int64 {
	if mode == 0 {
		return int64(Complete / Read(Empty))
	}
	if mode == 1 {
		return int64(U8(1) << I8(Copy(-1)))
	}
	values := [2]State{Empty, Ready}
	if mode == 2 {
		return int64(values[State(Copy(2))])
	}
	return int64(values[I8(Copy(-1))])
}
