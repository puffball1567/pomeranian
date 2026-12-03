package switchfixture

var evaluationCount int32 = int32(0)

func observe(value int32) int32 {
	evaluationCount++
	return value
}

func classify(value int32) int32 {
	switch value {
	case 0:
		return 10
	case 1, 2 + 1:
		return 20
	default:
		return 30
	}
}

func classifyString(value string) int32 {
	switch value {
	case "go":
		return 1
	case "nim", "arc":
		return 2
	default:
		return 3
	}
}

func fixedArray(value [2]int32) int32 {
	switch value {
	case [2]int32{1, 2}:
		return 1
	case [2]int32{1: 4, 0: 3}, [2]int32{5, 6}:
		return 2
	default:
		return 0
	}
}

func arrayLiterals() int32 {
	literal := [3]int32{1, 2, 3}
	inferred := [...]int32{1, 2, 3}
	partial := [3]int32{2: 7}
	empty := [0]int32{}
	nested := [2][2]int32{{1, 2}, {3, 4}}
	original := [2]int32{1, 2}
	duplicate := original
	duplicate[0] = 9
	if empty != [0]int32{} || literal != inferred || literal != [3]int32{1, 2, 3} || literal == [3]int32{1, 2, 4} {
		return 0
	}
	return literal[0]*1000 + partial[2]*100 + nested[0][1]*10 + nested[1][0] + original[0]*10 + duplicate[0]
}

func evaluationOrder(value int32) int32 {
	evaluationCount = 0
	selected := int32(0)
	switch observe(value) {
	case observe(1):
		selected = 1
	case observe(2), observe(3):
		selected = 2
	default:
		selected = 9
	}
	return evaluationCount*10 + selected
}

func expressionless(value int32) int32 {
	switch {
	case value < 0:
		return -1
	case value == 0:
		return 0
	default:
		return 1
	}
}

func initialized(value int32) int32 {
	evaluationCount = 0
	switch selected := observe(value); selected {
	case 4:
		return evaluationCount*10 + 4
	default:
		return evaluationCount*10 + 9
	}
}

func breakSwitch(value int32) int32 {
	result := int32(0)
	switch value {
	case 1:
		result = 7
		break
	default:
		result = 8
	}
	return result
}

func fallthroughChain(value int32) int32 {
	result := int32(0)
	switch value {
	case 0:
		result = result*10 + 1
		fallthrough
	case 1:
		result = result*10 + 2
		fallthrough
	default:
		result = result*10 + 3
	}
	return result
}

func fallthroughDefaultMiddle(value int32) int32 {
	result := int32(0)
	switch value {
	case 0:
		result = result*10 + 1
		fallthrough
	default:
		result = result*10 + 2
		fallthrough
	case 2:
		result = result*10 + 3
	}
	return result
}

func fallthroughReturns(value int32) int32 {
	switch value {
	case 0:
		fallthrough
	case 1:
		return 10
	default:
		return 20
	}
}

func fallthroughEvaluation(value int32) int32 {
	evaluationCount = 0
	result := int32(0)
	switch observe(value) {
	case observe(0):
		result = 1
		fallthrough
	case observe(1):
		result = result*10 + 2
	default:
		result = 9
	}
	return evaluationCount*100 + result
}

func nestedLoopControl() int32 {
	result := int32(0)
	for index := int32(0); index < 4; index++ {
		switch index {
		case 1:
			continue
		case 2:
			break
		}
		result = result*10 + index
	}
	return result
}

func switchMatrix() bool {
	return classify(0) == 10 && classify(1) == 20 && classify(2) == 30 && classify(3) == 20 &&
		classifyString("go") == 1 && classifyString("nim") == 2 && classifyString("arc") == 2 && classifyString("other") == 3 &&
		fixedArray([2]int32{1, 2}) == 1 && fixedArray([2]int32{3, 4}) == 2 && fixedArray([2]int32{5, 6}) == 2 && fixedArray([2]int32{7, 8}) == 0 && arrayLiterals() == 1742 &&
		evaluationOrder(1) == 21 && evaluationOrder(2) == 32 && evaluationOrder(3) == 42 && evaluationOrder(4) == 49 &&
		expressionless(-1) == -1 && expressionless(0) == 0 && expressionless(1) == 1 && initialized(4) == 14 && initialized(5) == 19 &&
		breakSwitch(1) == 7 && breakSwitch(2) == 8 &&
		fallthroughChain(0) == 123 && fallthroughChain(1) == 23 && fallthroughChain(2) == 3 &&
		fallthroughDefaultMiddle(0) == 123 && fallthroughDefaultMiddle(2) == 3 && fallthroughDefaultMiddle(9) == 23 &&
		fallthroughReturns(0) == 10 && fallthroughReturns(1) == 10 && fallthroughReturns(9) == 20 &&
		fallthroughEvaluation(0) == 212 && fallthroughEvaluation(1) == 302 && fallthroughEvaluation(9) == 309 &&
		nestedLoopControl() == 23
}

func Result() int64 {
	if !switchMatrix() {
		return 1
	}
	return 20260831
}
