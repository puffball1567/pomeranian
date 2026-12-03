package main

// Independently handwritten native Go. Bounds belong to the fixture, not
// generated code; break/continue target Go's actual nearest enclosing loop.
type integer interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

func iterate[T integer](value int64) int64 {
	x := T(value)
	i := uint32(0)
	limit := uint32(value) & 15
	for i < limit {
		i++
		if i&1 == 0 {
			continue
		}
		old := x
		x *= 3
		x += T(i)
		if i >= 7 {
			break
		}
		x ^= old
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
	}
	limit := uint32(value) & 7
	i := uint32(0)
	sum := int64(0)
	switch mode {
	case 8:
		for {
			if i >= limit {
				break
			}
			sum += value
			i++
		}
		return sum
	case 9:
		for i < limit {
			i++
			j := uint32(0)
			for j < 5 {
				j++
				if j == 2 {
					continue
				}
				if j == 4 {
					break
				}
				sum += value ^ int64(i+j)
			}
			sum += int64(i)
		}
		return sum
	case 10:
		for i < limit {
			i++
			{
				local := int64(i)
				if i&1 == 0 {
					continue
				} else {
					sum += local
					break
				}
			}
		}
		return value ^ sum
	case 11:
		for i < limit {
			i++
			if i == 3 {
				return value + int64(i)
			} else {
				continue
			}
		}
		return value
	case 12:
		for i < limit {
			if value > 0 {
				return value
			} else {
				break
			}
		}
		return value - 1
	case 13:
		for i < limit {
			i++
			j := uint32(0)
			for j < 3 {
				j++
				{
					continue
				}
			}
			sum += int64(j)
			continue
		}
		return value ^ sum
	case 14:
		for Less(i, limit) {
			i++
			if i&1 == 0 {
				continue
			}
			sum += value
		}
		return sum
	default:
		last := value
		for i < 4 {
			base := last
			i++
			{
				value := base + int64(i)
				if i == 2 {
					last = value
					continue
				}
				last = value ^ base
			}
		}
		return last ^ value
	}
}
func result() int64 { return Evaluate(7, 9) }
