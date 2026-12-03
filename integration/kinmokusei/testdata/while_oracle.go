package main

// Handwritten Go oracle; loops execute natively, not through KIR or a generated
// reference program. Only fixture bounds limit iterations, not the compiler.
type integer interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

func iterate[T integer](value int64) int64 {
	x := T(value)
	limit := uint32(value) & 15
	for i := uint32(0); i < limit; i++ {
		old := x
		x *= 3
		x += T(i)
		if i&1 == 0 {
			x ^= old
		}
	}
	return int64(x)
}
func Less(a, b uint32) bool { return a < b }
func Evaluate(value int64, mode uint32) int64 {
	switch mode {
	case 0:
		return iterate[int8](value)
	case 1:
		return iterate[int16](value)
	case 2:
		return iterate[int32](value)
	case 3:
		return iterate[int64](value)
	case 4:
		return iterate[uint8](value)
	case 5:
		return iterate[uint16](value)
	case 6:
		return iterate[uint32](value)
	case 7:
		return iterate[uint64](value)
	case 8:
		for value < value {
			return 99
		}
		return value
	case 9:
		i := uint32(0)
		limit := uint32(value) & 15
		sum := int64(0)
		for Less(i, limit) {
			if i == 3 {
				return sum
			}
			sum += value
			i++
		}
		return value ^ sum
	case 10:
		i := uint32(0)
		limit := uint32(value) & 7
		total := int64(0)
		for i < limit {
			j := i
			for j > 0 {
				total += value ^ int64(j)
				j--
			}
			i++
		}
		return total
	case 11:
		i := uint32(0)
		saved := value
		for i < 4 {
			value := saved + int64(i)
			saved = value ^ (value >> 3)
			i++
		}
		return saved ^ value
	case 12:
		keep := true
		i := uint32(0)
		limit := uint32(value) & 15
		total := int64(0)
		for keep {
			keep = i < limit
			if keep {
				total += value
			}
			i++
		}
		return total
	case 13:
		for false {
		}
		return value
	case 14:
		for value != 0 {
			if value > 0 {
				return value + 1
			} else {
				return value - 1
			}
		}
		return 42
	default:
		for value != 0 && value/value == 1 {
			return 7
		}
		return 9
	}
}
func result() int64 { return Evaluate(3, 9) }
