package cppreturn

// Handwritten source/oracle: runtime inputs are supplied by the test harness.
func Choose(value int32, path uint32) int32 {
	if path == 0 {
		return value + 7
	}
	if path == 1 {
		if value < 0 {
			return value - 9
		} else {
			return value * 3
		}
	} else {
		if path == 2 {
			return value / 3
		}
	}
	return value ^ 85
}

func Both(value int32, positive bool) int32 {
	if positive {
		return value + 1
	} else {
		if value < 0 {
			return value - 1
		} else {
			return value * 2
		}
	}
}

func Evaluate(value int32, path uint32) int32 {
	return Both(Choose(value, path), path < 2)
}

func Result() int32 {
	return Evaluate(8, 0)
}
