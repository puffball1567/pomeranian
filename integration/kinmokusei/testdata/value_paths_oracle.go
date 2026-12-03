package main

type integer interface {
	~int8 | ~uint8 | ~int16 | ~uint16 | ~int32 | ~uint32 | ~int64 | ~uint64
}

func update[T integer](x T, op uint32) int64 {
	type row struct{ items [2]T }
	data := struct{ rows [2]row }{[2]row{{[2]T{x, x}}, {[2]T{x, x}}}}
	switch op {
	case 0:
		data.rows[1].items[0] += 3
	case 1:
		data.rows[1].items[0] -= 3
	case 2:
		data.rows[1].items[0] *= 3
	case 3:
		data.rows[1].items[0] /= 3
	case 4:
		data.rows[1].items[0] %= 3
	case 5:
		data.rows[1].items[0] &= 3
	case 6:
		data.rows[1].items[0] |= 3
	case 7:
		data.rows[1].items[0] ^= 3
	case 8:
		data.rows[1].items[0] &^= 3
	case 9:
		data.rows[1].items[0] <<= 3
	case 10:
		data.rows[1].items[0] >>= 3
	case 11:
		data.rows[1].items[0]++
	case 12:
		data.rows[1].items[0]--
	}
	return int64(data.rows[1].items[0])
}

type child struct {
	value int64
	bits  [2]int64
}
type props struct {
	rows    [2]child
	enabled bool
}

func makeProps(x int64) props {
	return props{[2]child{{x, [2]int64{x, 2}}, {x + 1, [2]int64{3, x}}}, true}
}
func change(p props) props { p.rows[1].value++; p.rows[0].bits[1] += p.rows[0].value; return p }
func index(x int64) uint32 { return uint32(uint64(x) & 1) }
func Evaluate(x int64, mode uint32) int64 {
	switch mode / 13 {
	case 0:
		return update(int8(x), mode%13)
	case 1:
		return update(uint8(x), mode%13)
	case 2:
		return update(int16(x), mode%13)
	case 3:
		return update(uint16(x), mode%13)
	case 4:
		return update(int32(x), mode%13)
	case 5:
		return update(uint32(x), mode%13)
	case 6:
		return update(x, mode%13)
	case 7:
		return update(uint64(x), mode%13)
	}
	p := makeProps(x)
	saved := p
	i := index(x)
	switch mode {
	case 104:
		p.rows[i].value = x ^ 7
		return p.rows[i].value
	case 105:
		p.rows[i].bits[index(x+1)] += x
		return p.rows[i].bits[index(x+1)]
	case 106:
		p.rows[i] = child{x + 7, [2]int64{x + 5, x + 6}}
		return p.rows[i].value ^ p.rows[i].bits[1]
	case 107:
		p.rows[i].bits = [2]int64{x + 3, x + 4}
		return p.rows[i].bits[0] ^ saved.rows[i].bits[0]
	case 108:
		q := change(p)
		return q.rows[1].value ^ q.rows[0].bits[1] ^ p.rows[1].value
	case 109:
		for n := int64(0); n < 4; p.rows[i].value++ {
			n++
			if n == 2 {
				continue
			}
			p.rows[i].bits[0] += n
		}
		return p.rows[i].value ^ p.rows[i].bits[0]
	case 110:
		q := makeProps(x)
		q.rows[i].bits[0]++
		return q.rows[i].bits[0]
	case 111:
		rows := [2]props{p, p}
		rows[i].rows[index(x+1)].bits[i]--
		return rows[i].rows[index(x+1)].bits[i] ^ p.rows[index(x+1)].bits[i]
	case 112:
		return change(makeProps(x)).rows[index(x)].bits[index(x+1)]
	case 113:
		q := p
		for _, row := range q.rows {
			row.bits[0]++
			p.rows[i].value += row.bits[0]
		}
		return p.rows[i].value ^ q.rows[i].value
	case 114:
		{
			p := makeProps(x + 7)
			p.rows[i].value++
		}
		return p.rows[i].value
	default:
		flags := struct{ rows [2]struct{ on bool } }{}
		flags.rows[0].on = true
		flags.rows[i].on = x != 0
		if flags.rows[i].on {
			return 1
		}
		return 0
	}
}
func Zero() int64     { return 0 }
func Negative() int64 { return -1 }
func Fail(mode uint32) int64 {
	p := makeProps(7)
	switch mode {
	case 0:
		p.rows[Negative()].value = 1 / Zero()
	case 1:
		p.rows[Negative()].bits[1] += 1
	case 2:
		p.rows[1].bits[Negative()]++
	case 3:
		p.rows[1].bits[0] /= Zero()
	case 4:
		p.rows[1].value <<= Negative()
	case 5:
		return makeProps(1).rows[Negative()].bits[Zero()]
	case 6:
		p.rows[Negative()].bits[Zero()] = 1 << Negative()
	default:
		p.rows[0].bits[1] /= 1 / Zero()
	}
	return 0
}
func result() int64 { return Evaluate(7, 104) }
