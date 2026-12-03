package main

type integer interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

func update[T integer](x int64, op uint32, signed bool) int64 {
	a := [2][2]T{{T(x), T(x ^ 85)}, {T(x ^ 170), T(x ^ 255)}}
	row, col := uint64(x)&1, (uint64(x)>>1)&1
	rhs := T(x >> 8)
	divisor := rhs | 1
	if signed {
		divisor = ^T(0)
	}
	switch op {
	case 0:
		a[row][col] += rhs
	case 1:
		a[row][col] -= rhs
	case 2:
		a[row][col] *= rhs
	case 3:
		a[row][col] /= divisor
	case 4:
		a[row][col] %= divisor
	case 5:
		a[row][col] &= rhs
	case 6:
		a[row][col] |= rhs
	case 7:
		a[row][col] ^= rhs
	case 8:
		a[row][col] &^= rhs
	case 9:
		a[row][col] <<= uint32(x) & 127
	case 10:
		a[row][col] >>= uint32(x) & 127
	case 11:
		a[row][col]++
	case 12:
		a[row][col]--
	}
	var result int64
	for r, values := range a {
		for c, v := range values {
			result ^= int64(v) << uint(r*2+c)
		}
	}
	return result
}
func Make(x int64) [2][2]int64         { return [2][2]int64{{x, x + 1}, {x + 2, x + 3}} }
func Change(a [2][2]int64) [2][2]int64 { a[0][1]++; a[1] = [2]int64{a[1][0] * 3, a[0][0]}; return a }
func Evaluate(x int64, mode uint32) int64 {
	if mode < 104 {
		op := mode % 13
		switch mode / 13 {
		case 0:
			return update[int8](x, op, true)
		case 1:
			return update[int16](x, op, true)
		case 2:
			return update[int32](x, op, true)
		case 3:
			return update[int64](x, op, true)
		case 4:
			return update[uint8](x, op, false)
		case 5:
			return update[uint16](x, op, false)
		case 6:
			return update[uint32](x, op, false)
		default:
			return update[uint64](x, op, false)
		}
	}
	a := Make(x)
	b := a
	switch mode {
	case 104:
		a[0][1] += 7
		return a[0][1] ^ b[0][1]
	case 105:
		changed := Change(a)
		return a[0][1] ^ changed[0][1] ^ changed[1][0]
	case 106:
		a[1] = a[0]
		a[0][0]++
		return a[1][0] ^ a[0][0] ^ b[1][0]
	case 107:
		cube := [2][2][2]int64{a, b}
		cube[1][0][1] *= 3
		cube[0][1] = cube[1][0]
		return cube[0][1][1] ^ cube[1][0][1] ^ a[0][1]
	case 108:
		var total int64
		for _, row := range a {
			a[1][0] = 7
			total += row[0] + row[1]
		}
		return total
	case 109:
		flags := [2][2]bool{{true, false}, {false, true}}
		saved := flags
		flags[0][1] = true
		if flags != saved {
			return x
		}
		return 7
	case 110:
		empty := [2][0]int64{}
		return int64(len(empty)) + int64(cap(empty[1]))
	case 111:
		var i uint32
		for a[0][0]++; i < 4; a[1][1]++ {
			i++
			if i == 2 {
				continue
			}
			if i == 4 {
				break
			}
		}
		return a[0][0] ^ a[1][1]
	case 112:
		var zero [2][3]int64
		zero[1][2] = x
		return zero[0][2] + zero[1][2]
	case 113:
		return Change(Make(x))[1][0]
	case 114:
		row := a[0]
		a[0][0] = 7
		row[1]++
		return row[0] ^ a[0][0] ^ row[1]
	default:
		a[1][0]++
		if a == b {
			return 7
		}
		return x
	}
}
func Fail(mode uint32) int64 {
	a := Make(7)
	upper := uint64(2)
	negative := int64(-1)
	zero := int64(0)
	switch mode {
	case 0:
		a[upper][0]++
	case 1:
		a[0][upper] = 7
	case 2:
		a[1][negative]--
	case 3:
		a[1][0] /= zero
	case 4:
		a[1][0] <<= negative
	default:
		return a[upper][0]
	}
	return a[0][0]
}
func result() int64 { return Evaluate(7, 104) }
