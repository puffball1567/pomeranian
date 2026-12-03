package cppifinit

// Handwritten functions used directly as the independent Go oracle.
func Scoped(value int32, path uint32) int32 {
	result := value
	if value := value + 7; path == 0 {
		result = value
	} else if value := value - 3; path == 1 {
		result = value
	} else {
		result = value + 11
	}
	// This is the parameter, not either initializer-local value.
	return result + value
}

func Nested(value int32, path uint32) int32 {
	result := value
	{
		value := value + 1
		{
			value := value * 2
			result = result + value
		}
		result = result + value
	}
	if result = result + 13; path == 2 {
		result = result + 7
	}
	return result + value
}

func AllReturn(value int32, path uint32) int32 {
	if value := value + 1; path == 3 {
		return value
	} else if value := value + 2; path == 4 {
		return value
	} else {
		return value * 2
	}
}

func Guarded(value int32, path uint32) int32 {
	if path == 0 {
		return value
	} else if quotient := value / int32(path); quotient < 0 {
		return quotient - 5
	} else {
		return quotient + 9
	}
}

func UnusedOuter(value int32) int32 {
	if value := int32(9); value > 0 {
		return value
	}
	return 0
}

func Evaluate(value int32, path uint32) int32 {
	return Scoped(value, path) + Nested(value, path) + AllReturn(value, path) + Guarded(value, path) + UnusedOuter(value)
}

func Result() int32 {
	return Evaluate(8, 0)
}
