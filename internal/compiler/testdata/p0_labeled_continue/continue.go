package labeledcontinue

var labeledContinueFailure uint32 = uint32(0)

func NestedFor() uint32 {
	var total uint32
Outer:
	for outer := int32(0); outer < int32(3); outer++ {
		for inner := int32(0); inner < int32(3); inner++ {
			if inner == int32(1) {
				continue Outer
			}
			total += uint32(outer*int32(10) + inner)
		}
		total += uint32(100)
	}
	if labeledContinueFailure == uint32(1) {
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
		case uint32(2):
			continue Outer
		default:
			total += value
		}
		total += uint32(10)
	}
	if labeledContinueFailure == uint32(2) {
		return uint32(0)
	}
	return total
}

func ForFromNestedRange() uint32 {
	values := [3]uint32{uint32(1), uint32(2), uint32(3)}
	var total uint32
Outer:
	for outer := int32(0); outer < int32(3); outer++ {
		for _, value := range values {
			if value == uint32(2) {
				continue Outer
			}
			total += value
		}
		total += uint32(100)
	}
	if labeledContinueFailure == uint32(3) {
		return uint32(0)
	}
	return total
}

func Result() int64 {
	if NestedFor() != uint32(30) {
		return int64(1)
	}
	if RangeFromNestedSwitch() != uint32(38) {
		return int64(2)
	}
	if ForFromNestedRange() != uint32(3) {
		return int64(3)
	}
	return int64(20260925)
}
