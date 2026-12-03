package labeledbreak

var labeledFailure uint32 = uint32(0)

func NestedFor() uint32 {
	var total uint32
Outer:
	for outer := int32(0); outer < int32(3); outer++ {
		for inner := int32(0); inner < int32(3); inner++ {
			if outer == int32(1) && inner == int32(2) {
				break Outer
			}
			total++
		}
	}
	if labeledFailure == uint32(1) {
		return uint32(0)
	}
	return total
}

func RangeFromNestedSwitch() uint32 {
	values := [4]uint32{uint32(1), uint32(2), uint32(3), uint32(4)}
	var total uint32
Outer:
	for _, value := range values {
		switch value {
		case uint32(3):
			break Outer
		default:
			total += value
		}
	}
	if labeledFailure == uint32(2) {
		return uint32(0)
	}
	return total
}

func SwitchFromInnerLoop(value int32) uint32 {
	var total uint32
Choice:
	switch value {
	case int32(1):
		for index := int32(0); index < int32(4); index++ {
			total++
			if index == int32(1) {
				break Choice
			}
		}
		total += uint32(100)
	default:
		total = uint32(9)
	}
	if labeledFailure == uint32(3) {
		return uint32(0)
	}
	return total
}

func Result() int64 {
	if NestedFor() != uint32(5) {
		return int64(1)
	}
	if RangeFromNestedSwitch() != uint32(3) {
		return int64(2)
	}
	if SwitchFromInnerLoop(int32(1)) != uint32(2) || SwitchFromInnerLoop(int32(0)) != uint32(9) {
		return int64(3)
	}
	return int64(20260924)
}
