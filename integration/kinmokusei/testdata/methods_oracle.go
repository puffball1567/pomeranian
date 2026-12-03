package main

type I8 int8
type I16 int16
type I32 int32
type I64 int64
type U8 uint8
type U16 uint16
type U32 uint32
type U64 uint64

func (v I8) add(x I8) I8    { return v + x }
func (v I16) add(x I16) I16 { return v + x }
func (v I32) add(x I32) I32 { return v + x }
func (v I64) add(x I64) I64 { return v + x }
func (v U8) add(x U8) U8    { return v + x }
func (v U16) add(x U16) U16 { return v + x }
func (v U32) add(x U32) U32 { return v + x }
func (v U64) add(x U64) U64 { return v + x }

type Count int64
type Chain Count
type Flag bool
type Wire uint16
type State Wire
type Counter = Count

const Ready State = 41
const Complete State = 42
const Limit Count = 42

type Props struct {
	Count Count
	State State
}

func Identity(v Count) Count                     { return v }
func (v Count) add(x Count) Count                { return v + x }
func (v Chain) add(x Chain) Chain                { return v + x + 1 }
func (v Flag) toggle() Flag                      { return !v }
func (v State) next() State                      { return v + 1 }
func (v State) clamp() State                     { return min(v, Complete) }
func (v State) score() int64                     { return int64(v) }
func (v Count) copied() Count                    { copy := v; copy++; return copy }
func (v Count) pair() [2]Count                   { return [2]Count{v, v + 1} }
func (v Count) props() Props                     { return Props{v, Ready} }
func (v Count) callback() func(Count) Count      { return Identity }
func (v Count) apply(fn func(Count) Count) Count { return fn(v) }
func (v Count) sum() Count {
	if v <= 0 {
		return 0
	}
	return v + Count(v-1).sum()
}
func (v Count) generic() Count          { return Id(v) }
func (v Count) arrow() Count            { inc := func(x Count) Count { return x + 1 }; return inc(v) }
func (v Count) ignore(x Count)          { x.add(v) }
func (v Count) limit() Count            { return min(max(v, Count(0)), Limit) }
func (v Count) matches(x Count) bool    { return v == x }
func (v Count) choose(x [2]Count) Count { return x[uint32(v)&1] }

type LeftCode int64
type RightCode int64

func (v LeftCode) value() int64  { return int64(v) + 11 }
func (v RightCode) value() int64 { return int64(v) + 13 }
func Left(x int64) int64         { return LeftCode(x).value() }
func Right(x int64) int64        { return RightCode(x).value() }
func Id[T any](x T) T            { return x }
func Copy(x int64) int64         { return x }
func Pass(x Count) Count         { return x }
func Read(x int64) Count         { return Count(x) }
func Bad() Count                 { return Count(1 << Copy(-1)) }
func Card(p Props) int64         { return int64(p.Count.limit()) + p.State.clamp().score() }
func Evaluate(x int64, mode uint32) int64 {
	switch mode {
	case 0:
		return int64(I8(x).add(127))
	case 1:
		return int64(I16(x).add(32767))
	case 2:
		return int64(I32(x).add(2147483647))
	case 3:
		return int64(I64(x).add(9223372036854775807))
	case 4:
		return int64(U8(x).add(255))
	case 5:
		return int64(U16(x).add(65535))
	case 6:
		return int64(U32(x).add(4294967295))
	case 7:
		return int64(U64(x).add(18446744073709551615))
	case 8:
		return int64(Count(x).add(3))
	case 9:
		return int64(Chain(x).add(3))
	case 10:
		if Flag(x != 0).toggle() {
			return 1
		}
		return 0
	case 11:
		return State(x).next().score()
	case 12:
		values := [2]Count{Count(x), Limit}
		return int64(values[uint32(x)&1].add(3))
	case 13:
		p := Props{Count(x), Ready}
		return int64(p.Count.add(1))
	case 14:
		return int64(Count(x).pair()[1])
	case 15:
		return Card(Count(x).props())
	case 16:
		fn := Count(x).callback()
		return int64(fn(Count(x)))
	case 17:
		return int64(Count(x).apply(Pass))
	case 18:
		return State(x).clamp().score()
	case 19:
		return int64(Count(x & 15).sum())
	case 20:
		return int64(Id(Count(x)).add(Id[Count](3)))
	case 21:
		return int64(Count(x).generic())
	case 22:
		return int64(Count(x).arrow())
	case 23:
		Count(x).ignore(1)
		return x
	case 24:
		v := Count(x)
		return int64(v.copied()) + int64(v)
	case 25:
		return int64(Counter(x).add(2))
	case 26:
		return Left(x) + Right(x)
	case 27:
		var total Count
		for i := range Count(x & 15) {
			total = total.add(i)
		}
		return int64(total)
	case 28:
		if Count(x).matches(Limit) {
			return 1
		}
		return 0
	case 29:
		return int64(Count(x).choose([2]Count{Limit, Count(x)}))
	case 30:
		return int64(Read(x).add(Read(x + 1)))
	default:
		return int64(Count(x).add(Count(x).copied()).copied())
	}
}
func result() int64 { return Card(Props{1, Ready}) }
func Fail(mode uint32) int64 {
	if mode == 0 {
		return int64(Count(1 / Copy(0)).add(Count(1 << Copy(-1))))
	}
	if mode == 1 {
		return int64(Count(1 << Copy(-1)).add(Count(1 / Copy(0))))
	}
	if mode == 2 {
		return int64(Count(1 / Copy(0)).add(Read(2)))
	}
	if mode == 3 {
		return int64(Count(1).add(Count(1 / Copy(0))))
	}
	values := [2]Count{0, 1}
	if mode == 4 {
		return int64(values[Copy(-1)].add(Read(1)))
	}
	if mode == 5 {
		return int64(values[Copy(2)].add(Read(1)))
	}
	if mode == 6 {
		return int64(Count(1).choose([2]Count{Count(1 << Copy(-1)), 0}))
	}
	return int64(Count(1 / Copy(0)).add(Bad()))
}
