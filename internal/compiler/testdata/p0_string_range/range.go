package stringrange

type Text string

var stringCalls int32 = int32(0)

func nextText() string {
	stringCalls++
	return "Aé界"
}

func Checksum(value string) int64 {
	var position int32
	var total int64
	for _, item := range value {
		position++
		total = total + int64(item)*int64(position)
	}
	return total*int64(10) + int64(position)
}

func EvaluatedOnce() int64 {
	stringCalls = int32(0)
	return Checksum(nextText())*int64(10) + int64(stringCalls)
}

func InvalidUTF8() int64 {
	return Checksum("\xffA\xc2")
}

func AssignmentForm(value Text) int64 {
	var item int32
	var total int64
	for _, item = range value {
		total = total + int64(item)
	}
	return total*int64(10) + int64(item)
}

func ContinueBreak() int64 {
	var total int64
	for _, item := range "a-b!c" {
		if item == int32(45) {
			continue
		}
		if item == int32(33) {
			break
		}
		total = total + int64(item)
	}
	return total
}

func NoVariables() int32 {
	var count int32
	for range "é" {
		count++
	}
	for range "" {
		count++
	}
	return count
}

func Result() int64 {
	if Checksum("Aé界") != int64(906153) {
		return int64(1)
	}
	if EvaluatedOnce() != int64(9061531) {
		return int64(2)
	}
	if InvalidUTF8() != int64(2622623) {
		return int64(3)
	}
	if AssignmentForm(Text("Aé")) != int64(3213) {
		return int64(4)
	}
	if ContinueBreak() != int64(195) {
		return int64(5)
	}
	if NoVariables() != int32(1) {
		return int64(6)
	}
	if Checksum("😀") != int64(1285121) {
		return int64(7)
	}
	if Checksum("\xc0\x80") != int64(1965992) {
		return int64(8)
	}
	if Checksum("\xed\xa0\x80") != int64(3931983) {
		return int64(9)
	}
	if Checksum("\xf4\x90\x80\x80") != int64(6553304) {
		return int64(10)
	}
	if Checksum("\xe2\x82") != int64(1965992) {
		return int64(11)
	}
	return int64(20260907)
}
