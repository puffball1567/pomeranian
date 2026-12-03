package minmaxfixture

type Duration int64

var minMaxCounter int32 = int32(0)

func observeMinMax(digit int32, value int32) int32 {
	minMaxCounter = minMaxCounter*int32(10) + digit
	return value
}

func minEvaluationOrder() int32 {
	minMaxCounter = int32(0)
	value := min(observeMinMax(int32(1), int32(7)), observeMinMax(int32(2), int32(3)), observeMinMax(int32(3), int32(5)))
	return minMaxCounter*int32(10) + value
}

func maxEvaluationOrder() int32 {
	minMaxCounter = int32(0)
	value := max(observeMinMax(int32(1), int32(7)), observeMinMax(int32(2), int32(3)), observeMinMax(int32(3), int32(5)))
	return minMaxCounter*int32(10) + value
}

func runtimeNaN() float64 {
	zero := float64(0)
	return zero / zero
}

func negativeZero() float64 {
	zero := float64(0)
	negative := float64(-1)
	return zero * negative
}

func isNaN(value float64) bool {
	return value != value
}

func isNegativeZero(value float64) bool {
	return value == float64(0) && float64(1)/value < float64(0)
}

func upperDuration(left Duration, right Duration) Duration {
	return max(left, right, 0)
}

func minMaxMatrix() bool {
	nan := runtimeNaN()
	negative := negativeZero()
	positive := float64(0)
	return min(int32(5)) == int32(5) &&
		min(int32(3), int32(1), int32(2)) == int32(1) &&
		max(uint64(3), uint64(7), uint64(2)) == uint64(7) &&
		upperDuration(Duration(-3), Duration(7)) == Duration(7) &&
		min("c", "a", "b") == "a" && max("温", "卵", "泉") == "温" &&
		max(float64(3.5), float64(1.5), float64(2.5)) == float64(3.5) &&
		isNaN(min(nan, float64(1))) && isNaN(max(float64(1), nan)) &&
		isNegativeZero(min(positive, negative)) && isNegativeZero(min(negative, positive)) &&
		!isNegativeZero(max(positive, negative)) && !isNegativeZero(max(negative, positive)) &&
		minEvaluationOrder() == int32(1233) && maxEvaluationOrder() == int32(1237)
}

func Result() int64 {
	if !minMaxMatrix() {
		return int64(1)
	}
	return int64(20260901)
}
