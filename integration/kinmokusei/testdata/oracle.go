package main

// Independently handwritten; never produced by the frontend or KIR emitter.
func Folded() int32            { return (17/3)*-2 + (1 << 4) }
func Adjust(value int32) int32 { return value*3 + 7 }
func Evaluate(value int32, mode uint32) int32 {
	_ = Adjust(value)
	_ = value
	saved := value
	if mode == 0 {
		return Adjust(value)
	}
	if mode == 1 {
		return value >> 3
	}
	if mode == 2 {
		return value &^ 15
	}
	if mode == 3 {
		value := saved + 1
		return value ^ saved
	}
	if mode == 4 {
		small := int8(value)
		return int32(small)
	}
	if mode == 5 {
		positive := value > 0
		if positive && value != 1 {
			return value / 2
		} else {
			return Folded()
		}
	}
	if mode == 6 {
		saved = value - 1
	} else {
		saved = value + 1
	}
	return saved
}
func result() int32 { return Evaluate(3, 0) }
