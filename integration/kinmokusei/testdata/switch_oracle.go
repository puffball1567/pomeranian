package main

func choose0(x int8) int64 {
	switch x {
	case 0:
		return 11
	case 1, 3:
		return 22
	case 7:
		fallthrough
	default:
		return int64(x) ^ 73
	}
}
func choose1(x uint8) int64 {
	switch x {
	case 0:
		return 11
	case 1, 3:
		return 22
	case 7:
		fallthrough
	default:
		return int64(x) ^ 73
	}
}
func choose2(x int16) int64 {
	switch x {
	case 0:
		return 11
	case 1, 3:
		return 22
	case 7:
		fallthrough
	default:
		return int64(x) ^ 73
	}
}
func choose3(x uint16) int64 {
	switch x {
	case 0:
		return 11
	case 1, 3:
		return 22
	case 7:
		fallthrough
	default:
		return int64(x) ^ 73
	}
}
func choose4(x int32) int64 {
	switch x {
	case 0:
		return 11
	case 1, 3:
		return 22
	case 7:
		fallthrough
	default:
		return int64(x) ^ 73
	}
}
func choose5(x uint32) int64 {
	switch x {
	case 0:
		return 11
	case 1, 3:
		return 22
	case 7:
		fallthrough
	default:
		return int64(x) ^ 73
	}
}
func choose6(x int64) int64 {
	switch x {
	case 0:
		return 11
	case 1, 3:
		return 22
	case 7:
		fallthrough
	default:
		return int64(x) ^ 73
	}
}
func choose7(x uint64) int64 {
	switch x {
	case 0:
		return 11
	case 1, 3:
		return 22
	case 7:
		fallthrough
	default:
		return int64(x) ^ 73
	}
}
func echo(x int64) int64   { return x }
func danger(x int64) int64 { return 1 / x }
func boolean(x bool) int64 {
	switch x {
	case true:
		return 17
	default:
		return 29
	}
}
func allReturn(x int64) int64 {
	switch x {
	case 0:
		switch x {
		case 0:
			return 7
		default:
			return 9
		}
	default:
		return 31
	}
}
func Evaluate(x int64, mode uint32) int64 {
	if mode == 0 {
		return choose0(int8(x))
	}
	if mode == 1 {
		return choose1(uint8(x))
	}
	if mode == 2 {
		return choose2(int16(x))
	}
	if mode == 3 {
		return choose3(uint16(x))
	}
	if mode == 4 {
		return choose4(int32(x))
	}
	if mode == 5 {
		return choose5(uint32(x))
	}
	if mode == 6 {
		return choose6(int64(x))
	}
	if mode == 7 {
		return choose7(uint64(x))
	}
	if mode == 8 {
		return boolean(x&1 == 0)
	}
	if mode == 9 {
		var n int64
		switch x & 3 {
		default:
			n = 10
			fallthrough
		case 1:
			n += 3
			fallthrough
		case 2:
			n += 7
		}
		return n
	}
	if mode == 10 {
		switch x {
		case echo(x), danger(0):
			return 19
		default:
			return 0
		}
	}
	if mode == 11 {
		var n int64
		switch x {
		case echo(x):
			n = 2
			fallthrough
		case danger(0):
			n += 5
		}
		return n
	}
	if mode == 12 {
		var total int64
		for i := int64(0); i < 5; i++ {
			switch i {
			case 0:
				continue
			case 1:
				break
			case 2:
				for j := int64(0); j < 3; j++ {
					if j == 1 {
						break
					}
					total += 7
				}
			default:
				total += i
			}
			total += 10
		}
		return total
	}
	if mode == 13 {
		return allReturn(x)
	}
	if mode == 14 {
		n := int64(2)
		_ = n
		switch x & 1 {
		case 0:
			n := int64(8)
			return n
		default:
			n := int64(9)
			return n
		}
	}
	if mode == 15 {
		switch echo(x) {
		}
		return x
	}
	if mode == 16 {
		n := int64(4)
		switch x {
		case 0:
			n = 8
		}
		return n
	}
	if mode == 17 {
		switch true {
		case x == 0, x != 0:
			return 23
		case danger(0) == 1:
			return 5
		}
		return 0
	}
	if mode == 18 {
		var n int64
		for i := int64(0); i < 4; i++ {
			switch i {
			case 0:
				n += 2
				fallthrough
			case 1:
				continue
			default:
				n += 3
			}
			n += 5
		}
		return n
	}
	var n int64
	for i := int64(0); i < 4; i++ {
		switch i {
		case 0:
			continue
		default:
			break
		}
		n += i
	}
	return n
}
func result() int64 { return Evaluate(7, 9) }
