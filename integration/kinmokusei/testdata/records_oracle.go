package main

type props struct{ value, offset int64 }
type view struct {
	visible bool
	total   int64
}
type nested struct {
	props props
	items [2]int64
}

func card(p props) view       { return view{p.value != 0, p.value*2 + p.offset} }
func makeData(x int64) nested { return nested{props{x, 7}, [2]int64{x, x + 1}} }
func change(a nested) nested {
	a.props.value += 3
	a.props.offset--
	a.items = [2]int64{a.items[1], a.items[0]}
	return a
}
func Evaluate(x int64, mode uint32) int64 {
	switch mode {
	case 0:
		return card(props{x, 3}).total
	case 1:
		a := makeData(x)
		b := change(a)
		return a.props.value ^ b.props.value ^ b.items[0]
	case 2:
		local := func(p props) int64 { return p.offset - p.value }
		return local(props{x, 5})
	case 3:
		p := props{x, 0}
		for i := int64(0); i < 4; i++ {
			p.value += i
			p.offset++
		}
		return p.value ^ p.offset
	case 4:
		v := card(props{x, 2})
		v.visible = !v.visible
		if v.visible {
			return v.total
		}
		return -v.total
	case 5:
		rows := [2]props{{x, 1}, {x + 1, 2}}
		saved := rows
		rows[0] = rows[1]
		return rows[0].value ^ saved[0].value
	case 6:
		a := makeData(x)
		return int64(len(a.items)) + a.items[1]
	case 7:
		return change(makeData(x)).props.value ^ change(makeData(x)).items[1]
	case 8:
		a := props{x, 8}
		b := props{x + 1, 3}
		a = b
		return a.value ^ a.offset
	case 9:
		a, b := makeData(x), change(makeData(x))
		if a.props.value != b.props.value && a.items[0] == b.items[1] {
			return 1
		}
		return 0
	case 10:
		p := struct{ n int8 }{int8(x)}
		p.n *= 3
		p.n++
		p.n >>= 2
		return int64(p.n)
	case 11:
		p := struct{ n int16 }{int16(x)}
		p.n *= 3
		p.n++
		p.n >>= 2
		return int64(p.n)
	case 12:
		p := struct{ n int32 }{int32(x)}
		p.n *= 3
		p.n++
		p.n >>= 2
		return int64(p.n)
	case 13:
		p := struct{ n int64 }{x}
		p.n *= 3
		p.n++
		p.n >>= 2
		return p.n
	case 14:
		p := struct{ n uint8 }{uint8(x)}
		p.n *= 3
		p.n++
		p.n >>= 2
		return int64(p.n)
	case 15:
		p := struct{ n uint16 }{uint16(x)}
		p.n *= 3
		p.n++
		p.n >>= 2
		return int64(p.n)
	case 16:
		p := struct{ n uint32 }{uint32(x)}
		p.n *= 3
		p.n++
		p.n >>= 2
		return int64(p.n)
	case 17:
		p := struct{ n uint64 }{uint64(x)}
		p.n *= 3
		p.n++
		p.n >>= 63
		return int64(p.n)
	case 18:
		a := makeData(x)
		a.props = props{x + 2, 11}
		return a.props.value ^ a.props.offset
	case 19:
		_ = props{x, 1}
		_ = struct{}{}
		return x
	case 20:
		rows := [2]props{{x, 1}, {x + 1, 2}}
		var total int64
		for _, row := range rows {
			row.value++
			total += row.value + row.offset
		}
		return total ^ rows[0].value
	case 21:
		p := struct{ n int64 }{x}
		p.n += 3
		p.n -= 2
		p.n *= 5
		p.n /= 3
		p.n %= 17
		p.n &= 63
		p.n |= 64
		p.n ^= 12
		p.n &^= 3
		p.n <<= 2
		p.n >>= 1
		p.n--
		return p.n
	case 22:
		p := props{x, 1}
		p.value++
		return p.value
	default:
		a := makeData(x)
		{
			a := props{x + 1, 2}
			a.value++
		}
		return a.props.value
	}
}
func result() int64 { return Evaluate(20, 0) }

func Zero() int64     { return 0 }
func Negative() int64 { return -1 }
func Fail(mode uint32) int64 {
	switch mode {
	case 0:
		p := props{7, 1}
		p.value /= Zero()
		return p.value
	case 1:
		p := props{7, 1}
		p.value <<= Negative()
		return p.value
	case 2:
		return makeData(1).items[Negative()]
	default:
		p := props{value: 1 / Zero(), offset: 1 << Negative()}
		return p.value
	}
}
