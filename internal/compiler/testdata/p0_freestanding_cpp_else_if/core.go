package cppelseif

// These are ordinary handwritten Go functions, also executed as the oracle.
func Chain(value int32, path uint32) int32 {
	result := value
	if path == 0 {
		result = value + 5
	} else if int32(path)/int32(path) == 1 && value < 0 {
		// Evaluating this condition on the path==0 branch would divide by zero.
		result = value - 7
	} else if value == 0 {
		result = 19
	} else if path == 2 {
		result = value * 3
	} else {
		result = value ^ 85
	}
	return result
}

func Select(value int32, path uint32) int32 {
	if path == 0 {
		return value + 1
	} else if path == 1 {
		if value < 0 {
			branchValue := value - 9
			return branchValue
		} else if value == 0 {
			branchValue := int32(23)
			return branchValue
		} else {
			branchValue := value * 2
			return branchValue
		}
	} else if path == 2 {
		return value / 3
	} else if path == 3 {
		return value ^ 17
	} else {
		return value + 11
	}
}

func Partial(value int32, path uint32) int32 {
	if path == 4 {
		return value + 2
	} else if path == 5 {
		return value - 3
	}
	return value
}

func Evaluate(value int32, path uint32) int32 {
	return Partial(Select(value, path), path) + Chain(value, path)
}

func Result() int32 {
	return Evaluate(8, 0)
}
