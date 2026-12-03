package main

func sum0(x int64) int64 {
	n := int8(x)
	var total int64
	for i := range n {
		if i == 2 {
			continue
		}
		total += int64(i)
	}
	return total
}
func sum1(x int64) int64 {
	n := uint8(x)
	var total int64
	for i := range n {
		if i == 2 {
			continue
		}
		total += int64(i)
	}
	return total
}
func sum2(x int64) int64 {
	n := int16(x & 31)
	var total int64
	for i := range n {
		if i == 2 {
			continue
		}
		total += int64(i)
	}
	return total
}
func sum3(x int64) int64 {
	n := uint16(x & 31)
	var total int64
	for i := range n {
		if i == 2 {
			continue
		}
		total += int64(i)
	}
	return total
}
func sum4(x int64) int64 {
	n := int32(x & 31)
	var total int64
	for i := range n {
		if i == 2 {
			continue
		}
		total += int64(i)
	}
	return total
}
func sum5(x int64) int64 {
	n := uint32(x & 31)
	var total int64
	for i := range n {
		if i == 2 {
			continue
		}
		total += int64(i)
	}
	return total
}
func sum6(x int64) int64 {
	n := int64(x & 31)
	var total int64
	for i := range n {
		if i == 2 {
			continue
		}
		total += int64(i)
	}
	return total
}
func sum7(x int64) int64 {
	n := uint64(x & 31)
	var total int64
	for i := range n {
		if i == 2 {
			continue
		}
		total += int64(i)
	}
	return total
}
func echoRange(n int64) int64 { return n }
func rangeVoid(n uint8) {
	for range n {
	}
}
func Evaluate(x int64, mode uint32) int64 {
	if mode == 0 {
		return sum0(x)
	}
	if mode == 1 {
		return sum1(x)
	}
	if mode == 2 {
		return sum2(x)
	}
	if mode == 3 {
		return sum3(x)
	}
	if mode == 4 {
		return sum4(x)
	}
	if mode == 5 {
		return sum5(x)
	}
	if mode == 6 {
		return sum6(x)
	}
	if mode == 7 {
		return sum7(x)
	}
	if mode == 8 {
		n := (x & 15) + 1
		var count int64
		for i := range n {
			n = 0
			i = 99
			_ = i
			count++
		}
		return count
	}
	if mode == 9 {
		var total int64
		for i := range echoRange(x & 15) {
			i += 7
			total += i
		}
		return total
	}
	if mode == 10 {
		var total int64
		for i := range uint8(5) {
			for j := range uint16(4) {
				switch j {
				case 0:
					continue
				case 2:
					break
				default:
					total += int64(i) + int64(j)
				}
				if j == 3 {
					break
				}
				total++
			}
		}
		return total
	}
	if mode == 11 {
		var total int64
		for range uint8(x & 15) {
			total++
		}
		for unused := range uint16(3) {
			unused = 9
			_ = unused
			total++
		}
		return total
	}
	if mode == 12 {
		var total int64
		for i := range uint64(18446744073709551615) {
			if i == 3 {
				break
			}
			total += int64(i)
		}
		return total
	}
	if mode == 13 {
		for i := range uint16(8) {
			if i < 3 {
				continue
			}
			return int64(i) + x
		}
		return x
	}
	if mode == 14 {
		var total int64
		for i := range int8(-3) {
			total += int64(i)
		}
		return total
	}
	if mode == 15 {
		i := int64(5)
		for i := range uint8(4) {
			_ = i
			{
				i := int64(12)
				if i == 12 {
					continue
				}
			}
		}
		return i
	}
	if mode == 16 {
		var n int64
		for i := range uint8(5) {
			switch i {
			case 0:
				continue
			default:
				n += int64(i)
				continue
			}
		}
		return n
	}
	if mode == 17 {
		rangeVoid(uint8(x))
		return x
	}
	if mode == 18 {
		var count int64
		for range uint8(255) {
			count++
		}
		return count
	}
	var count int64
	for range int8(127) {
		count++
	}
	return count
}
func result() int64 { return Evaluate(9, 8) }
