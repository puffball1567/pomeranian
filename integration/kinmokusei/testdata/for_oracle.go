package main

// Independent native Go oracle. The loop semantics come from Go's compiler,
// not from a copied while/post normalization or the Kinmokusei/KIR emitters.
func widthFor[T interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64
}](value int64) int64 {
	x := T(value)
	for i := uint32(0); i < 5; i++ {
		x *= 3
		x ^= T(i)
		if i == 2 {
			continue
		}
		x += T(i + 1)
	}
	return int64(x)
}

func nextFor(i uint32) uint32      { return i + 1 }
func trapFor(zero uint32) uint32   { return 1 / zero }
func lessFor(i, limit uint32) bool { return i < limit }

func shadowFor(value int64) int64 {
	i, sum := uint32(value), int64(0)
	for i := uint32(0); i < 5; i = nextFor(i) {
		saved := i
		i := uint32(value)
		sum += int64(saved) ^ int64(i)
		if saved == 2 {
			continue
		}
		sum += int64(saved)
	}
	return sum + int64(i)
}

func Evaluate(value int64, mode uint32) int64 {
	switch mode {
	case 0:
		return widthFor[int8](value)
	case 1:
		return widthFor[int16](value)
	case 2:
		return widthFor[int32](value)
	case 3:
		return widthFor[int64](value)
	case 4:
		return widthFor[uint8](value)
	case 5:
		return widthFor[uint16](value)
	case 6:
		return widthFor[uint32](value)
	case 7:
		return widthFor[uint64](value)
	case 8:
		return shadowFor(value)
	}
	limit, i, sum := uint32(value)&15, uint32(0), int64(0)
	switch mode {
	case 9:
		for i = nextFor(3); false; i = nextFor(i) {
			sum += value
		}
		return int64(i) ^ sum
	case 10:
		for ; i < limit; i++ {
			if i&1 == 0 {
				continue
			}
			sum += value ^ int64(i)
		}
		return sum ^ int64(i)
	case 11:
		for i = 0; ; i++ {
			if i == limit {
				break
			}
			sum += value
		}
		return sum ^ int64(i)
	case 12:
		for i < limit {
			i++
			if i&1 == 1 {
				continue
			}
			sum += int64(i)
		}
		return sum + value
	case 13:
		for {
			if i >= limit {
				break
			}
			i++
			if i == 2 {
				continue
			}
			sum += value
		}
		return sum ^ int64(i)
	case 14:
		for i = 0; i < limit; i++ {
			for j := uint32(0); j < 5; j++ {
				if j == 1 {
					continue
				}
				if j == 4 {
					break
				}
				sum += value ^ int64(i+j)
			}
			k := uint32(0)
			for k < 3 {
				k++
				if k == 2 {
					continue
				}
				sum += int64(k)
			}
			if i == 2 {
				continue
			}
			sum += int64(i)
		}
		return sum ^ int64(i)
	case 15:
		for i < limit {
			i++
			for j := uint32(0); j < 4; j++ {
				if j == 1 {
					continue
				}
				sum += value ^ int64(i+j)
			}
			if i == 3 {
				continue
			}
			sum += int64(i)
		}
		return sum
	case 16:
		for i = 0; i < limit; i++ {
			if i < 3 {
				continue
			} else {
				break
			}
		}
		return value ^ int64(i)
	case 17:
		for i = 0; i < limit; i++ {
			if i == 3 {
				return value + int64(i)
			} else {
				continue
			}
		}
		return value - 1
	case 18:
		for i = 1; i < 64; i <<= 1 {
			if i == 4 {
				continue
			}
			sum ^= value + int64(i)
		}
		return sum ^ int64(i)
	case 19:
		for j := int32(5); j > 0; j-- {
			if j == 4 {
				continue
			}
			if j == 2 {
				break
			}
			sum += value ^ int64(j)
		}
		return sum
	case 20:
		// Go has no const initializer clause. This immutable local is the
		// equivalent loop-scoped binding; it is not changed in the body.
		for cap := uint32(3); i < cap; i++ {
			sum += value + int64(i)
		}
		return sum
	case 21:
		for i = 0; i < limit; i++ {
			if i&1 == 0 {
				i := uint32(99)
				sum += int64(i)
				continue
			} else {
				{
					if i == 3 {
						continue
					}
				}
			}
			sum += value
		}
		return sum ^ int64(i)
	case 22:
		for i += 2; lessFor(i, limit); i += 2 {
			if i == 4 {
				continue
			}
			sum += value ^ int64(i)
		}
		return sum ^ int64(i)
	case 24:
		for i = 0; i < limit; i = trapFor(0) {
			break
		}
		return value ^ int64(i)
	case 25:
		for i = 0; i < limit; i = trapFor(0) {
			return value
		}
		return value - 1
	case 26:
		for i = nextFor(3); false; i = trapFor(0) {
			sum += value
		}
		return value ^ int64(i)
	default:
		for active := true; active && i < limit; active = i < 3 {
			i++
			if i == 2 {
				continue
			}
			sum += value
		}
		return sum ^ int64(i)
	}
}

func result() int64 { return Evaluate(7, 14) + Evaluate(7, 21) }
